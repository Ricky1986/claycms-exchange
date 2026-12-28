package service

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// 法币充提的固定规则。金额单位都是 CNY，提现手续费当前为 0。
// 这些值同时通过 GET /v1/fiat/account 返回给前端，避免前后端各写一份限额。
const (
	fiatDepositMin        = "10"
	fiatDepositMax        = "50000"
	fiatWithdrawMin       = "10"
	fiatWithdrawMax       = "50000"
	fiatWithdrawFee       = "0"
	fiatOrderLimitDefault = 50
	fiatOrderLimitMax     = 100
)

// FiatRules 是前端渲染限额文案与做前置校验所需的规则。
type FiatRules struct {
	Asset       string         `json:"asset"`
	DepositMin  models.Decimal `json:"deposit_min"`
	DepositMax  models.Decimal `json:"deposit_max"`
	WithdrawMin models.Decimal `json:"withdraw_min"`
	WithdrawMax models.Decimal `json:"withdraw_max"`
	WithdrawFee models.Decimal `json:"withdraw_fee"`
	Methods     []string       `json:"methods"`
}

var fiatRules = FiatRules{
	Asset:       models.FiatAsset,
	DepositMin:  models.Dec(decimal.RequireFromString(fiatDepositMin)),
	DepositMax:  models.Dec(decimal.RequireFromString(fiatDepositMax)),
	WithdrawMin: models.Dec(decimal.RequireFromString(fiatWithdrawMin)),
	WithdrawMax: models.Dec(decimal.RequireFromString(fiatWithdrawMax)),
	WithdrawFee: models.Dec(decimal.RequireFromString(fiatWithdrawFee)),
	Methods:     []string{models.PayBank, models.PayAlipay, models.PayWechat},
}

// FiatPolicy 返回一份规则副本，调用方改切片也不会影响包级配置。
func FiatPolicy() FiatRules {
	p := fiatRules
	p.Methods = append([]string(nil), fiatRules.Methods...)
	return p
}

// FiatAccount 返回用户的人民币余额。没有余额行时返回 0，不写入空行。
func (s *Service) FiatAccount(userID int64) (models.Balance, error) {
	b := models.Balance{Asset: models.FiatAsset}
	err := s.db.QueryRow(
		`SELECT available, frozen FROM balances WHERE user_id=? AND asset=?`,
		userID, models.FiatAsset,
	).Scan(&b.Available, &b.Frozen)
	if errors.Is(err, sql.ErrNoRows) {
		return b, nil
	}
	return b, err
}

// ListFiatOrders 返回本人的充提记录，kind 为空时返回两种类型。
func (s *Service) ListFiatOrders(userID int64, kind string, limit int) ([]models.FiatOrder, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "" && kind != models.FiatKindDeposit && kind != models.FiatKindWithdraw {
		return nil, ErrInvalidOrder
	}
	if limit <= 0 {
		limit = fiatOrderLimitDefault
	}
	if limit > fiatOrderLimitMax {
		limit = fiatOrderLimitMax
	}

	q := `SELECT id, order_no, user_id, kind, fiat, amount, fee, net_amount,
	             pay_method, account_name, account_no, bank_name, status, created_at
	      FROM fiat_orders WHERE user_id=?`
	args := []any{userID}
	if kind != "" {
		q += " AND kind=?"
		args = append(args, kind)
	}
	q += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.FiatOrder{}
	for rows.Next() {
		var o models.FiatOrder
		if err := rows.Scan(
			&o.ID, &o.OrderNo, &o.UserID, &o.Kind, &o.Fiat, &o.Amount, &o.Fee, &o.NetAmount,
			&o.PayMethod, &o.AccountName, &o.AccountNo, &o.BankName, &o.Status, &o.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CreateFiatDeposit 创建一笔充值并立即记入 CNY 余额（演示口径）。
// 返回值里的余额就是加款后的可用/冻结金额，前端不用再查一次。
func (s *Service) CreateFiatDeposit(userID int64, amount decimal.Decimal, payMethod string) (*models.FiatOrder, models.Balance, error) {
	payMethod = strings.ToLower(strings.TrimSpace(payMethod))
	if !validFiatPayMethod(payMethod) {
		return nil, models.Balance{}, ErrFiatPayMethodUnsupported
	}
	amount, err := checkFiatAmount(amount, fiatRules.DepositMin.D(), fiatRules.DepositMax.D())
	if err != nil {
		return nil, models.Balance{}, err
	}

	order := &models.FiatOrder{
		OrderNo:   newFiatOrderNo(models.FiatKindDeposit),
		UserID:    userID,
		Kind:      models.FiatKindDeposit,
		Fiat:      models.FiatAsset,
		Amount:    models.Dec(amount),
		Fee:       models.Dec(decimal.Zero),
		NetAmount: models.Dec(amount),
		PayMethod: payMethod,
		Status:    models.FiatStatusCompleted,
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, models.Balance{}, err
	}
	defer tx.Rollback()

	if err := insertFiatOrderTx(tx, order); err != nil {
		return nil, models.Balance{}, err
	}
	// 余额行可能还不存在，用 upsert 一条语句兼顾开户与加款。
	if _, err := tx.Exec(
		`INSERT INTO balances (user_id, asset, available, frozen) VALUES (?, ?, ?, 0)
		 ON DUPLICATE KEY UPDATE available = available + ?`,
		userID, models.FiatAsset, amount, amount,
	); err != nil {
		return nil, models.Balance{}, err
	}

	balance, err := fiatBalanceTx(tx, userID)
	if err != nil {
		return nil, models.Balance{}, err
	}
	if err := tx.Commit(); err != nil {
		return nil, models.Balance{}, err
	}

	order.CreatedAt = time.Now()
	return order, balance, nil
}

// CreateFiatWithdraw 创建一笔提现并立即从 CNY 可用余额扣款（演示口径）。
// 先对余额行加锁再校验，两个并发提现不会把同一笔余额扣两次。
func (s *Service) CreateFiatWithdraw(
	userID int64,
	amount decimal.Decimal,
	payMethod, accountName, accountNo, bankName string,
) (*models.FiatOrder, models.Balance, error) {
	payMethod = strings.ToLower(strings.TrimSpace(payMethod))
	if !validFiatPayMethod(payMethod) {
		return nil, models.Balance{}, ErrFiatPayMethodUnsupported
	}
	amount, err := checkFiatAmount(amount, fiatRules.WithdrawMin.D(), fiatRules.WithdrawMax.D())
	if err != nil {
		return nil, models.Balance{}, err
	}

	name := strings.TrimSpace(accountName)
	no := strings.TrimSpace(accountNo)
	bank := strings.TrimSpace(bankName)
	// 支付宝/微信的收款账号不涉及开户行，忽略客户端传来的银行名。
	if payMethod != models.PayBank {
		bank = ""
	}
	if !validFiatAccount(name, no, bank, payMethod) {
		return nil, models.Balance{}, ErrFiatAccountInvalid
	}

	fee := fiatRules.WithdrawFee.D()
	net := amount.Sub(fee)
	if net.LessThanOrEqual(decimal.Zero) {
		return nil, models.Balance{}, ErrFiatAmountInvalid
	}

	order := &models.FiatOrder{
		OrderNo:     newFiatOrderNo(models.FiatKindWithdraw),
		UserID:      userID,
		Kind:        models.FiatKindWithdraw,
		Fiat:        models.FiatAsset,
		Amount:      models.Dec(amount),
		Fee:         models.Dec(fee),
		NetAmount:   models.Dec(net),
		PayMethod:   payMethod,
		AccountName: name,
		AccountNo:   no,
		BankName:    bank,
		Status:      models.FiatStatusCompleted,
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, models.Balance{}, err
	}
	defer tx.Rollback()

	var available models.Decimal
	err = tx.QueryRow(
		`SELECT available FROM balances WHERE user_id=? AND asset=? FOR UPDATE`,
		userID, models.FiatAsset,
	).Scan(&available)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && available.D().LessThan(amount)) {
		return nil, models.Balance{}, ErrFiatInsufficientBalance
	}
	if err != nil {
		return nil, models.Balance{}, err
	}

	if _, err := tx.Exec(
		`UPDATE balances SET available = available - ? WHERE user_id=? AND asset=?`,
		amount, userID, models.FiatAsset,
	); err != nil {
		return nil, models.Balance{}, err
	}
	if err := insertFiatOrderTx(tx, order); err != nil {
		return nil, models.Balance{}, err
	}

	balance, err := fiatBalanceTx(tx, userID)
	if err != nil {
		return nil, models.Balance{}, err
	}
	if err := tx.Commit(); err != nil {
		return nil, models.Balance{}, err
	}

	order.CreatedAt = time.Now()
	return order, balance, nil
}

// insertFiatOrderTx 在当前事务里写入充提记录。
func insertFiatOrderTx(tx *sql.Tx, o *models.FiatOrder) error {
	res, err := tx.Exec(
		`INSERT INTO fiat_orders
		 (order_no, user_id, kind, fiat, amount, fee, net_amount, pay_method,
		  account_name, account_no, bank_name, status)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		o.OrderNo, o.UserID, o.Kind, o.Fiat, o.Amount, o.Fee, o.NetAmount, o.PayMethod,
		o.AccountName, o.AccountNo, o.BankName, o.Status,
	)
	if err != nil {
		return err
	}
	// 响应体里带上自增 ID，前端拿到后能和其他订单保持同样的字段形状。
	if id, err := res.LastInsertId(); err == nil {
		o.ID = id
	}
	return nil
}

// fiatBalanceTx 在事务内读取 CNY 余额，确保返回给前端的数字与本次变动一致。
func fiatBalanceTx(tx *sql.Tx, userID int64) (models.Balance, error) {
	b := models.Balance{Asset: models.FiatAsset}
	err := tx.QueryRow(
		`SELECT available, frozen FROM balances WHERE user_id=? AND asset=?`,
		userID, models.FiatAsset,
	).Scan(&b.Available, &b.Frozen)
	return b, err
}

// newFiatOrderNo 生成充提单号：FID/FIW + 时间戳 + 4 位随机数。
// 同秒同随机数的碰撞由 fiat_orders.uk_fiat_order_no 兜住。
func newFiatOrderNo(kind string) string {
	prefix := "FID"
	if kind == models.FiatKindWithdraw {
		prefix = "FIW"
	}
	return fmt.Sprintf("%s%s%04d", prefix, time.Now().Format("20060102150405"), rand.IntN(10000))
}

func validFiatPayMethod(m string) bool {
	return m == models.PayBank || m == models.PayAlipay || m == models.PayWechat
}

// checkFiatAmount 把金额按分对齐后校验限额。人民币最小单位是分，
// 先四舍五入再比较，避免 9.999 这类输入在前后端判出不同结果。
func checkFiatAmount(amount, min, max decimal.Decimal) (decimal.Decimal, error) {
	if amount.LessThanOrEqual(decimal.Zero) {
		return amount, ErrFiatAmountInvalid
	}
	amount = amount.Round(2)
	if amount.LessThan(min) || amount.GreaterThan(max) {
		return amount, ErrFiatAmountInvalid
	}
	return amount, nil
}

// validFiatAccount 校验提现收款账户。姓名按字符数算，账号按长度算。
// 银行卡必须填开户行，支付宝/微信不看 bankName。
func validFiatAccount(name, no, bank, payMethod string) bool {
	if n := utf8.RuneCountInString(name); n < 2 || n > 32 {
		return false
	}
	if n := utf8.RuneCountInString(no); n < 4 || n > 64 {
		return false
	}
	if payMethod == models.PayBank && utf8.RuneCountInString(bank) < 2 {
		return false
	}
	return true
}
