// Package realtime 提供 C2C 订单聊天的 WebSocket 服务。
//
// 一个进程内维护两类连接：
//   - 订单房间（连接时带 order 参数）：收发该订单的聊天消息、在线状态、输入中、已读。
//   - 用户通知通道（不带 order）：只收「别的订单来了新消息」的提醒，供导航未读徽标使用。
//
// 单实例内存广播。多实例部署时需要换成 Redis Pub/Sub 之类的共享总线，
// 本项目是演示站，只跑一个 cex-go 进程。
package realtime

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"cex-go/internal/auth"
	"cex-go/internal/models"
	"cex-go/internal/service"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 16 * 1024
	sendBuffer     = 64
)

// Hub 管理房间与连接。
type Hub struct {
	svc      *service.Service
	auth     *auth.Manager
	upgrader websocket.Upgrader

	mu    sync.RWMutex
	rooms map[string]map[*client]struct{}
	users map[int64]map[*client]struct{}
}

// NewHub 构造 Hub。origin 为允许的跨域来源，* 表示不限制。
func NewHub(svc *service.Service, authMgr *auth.Manager, origin string) *Hub {
	h := &Hub{
		svc:   svc,
		auth:  authMgr,
		rooms: map[string]map[*client]struct{}{},
		users: map[int64]map[*client]struct{}{},
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 2048,
		CheckOrigin:     checkOrigin(origin),
	}
	return h
}

// checkOrigin 浏览器会在握手时带上 Origin。配置为 * 时全部放行（本地演示），
// 否则只允许与配置值完全一致（忽略结尾斜杠）。
func checkOrigin(origin string) func(*http.Request) bool {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	if origin == "" || origin == "*" {
		return func(*http.Request) bool { return true }
	}
	return func(r *http.Request) bool {
		return strings.TrimRight(r.Header.Get("Origin"), "/") == origin
	}
}

// HandleWS 处理 GET /v1/c2c/ws。
//
// 鉴权走 query 参数：浏览器的 WebSocket 构造函数不能设置 Authorization 头。
// 代价是 token 可能出现在反向代理日志里，演示站可接受；生产环境应换成
// 一次性握手票据（先 REST 换票，再用票连接）。
func (h *Hub) HandleWS(c *gin.Context) {
	token := c.Query("token")
	uid, _, err := h.auth.ParseToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效或已过期"})
		return
	}

	orderNo := strings.TrimSpace(c.Query("order"))
	if orderNo != "" {
		// 只有订单参与方可以进房间；不是参与方按「订单不存在」处理。
		if _, _, err := h.svc.C2COrderForUser(uid, orderNo); err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
			return
		}
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		// Upgrade 已经写过错误响应，这里只记录。
		log.Printf("websocket upgrade 失败: %v", err)
		return
	}

	cl := &client{
		hub:           h,
		conn:          conn,
		userID:        uid,
		orderNo:       orderNo,
		send:          make(chan []byte, sendBuffer),
		done:          make(chan struct{}),
		sendLimiter:   newRateLimiter(10, 5),
		typingLimiter: newRateLimiter(5, 2),
	}
	h.register(cl)
	go cl.writePump()
	cl.readPump()
}

// ---------- 连接注册 ----------

func (h *Hub) register(c *client) {
	h.mu.Lock()
	if c.orderNo != "" {
		room := h.rooms[c.orderNo]
		if room == nil {
			room = map[*client]struct{}{}
			h.rooms[c.orderNo] = room
		}
		room[c] = struct{}{}
	} else {
		set := h.users[c.userID]
		if set == nil {
			set = map[*client]struct{}{}
			h.users[c.userID] = set
		}
		set[c] = struct{}{}
	}
	h.mu.Unlock()

	if c.orderNo != "" {
		h.broadcastPresence(c.orderNo)
	}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	if c.orderNo != "" {
		if room := h.rooms[c.orderNo]; room != nil {
			delete(room, c)
			if len(room) == 0 {
				delete(h.rooms, c.orderNo)
			}
		}
	} else {
		if set := h.users[c.userID]; set != nil {
			delete(set, c)
			if len(set) == 0 {
				delete(h.users, c.userID)
			}
		}
	}
	h.mu.Unlock()

	if c.orderNo != "" {
		h.broadcastPresence(c.orderNo)
	}
}

// ---------- 广播 ----------

func (h *Hub) roomClients(orderNo string) []*client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	room := h.rooms[orderNo]
	out := make([]*client, 0, len(room))
	for c := range room {
		out = append(out, c)
	}
	return out
}

func (h *Hub) broadcast(orderNo string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	for _, c := range h.roomClients(orderNo) {
		c.enqueueData(data)
	}
}

func (h *Hub) broadcastExcept(orderNo string, except *client, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	for _, c := range h.roomClients(orderNo) {
		if c != except {
			c.enqueueData(data)
		}
	}
}

// notifyUser 给某个用户的所有通知通道发提醒（不管他当前在哪个页面）。
func (h *Hub) notifyUser(userID int64, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.mu.RLock()
	set := h.users[userID]
	clients := make([]*client, 0, len(set))
	for c := range set {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		c.enqueueData(data)
	}
}

func (h *Hub) broadcastPresence(orderNo string) {
	seen := map[int64]struct{}{}
	ids := []int64{}
	for _, c := range h.roomClients(orderNo) {
		if _, ok := seen[c.userID]; ok {
			continue
		}
		seen[c.userID] = struct{}{}
		ids = append(ids, c.userID)
	}
	h.broadcast(orderNo, presenceEvent{Type: "presence", OnlineIDs: ids})
}

// ---------- 上行消息 ----------

type inbound struct {
	Type    string `json:"type"`
	Kind    string `json:"kind"`
	Content string `json:"content"`
	LastID  int64  `json:"last_id"`
}

type messageEvent struct {
	Type    string             `json:"type"`
	Message *models.C2CMessage `json:"message"`
}

type presenceEvent struct {
	Type      string  `json:"type"`
	OnlineIDs []int64 `json:"online_ids"`
}

type typingEvent struct {
	Type   string `json:"type"`
	UserID int64  `json:"user_id"`
}

type readEvent struct {
	Type   string `json:"type"`
	UserID int64  `json:"user_id"`
	LastID int64  `json:"last_id"`
}

type errorEvent struct {
	Type  string `json:"type"`
	Error string `json:"error"`
}

type notifyEvent struct {
	Type    string             `json:"type"`
	OrderNo string             `json:"order_no"`
	Message *models.C2CMessage `json:"message"`
}

func (h *Hub) handleSend(c *client, in inbound) {
	if c.orderNo == "" {
		c.sendError("通知通道不能发送消息")
		return
	}
	if !c.sendLimiter.allow() {
		c.sendError("发送太快，请稍后再试")
		return
	}

	writable, err := h.svc.C2CChatWritable(c.orderNo)
	if err != nil {
		c.sendError("订单不存在")
		return
	}
	if !writable {
		c.sendError("订单已结束，无法继续发送消息")
		return
	}

	msg, err := h.svc.AddC2CMessage(c.orderNo, c.userID, in.Kind, in.Content)
	if err != nil {
		c.sendError(err.Error())
		return
	}

	// 包括发送者自己：客户端以服务端回显为准，避免本地伪造的 id / 时间。
	h.broadcast(c.orderNo, messageEvent{Type: "message", Message: msg})

	// 对方不在这个房间时（在别的页面或另一个浏览器），仍要收到未读提醒。
	members, err := h.svc.C2CMembers(c.orderNo)
	if err != nil {
		return
	}
	for _, m := range members {
		if m.UserID == c.userID {
			continue
		}
		h.notifyUser(m.UserID, notifyEvent{Type: "notify", OrderNo: c.orderNo, Message: msg})
	}
}

func (h *Hub) handleTyping(c *client) {
	if c.orderNo == "" || !c.typingLimiter.allow() {
		return
	}
	// 只转给同一房间的另一个人。输入中状态不落库，接收端几秒后自动消失。
	h.broadcastExcept(c.orderNo, c, typingEvent{Type: "typing", UserID: c.userID})
}

func (h *Hub) handleRead(c *client, in inbound) {
	if c.orderNo == "" || in.LastID <= 0 {
		return
	}
	if err := h.svc.MarkC2CRead(c.orderNo, c.userID, in.LastID); err != nil {
		c.sendError("已读状态保存失败")
		return
	}
	h.broadcast(c.orderNo, readEvent{Type: "read", UserID: c.userID, LastID: in.LastID})
}

// ---------- 单连接 ----------

type client struct {
	hub     *Hub
	conn    *websocket.Conn
	userID  int64
	orderNo string // 空表示用户通知通道

	send chan []byte
	done chan struct{}

	closeOnce     sync.Once
	sendLimiter   *rateLimiter
	typingLimiter *rateLimiter
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.conn.Close()
	})
}

func (c *client) enqueueData(data []byte) {
	select {
	case c.send <- data:
	case <-c.done:
	default:
		// 缓冲满说明这条连接跟不上。直接丢弃，客户端重连时会用历史接口补齐。
	}
}

func (c *client) sendError(msg string) {
	data, err := json.Marshal(errorEvent{Type: "error", Error: msg})
	if err != nil {
		return
	}
	c.enqueueData(data)
}

func (c *client) readPump() {
	defer func() {
		c.hub.unregister(c)
		c.close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var in inbound
		if err := json.Unmarshal(data, &in); err != nil {
			c.sendError("消息格式无效")
			continue
		}

		switch in.Type {
		case "send":
			c.hub.handleSend(c, in)
		case "typing":
			c.hub.handleTyping(c)
		case "read":
			c.hub.handleRead(c, in)
		case "ping":
			// 应用层心跳，客户端也可以用协议层 ping；这里回一条 pong 方便前端保活。
			c.enqueueData([]byte(`{"type":"pong"}`))
		default:
			c.sendError("未知消息类型")
		}
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.close()
	}()

	for {
		select {
		case data := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.done:
			return
		}
	}
}

// ---------- 限流 ----------

// rateLimiter 是简单的令牌桶：burst 为桶容量，perSec 为每秒补充的令牌数。
// 聊天消息和输入中提示各用一个桶，避免高频 typing 把发消息的额度吃掉。
type rateLimiter struct {
	mu     sync.Mutex
	tokens float64
	burst  float64
	perSec float64
	last   time.Time
}

func newRateLimiter(burst, perSec float64) *rateLimiter {
	return &rateLimiter{tokens: burst, burst: burst, perSec: perSec, last: time.Now()}
}

func (l *rateLimiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.tokens += now.Sub(l.last).Seconds() * l.perSec
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	l.last = now

	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
