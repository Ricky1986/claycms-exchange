package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"cex-go/internal/models"
)

// CounterpartyEmail 是演示用的对手方账号。
// C2C 订单表只有一个下单人，聊天要能「真的发到对面」，就需要第二个真实账号。
// 启动时由 main 按 CEX_SEED_DEMO 创建它，订单创建时自动挂到这个账号上。
const CounterpartyEmail = "seller@example.com"

// C2C 聊天限制。文本按字符数（rune）而不是字节数，中文才不会被误判超长。
const (
	C2CChatMaxText  = 2000
	C2CChatMaxImage = 512
	C2CChatPageSize = 200
)

// c2cOrderRaw 按订单号读取订单，不做参与方与超时处理。
func (s *Service) c2cOrderRaw(orderNo string) (*models.C2COrder, error) {
	row := s.db.QueryRow(`SELECT `+c2cOrderCols+` FROM c2c_orders WHERE order_no=?`, orderNo)
	o, err := scanC2COrder(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

// counterpartyID 返回演示对手方账号的用户 ID。账号不存在时返回 0, nil：
// 结算演示数据之外的环境（CEX_SEED_DEMO=false）不该因为聊天对手缺失就下不了单。
func (s *Service) counterpartyID() (int64, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM users WHERE email=?`, CounterpartyEmail).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// ensureC2CMembers 保证订单的参与方行存在。
//
// 新订单在 CreateC2COrder 的事务里已经写好；这里主要兜住两类历史数据：
// 功能上线前创建的老订单，以及对手方账号晚于订单出现的情况。
// 只在行数不足时写入，正常路径（GET 详情/连 WS）不会产生多余的写操作。
func (s *Service) ensureC2CMembers(o *models.C2COrder) error {
	cpID, err := s.counterpartyID()
	if err != nil {
		return err
	}
	expected := 1
	if cpID > 0 && cpID != o.UserID {
		expected = 2
	}

	var n int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM c2c_order_members WHERE order_no=?`, o.OrderNo).Scan(&n); err != nil {
		return err
	}
	if n >= expected {
		return nil
	}

	creatorRole := models.RoleOfSide(o.Side)
	if _, err := s.db.Exec(
		`INSERT IGNORE INTO c2c_order_members (order_no, user_id, role) VALUES (?,?,?)`,
		o.OrderNo, o.UserID, creatorRole); err != nil {
		return err
	}
	if expected == 2 {
		if _, err := s.db.Exec(
			`INSERT IGNORE INTO c2c_order_members (order_no, user_id, role) VALUES (?,?,?)`,
			o.OrderNo, cpID, models.OppositeRole(creatorRole)); err != nil {
			return err
		}
	}
	return nil
}

// C2COrderForUser 读取订单，并校验 userID 是订单参与方。
// 返回的 order.MySide 是「查看者」的方向：下单人取订单 side，对手方取反。
// role 是查看者在订单里的角色（buyer / seller）。
func (s *Service) C2COrderForUser(userID int64, orderNo string) (*models.C2COrder, string, error) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return nil, "", ErrOrderNotFound
	}

	// 与原有详情接口一致：先把全站超时的 pending 单结算掉，返回的状态才是当前真实状态。
	if err := s.expireStaleC2COrders(); err != nil {
		return nil, "", err
	}

	o, err := s.c2cOrderRaw(orderNo)
	if err != nil {
		return nil, "", err
	}
	if err := s.ensureC2CMembers(o); err != nil {
		return nil, "", err
	}

	var role string
	if o.UserID == userID {
		role = models.RoleOfSide(o.Side)
	} else {
		err := s.db.QueryRow(
			`SELECT role FROM c2c_order_members WHERE order_no=? AND user_id=?`,
			orderNo, userID).Scan(&role)
		if errors.Is(err, sql.ErrNoRows) {
			// 不是参与方：与「订单不存在」同样处理，不泄露订单是否存在。
			return nil, "", ErrOrderNotFound
		}
		if err != nil {
			return nil, "", err
		}
	}

	o.MySide = models.SideOfRole(role)
	return o, role, nil
}

// displayName 返回用户展示名：优先 user_profiles，没有则取邮箱前缀。
func (s *Service) displayName(userID int64, email string) string {
	var name string
	err := s.db.QueryRow(`SELECT display_name FROM user_profiles WHERE user_id=?`, userID).Scan(&name)
	name = strings.TrimSpace(name)
	if err == nil && name != "" {
		return name
	}
	if i := strings.IndexByte(email, '@'); i > 0 {
		return email[:i]
	}
	return email
}

// C2CMembers 返回订单的参与方（买家在前、卖家在后）。
func (s *Service) C2CMembers(orderNo string) ([]models.C2CMember, error) {
	o, err := s.c2cOrderRaw(orderNo)
	if err != nil {
		return nil, err
	}
	if err := s.ensureC2CMembers(o); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT m.user_id, m.role, u.email, COALESCE(p.display_name,'')
		 FROM c2c_order_members m
		 JOIN users u ON u.id = m.user_id
		 LEFT JOIN user_profiles p ON p.user_id = m.user_id
		 WHERE m.order_no=?
		 ORDER BY m.role DESC`, orderNo) // seller 在 buyer 之后，用 DESC 让 buyer 先出现
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.C2CMember{}
	for rows.Next() {
		var m models.C2CMember
		var profileName string
		if err := rows.Scan(&m.UserID, &m.Role, &m.Email, &profileName); err != nil {
			return nil, err
		}
		m.DisplayName = strings.TrimSpace(profileName)
		if m.DisplayName == "" {
			m.DisplayName = s.displayName(m.UserID, m.Email)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// C2CMessages 返回订单的聊天消息。
// afterID > 0 时取该 id 之后的消息（断线重连补漏），否则取最近一页（进页面时用）。
func (s *Service) C2CMessages(orderNo string, afterID int64, limit int) ([]models.C2CMessage, error) {
	if limit <= 0 || limit > C2CChatPageSize {
		limit = C2CChatPageSize
	}

	var (
		rows *sql.Rows
		err  error
	)
	if afterID > 0 {
		rows, err = s.db.Query(
			`SELECT id, order_no, sender_id, kind, content, created_at
			 FROM c2c_messages WHERE order_no=? AND id>? ORDER BY id ASC LIMIT ?`,
			orderNo, afterID, limit)
	} else {
		rows, err = s.db.Query(
			`SELECT id, order_no, sender_id, kind, content, created_at
			 FROM c2c_messages WHERE order_no=? ORDER BY id DESC LIMIT ?`,
			orderNo, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.C2CMessage{}
	for rows.Next() {
		var m models.C2CMessage
		var sender sql.NullInt64
		if err := rows.Scan(&m.ID, &m.OrderNo, &sender, &m.Kind, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		if sender.Valid {
			m.SenderID = sender.Int64
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 倒序查出来的是「最后 N 条」，反转成时间正序给前端。
	if afterID <= 0 {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out, nil
}

// AddC2CMessage 落库一条用户消息。kind 只允许 text / image；
// 系统提示由 CreateC2COrder 内部直接写，不经过这里。
func (s *Service) AddC2CMessage(orderNo string, senderID int64, kind, content string) (*models.C2CMessage, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	content = strings.TrimSpace(content)

	switch kind {
	case models.ChatText:
		if content == "" || utf8.RuneCountInString(content) > C2CChatMaxText {
			return nil, errors.New("消息内容为空或过长")
		}
	case models.ChatImage:
		// 只接受本站上传接口返回的路径，杜绝把任意 URL 塞进图片气泡。
		if !strings.HasPrefix(content, "/v1/c2c/uploads/") || len(content) > C2CChatMaxImage {
			return nil, errors.New("图片地址无效")
		}
	default:
		return nil, errors.New("不支持的消息类型")
	}

	res, err := s.db.Exec(
		`INSERT INTO c2c_messages (order_no, sender_id, kind, content) VALUES (?,?,?,?)`,
		orderNo, senderID, kind, content)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	// 毫秒精度与表的 DATETIME(3) 对齐，前端排序仍以 id 为准。
	return &models.C2CMessage{
		ID:        id,
		OrderNo:   orderNo,
		SenderID:  senderID,
		Kind:      kind,
		Content:   content,
		CreatedAt: time.Now().Truncate(time.Millisecond),
	}, nil
}

// C2CChatWritable 判断订单是否还能发消息。
// 待付款/已付款可聊；已完成、已取消、已超时只读，避免订单结束后还能私聊。
func (s *Service) C2CChatWritable(orderNo string) (bool, error) {
	var (
		status    string
		expiresAt time.Time
	)
	err := s.db.QueryRow(`SELECT status, expires_at FROM c2c_orders WHERE order_no=?`, orderNo).
		Scan(&status, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrOrderNotFound
		}
		return false, err
	}
	if status == models.C2CStatusPaid {
		return true, nil
	}
	if status == models.C2CStatusPending && expiresAt.After(time.Now()) {
		return true, nil
	}
	return false, nil
}

// MarkC2CRead 把用户的已读位置推进到 lastID（只增不减）。
func (s *Service) MarkC2CRead(orderNo string, userID, lastID int64) error {
	if lastID < 0 {
		lastID = 0
	}
	_, err := s.db.Exec(
		`INSERT INTO c2c_read_state (order_no, user_id, last_read_id) VALUES (?,?,?)
		 ON DUPLICATE KEY UPDATE last_read_id = GREATEST(last_read_id, VALUES(last_read_id))`,
		orderNo, userID, lastID)
	return err
}

// C2CReadState 返回用户的已读位置，没有记录时返回 0。
func (s *Service) C2CReadState(orderNo string, userID int64) (int64, error) {
	var last int64
	err := s.db.QueryRow(
		`SELECT last_read_id FROM c2c_read_state WHERE order_no=? AND user_id=?`,
		orderNo, userID).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return last, err
}

// C2CUnread 返回某订单中「对方发来、我还没读」的消息数。
// 系统提示（sender_id 为 NULL）不计入未读。
func (s *Service) C2CUnread(orderNo string, userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM c2c_messages m
		 LEFT JOIN c2c_read_state r ON r.order_no=m.order_no AND r.user_id=?
		 WHERE m.order_no=? AND m.sender_id IS NOT NULL AND m.sender_id<>?
		   AND m.id > COALESCE(r.last_read_id, 0)`,
		userID, orderNo, userID).Scan(&n)
	return n, err
}

// C2CUnreadCounts 返回用户全部订单的未读数，供导航徽标使用。
func (s *Service) C2CUnreadCounts(userID int64) (int, map[string]int, error) {
	rows, err := s.db.Query(
		`SELECT m.order_no, COUNT(*) FROM c2c_messages m
		 JOIN c2c_order_members mem ON mem.order_no=m.order_no AND mem.user_id=?
		 LEFT JOIN c2c_read_state r ON r.order_no=m.order_no AND r.user_id=?
		 WHERE m.sender_id IS NOT NULL AND m.sender_id<>?
		   AND m.id > COALESCE(r.last_read_id, 0)
		 GROUP BY m.order_no`,
		userID, userID, userID)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	byOrder := map[string]int{}
	total := 0
	for rows.Next() {
		var (
			orderNo string
			n       int
		)
		if err := rows.Scan(&orderNo, &n); err != nil {
			return 0, nil, err
		}
		byOrder[orderNo] = n
		total += n
	}
	return total, byOrder, rows.Err()
}
