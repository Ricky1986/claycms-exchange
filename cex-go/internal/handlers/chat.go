package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/service"
)

// C2CMessages 返回订单聊天记录（进页面时拉最近一页，断线重连时用 after_id 补漏）。
func (h *Handlers) C2CMessages(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orderNo := c.Param("orderNo")

	// 这里同时完成参与方校验；不是订单双方会拿到 404。
	order, _, err := h.Svc.C2COrderForUser(uid, orderNo)
	if err != nil {
		h.fail(c, err)
		return
	}

	afterID, _ := strconv.ParseInt(c.Query("after_id"), 10, 64)
	messages, err := h.Svc.C2CMessages(order.OrderNo, afterID, service.C2CChatPageSize)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询聊天记录失败")
		return
	}
	members, err := h.Svc.C2CMembers(order.OrderNo)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询订单参与方失败")
		return
	}
	lastRead, _ := h.Svc.C2CReadState(order.OrderNo, uid)
	unread, _ := h.Svc.C2CUnread(order.OrderNo, uid)

	// 对手方的已读位置，进页面时就能把「已读/未读」标出来，不用等他再发一次已读事件。
	var peerRead int64
	for _, m := range members {
		if m.UserID != uid {
			if v, err := h.Svc.C2CReadState(order.OrderNo, m.UserID); err == nil {
				peerRead = v
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"messages":          messages,
		"members":           members,
		"my_side":           order.MySide,
		"last_read_id":      lastRead,
		"peer_last_read_id": peerRead,
		"unread":            unread,
	})
}

type markReadReq struct {
	LastID int64 `json:"last_id"`
}

// MarkC2CRead 保存已读位置。页面隐藏/关闭时 WS 可能已经断开，
// 这条 REST 接口负责把徽标清干净。
func (h *Handlers) MarkC2CRead(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orderNo := c.Param("orderNo")

	if _, _, err := h.Svc.C2COrderForUser(uid, orderNo); err != nil {
		h.fail(c, err)
		return
	}

	var req markReadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}
	if err := h.Svc.MarkC2CRead(orderNo, uid, req.LastID); err != nil {
		respondError(c, http.StatusInternalServerError, "保存已读状态失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// C2CUnread 返回当前用户的未读总数与按订单分布，供导航徽标使用。
func (h *Handlers) C2CUnread(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	total, byOrder, err := h.Svc.C2CUnreadCounts(uid)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "查询未读消息失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "orders": byOrder})
}

// UploadC2CChatImage 接收一张聊天图片，返回可直接放进 <img> 的站内 URL。
//
// 图片是公开静态资源（<img> 不能携带 Authorization 头）。文件名 32 位随机十六进制，
// 不可枚举；但知道 URL 的人就能看。演示站接受这个取舍，生产应改成带签名的临时地址。
func (h *Handlers) UploadC2CChatImage(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	orderNo := c.Param("orderNo")

	if _, _, err := h.Svc.C2COrderForUser(uid, orderNo); err != nil {
		h.fail(c, err)
		return
	}

	maxBytes := h.MaxUploadMB << 20
	if maxBytes <= 0 {
		maxBytes = 5 << 20
	}
	// 多留 1MB 给 multipart 边界与表单头，真正的图片大小由 fh.Size 判定。
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+(1<<20))

	fh, err := c.FormFile("file")
	if err != nil {
		respondError(c, http.StatusBadRequest, "图片无效或超过大小限制")
		return
	}
	if fh.Size <= 0 || fh.Size > maxBytes {
		respondError(c, http.StatusBadRequest, "图片大小超过限制")
		return
	}

	f, err := fh.Open()
	if err != nil {
		respondError(c, http.StatusBadRequest, "无法读取图片")
		return
	}
	defer f.Close()

	// 按内容嗅探类型，不信任客户端给的扩展名 / Content-Type。
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		respondError(c, http.StatusBadRequest, "无法读取图片")
		return
	}
	ext, ok := imageExt(http.DetectContentType(head[:n]))
	if !ok {
		respondError(c, http.StatusBadRequest, "只支持 JPG / PNG / GIF / WebP 图片")
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		respondError(c, http.StatusBadRequest, "无法读取图片")
		return
	}

	name, err := randomHex(16)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "生成文件名失败")
		return
	}

	// orderNo 来自数据库里的订单号，这里再用 Base 兜一层，避免路径穿越。
	dir := filepath.Join(h.UploadDir, filepath.Base(orderNo))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		respondError(c, http.StatusInternalServerError, "保存图片失败")
		return
	}

	dstPath := filepath.Join(dir, name+ext)
	dst, err := os.Create(dstPath)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "保存图片失败")
		return
	}
	if _, err := io.Copy(dst, io.LimitReader(f, maxBytes)); err != nil {
		dst.Close()
		os.Remove(dstPath)
		respondError(c, http.StatusInternalServerError, "保存图片失败")
		return
	}
	if err := dst.Close(); err != nil {
		os.Remove(dstPath)
		respondError(c, http.StatusInternalServerError, "保存图片失败")
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": "/v1/c2c/uploads/" + filepath.Base(orderNo) + "/" + name + ext})
}

func imageExt(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	}
	return "", false
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
