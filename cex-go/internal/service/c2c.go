package service

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"cex-go/internal/models"
)

// c2cPayWindow 是下单后的付款时限，用于计算 expires_at。
const c2cPayWindow = 30 * time.Minute

// newC2COrderNo 生成订单号：C2C + 时间戳 + 4 位随机数（如 C2C202609151043220137）。
// 同秒同随机数的碰撞由 c2c_orders.uk_c2c_order_no 兜住。
func newC2COrderNo() string {
	return fmt.Sprintf("C2C%s%04d", time.Now().Format("20060102150405"), rand.IntN(10000))
}

// knownAsset 判断是否为已上线币种：任意交易对的 base 或 quote。
// 必须同时认 quote —— USDT 在 symbols 里只作为计价币出现，仅比对 base 会把默认币种判为不存在。
func (s *Service) knownAsset(asset string) bool {
	if asset == "" {
		return false
	}
	for _, sym := range s.symbols {
		if sym.Base == asset || sym.Quote == asset {
			return true
		}
	}
	return false
}

// CreateC2COrder 创建 C2C 法币订单：只落库，不撮合、不冻结或扣减余额
// （法币转账发生在平台之外）。amount 为用户在确认弹窗上确认的法币总额，
// price 由 amount/quantity 反推，保证落库金额与用户看到的完全一致。
func (s *Service) CreateC2COrder(userID int64, asset, side string, quantity, amount decimal.Decimal, payMethod string) (*models.C2COrder, error) {
	asset = normalize(asset)
	side = strings.ToLower(strings.TrimSpace(side))
	payMethod = strings.ToLower(strings.TrimSpace(payMethod))

	if side != models.SideBuy && side != models.SideSell {
		return nil, ErrInvalidOrder
	}
	if payMethod != models.PayAlipay && payMethod != models.PayWechat {
		return nil, ErrInvalidOrder
	}
	if quantity.LessThanOrEqual(decimal.Zero) || amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidOrder
	}
	if !s.knownAsset(asset) {
		return nil, ErrAssetNotFound
	}

	amount = amount.Round(2) // 人民币最小单位是分
	quantity = quantity.Round(8)
	price := amount.DivRound(quantity, 8)
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidOrder
	}

	order := newC2COrder(userID, asset, side, price, quantity, amount, payMethod)

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	cpID, err := s.counterpartyID()
	if err != nil {
		return nil, err
	}
	if err := insertC2COrderTx(tx, order, cpID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// created_at / updated_at 由 MySQL 默认值填充，这里只用于响应体。
	order.CreatedAt = time.Now()
	order.UpdatedAt = order.CreatedAt
	return order, nil
}

// newC2COrder 组装待落库的 C2C 订单。price 由调用方给出：
// 普通买币按 amount/quantity 反推，P2P 则直接使用广告价格。
func newC2COrder(userID int64, asset, side string, price, quantity, amount decimal.Decimal, payMethod string) *models.C2COrder {
	return &models.C2COrder{
		OrderNo:   newC2COrderNo(),
		UserID:    userID,
		Asset:     asset,
		Fiat:      "CNY",
		Side:      side,
		Price:     models.Dec(price),
		Quantity:  models.Dec(quantity),
		Amount:    models.Dec(amount),
		PayMethod: payMethod,
		Status:    models.C2CStatusPending,
		ExpiresAt: time.Now().Add(c2cPayWindow).Truncate(time.Second),
	}
}

// insertC2COrderTx 在同一事务里写入订单、参与方与系统提示。
// counterpartyID 为 0 或与下单人相同时只写下单人；P2P 订单传广告商家。
func insertC2COrderTx(tx *sql.Tx, order *models.C2COrder, counterpartyID int64) error {
	res, err := tx.Exec(
		`INSERT INTO c2c_orders (order_no, user_id, asset, fiat, side, price, quantity, amount, pay_method, status, expires_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		order.OrderNo, order.UserID, order.Asset, order.Fiat, order.Side,
		order.Price, order.Quantity, order.Amount, order.PayMethod, order.Status, order.ExpiresAt,
	)
	if err != nil {
		return err
	}
	if order.ID, err = res.LastInsertId(); err != nil {
		return err
	}

	// 参与方与系统提示和订单在同一个事务里落库：订单存在但聊天室没人，是更糟的状态。
	creatorRole := models.RoleOfSide(order.Side)
	if _, err := tx.Exec(
		`INSERT IGNORE INTO c2c_order_members (order_no, user_id, role) VALUES (?,?,?)`,
		order.OrderNo, order.UserID, creatorRole); err != nil {
		return err
	}
	if counterpartyID > 0 && counterpartyID != order.UserID {
		if _, err := tx.Exec(
			`INSERT IGNORE INTO c2c_order_members (order_no, user_id, role) VALUES (?,?,?)`,
			order.OrderNo, counterpartyID, models.OppositeRole(creatorRole)); err != nil {
			return err
		}
	}
	_, err = tx.Exec(
		`INSERT INTO c2c_messages (order_no, sender_id, kind, content) VALUES (?, NULL, ?, ?)`,
		order.OrderNo, models.ChatSystem, "订单已创建，请在付款时限内完成转账。请勿在平台外私下交易，谨防诈骗。")
	return err
}

// c2cOrderCols 是 c2c_orders 的查询列，顺序与 scanC2COrder 一致。
const c2cOrderCols = `id, order_no, user_id, asset, fiat, side, price, quantity, amount,
	pay_method, status, expires_at, created_at, updated_at`

// c2cOrderColsO 是带表别名的同一组列，供需要 JOIN 的查询使用。
const c2cOrderColsO = `o.id, o.order_no, o.user_id, o.asset, o.fiat, o.side, o.price, o.quantity,
	o.amount, o.pay_method, o.status, o.expires_at, o.created_at, o.updated_at`

func scanC2COrder(row interface{ Scan(...any) error }) (models.C2COrder, error) {
	var o models.C2COrder
	err := row.Scan(&o.ID, &o.OrderNo, &o.UserID, &o.Asset, &o.Fiat, &o.Side, &o.Price,
		&o.Quantity, &o.Amount, &o.PayMethod, &o.Status, &o.ExpiresAt, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

// scanC2COrders 把多行扫成切片。
// out 必须显式初始化：空结果要序列化成 []，不能是 null。
func scanC2COrders(rows *sql.Rows) ([]models.C2COrder, error) {
	out := []models.C2COrder{}
	for rows.Next() {
		o, err := scanC2COrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// expireStaleC2COrders 把全站已过付款时限、但库里仍是 pending 的 C2C 订单结算成 expired。
//
// 本期没有定时任务，超时只在读接口上顺带结算。不结算的话，过了 30 分钟的单子会一直
// 显示「待付款」并继续催人付款，而它其实已经付不了了；而且 pending 正是「可撤单」的
// 前提，一个早该结束的单子会一直挂着「取消订单」按钮。
//
// 结算的是全站而不是当前用户：这是系统层面的维护动作，不是「查我的单子」的一部分。
// 代价是一个用户的 GET 会写别人的行——这是需求本身要的，不是漏了 user_id。
//
// 用一条条件 UPDATE 直接改，而不是先 SELECT 出来逐条判断再改：
// 「pending + expires_at 已过」本身就是完整的判定条件，语句天然幂等 —— 两个请求同时跑，
// 后一个匹配 0 行，不存在读改写窗口。与 CancelC2COrder 并发时也安全：撤单事务先提交的话，
// 这里会因为状态已不是 pending 而匹配不到，不会把 canceled 覆盖回 expired。
//
// 比较基准用 Go 的 time.Now() 而不是 SQL 的 NOW()：expires_at 是 Go 侧写进去的，
// 拿同一个时钟来判定，才不会出现「前端说到点了、后端说没到」。
//
// 注意：WHERE 只看 status + expires_at，现有索引 idx_c2c_user_status (user_id, status)
// 的最左列是 user_id，用不上。EXPLAIN 显示 type=index、key=PRIMARY、扫全表行数 —— 即
// 每一行都要过一遍，而且 InnoDB 会锁住扫描到的行（语句结束即释放），并发下会互相等。
// 单表数据量大了要另建 (status, expires_at) 索引 —— 但 schema.sql 是每次启动重跑、
// 按分号切分的，加不了 ALTER，得先改 migrate()。
func (s *Service) expireStaleC2COrders() error {
	_, err := s.db.Exec(
		`UPDATE c2c_orders SET status=? WHERE status=? AND expires_at <= ?`,
		models.C2CStatusExpired, models.C2CStatusPending, time.Now())
	return err
}

// ListC2COrders 返回用户最近的 C2C 订单（新到旧），供订单列表页使用。
// 下单人和参与方都能看到：聊天上线后，对手方也要能从列表进同一个订单。
// 不按 status 过滤：列表要的是「我的全部订单」，筛掉某些状态是另一件事。
// 上限 200 条与现货列表 (ListOpenOrders) 保持一致，暂不分页。
func (s *Service) ListC2COrders(userID int64) ([]models.C2COrder, error) {
	// 先把全站已超时的 pending 单结算掉，下面查出来就是结算后的状态
	if err := s.expireStaleC2COrders(); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT `+c2cOrderColsO+` FROM c2c_orders o
		 WHERE o.user_id=?
		    OR EXISTS (SELECT 1 FROM c2c_order_members m WHERE m.order_no=o.order_no AND m.user_id=?)
		 ORDER BY o.id DESC LIMIT 200`, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out, err := scanC2COrders(rows)
	if err != nil {
		return nil, err
	}

	// 列表里的「买入/卖出」必须是查看者视角，不能用订单表里下单人的 side。
	for i := range out {
		if out[i].UserID == userID {
			out[i].MySide = out[i].Side
		} else if out[i].Side == models.SideBuy {
			out[i].MySide = models.SideSell
		} else {
			out[i].MySide = models.SideBuy
		}
	}
	return out, nil
}

// C2COrderByNo 按订单号查询可访问的 C2C 订单（下单人或参与方）。
// 不是参与方时统一返回 ErrOrderNotFound（不泄露订单是否存在）。
// 返回的 MySide 是查看者视角的买卖方向。
func (s *Service) C2COrderByNo(userID int64, orderNo string) (*models.C2COrder, error) {
	o, _, err := s.C2COrderForUser(userID, orderNo)
	return o, err
}

// CancelC2COrder 把本人的待付款 C2C 订单置为已取消。
//
// 只放开 pending -> canceled 这一条流转：已付款/已完成/已取消的单子都不能再撤
// （已付款意味着法币可能已经转出去了，撤单要卖方同意，不是单方面能做的动作）。
// 已超时但库里仍是 pending 的也允许撤：超时只在读接口上顺带结算，页面打开之后才到点的
// 单子在结算跑到它之前仍然是 pending，用户此刻点「取消订单」是个有效动作，不该被拒。
// 已经被结算成 expired 的单子到这里会因为状态不是 pending 而拿到 ErrOrderNotOpen。
//
// 判定和写入放在同一个事务里、并对该行加锁：两个标签页同时点「确定取消」时，
// 后一个会读到已经变成 canceled 的行，从而拿到 ErrOrderNotOpen，而不是重复写一次。
func (s *Service) CancelC2COrder(userID int64, orderNo string) (*models.C2COrder, error) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return nil, ErrOrderNotFound
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRow(`SELECT `+c2cOrderCols+` FROM c2c_orders WHERE user_id=? AND order_no=? FOR UPDATE`, userID, orderNo)
	o, err := scanC2COrder(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if o.Status != models.C2CStatusPending {
		return nil, ErrOrderNotOpen
	}

	o.Status = models.C2CStatusCanceled
	if _, err := tx.Exec(`UPDATE c2c_orders SET status=? WHERE id=?`, o.Status, o.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// updated_at 由 MySQL 的 ON UPDATE 填充，这里只用于响应体（与 CreateC2COrder 一致）。
	o.UpdatedAt = time.Now()
	return &o, nil
}
