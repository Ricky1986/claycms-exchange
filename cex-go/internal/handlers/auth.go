package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"cex-go/internal/middleware"
	"cex-go/internal/models"
)

type credentialsReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register 注册新用户，成功后直接签发 JWT。
func (h *Handlers) Register(c *gin.Context) {
	var req credentialsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(email) {
		respondError(c, http.StatusBadRequest, "邮箱格式无效")
		return
	}
	if len(req.Password) < 8 {
		respondError(c, http.StatusBadRequest, "密码至少 8 位")
		return
	}

	hash, err := h.Auth.HashPassword(req.Password)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "密码处理失败")
		return
	}
	res, err := h.DB.Exec(`INSERT INTO users (email, password_hash) VALUES (?, ?)`, email, hash)
	if err != nil {
		if isDuplicate(err) {
			respondError(c, http.StatusConflict, "该邮箱已注册")
			return
		}
		respondError(c, http.StatusInternalServerError, "注册失败")
		return
	}
	id, _ := res.LastInsertId()

	// 演示模式：为新用户发放起始余额，便于立即联调。
	if h.SeedDemo {
		if err := h.Svc.GrantStarterBalances(id); err != nil {
			respondError(c, http.StatusInternalServerError, "注册成功但发放余额失败")
			return
		}
	}

	token, err := h.Auth.GenerateToken(id, email)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "令牌签发失败")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": gin.H{"id": id, "email": email}})
}

// Login 校验邮箱密码并签发 JWT。
func (h *Handlers) Login(c *gin.Context) {
	var req credentialsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var u models.User
	err := h.DB.QueryRow(`SELECT id, email, password_hash, created_at, updated_at FROM users WHERE email = ?`, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows || (err == nil && !h.Auth.CheckPassword(u.PasswordHash, req.Password)) {
		respondError(c, http.StatusUnauthorized, "邮箱或密码错误")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "登录失败")
		return
	}

	token, err := h.Auth.GenerateToken(u.ID, u.Email)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "令牌签发失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "user": gin.H{"id": u.ID, "email": u.Email}})
}

// Me 返回当前登录用户信息。
// 个人中心要显示昵称与注册时间：昵称在 user_profiles（可能没有行），所以用 LEFT JOIN
// 而不是内连接，否则没设过昵称的用户会查不到。
func (h *Handlers) Me(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)
	var u models.User
	var displayName sql.NullString
	err := h.DB.QueryRow(`
		SELECT u.id, u.email, u.created_at, u.updated_at, p.display_name
		FROM users u
		LEFT JOIN user_profiles p ON p.user_id = u.id
		WHERE u.id = ?`, uid).
		Scan(&u.ID, &u.Email, &u.CreatedAt, &u.UpdatedAt, &displayName)
	if err != nil {
		respondError(c, http.StatusNotFound, "用户不存在")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           u.ID,
		"email":        u.Email,
		"display_name": displayName.String,
		"created_at":   u.CreatedAt,
	})
}

type updateProfileReq struct {
	DisplayName string `json:"display_name"`
}

// UpdateProfile 保存当前用户的展示昵称（个人中心的「编辑资料」）。
// user_profiles 是一对一表，用 INSERT ... ON DUPLICATE KEY UPDATE 一条语句兼顾新增与修改，
// 不需要先查一次再决定 INSERT 还是 UPDATE。
func (h *Handlers) UpdateProfile(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}
	name := strings.TrimSpace(req.DisplayName)
	// 按字符数而不是字节数校验：中文昵称一个字符 3 字节，按 len 算会被误判超长。
	if n := utf8.RuneCountInString(name); n == 0 || n > 24 {
		respondError(c, http.StatusBadRequest, "昵称需为 1-24 个字符")
		return
	}

	if _, err := h.DB.Exec(
		`INSERT INTO user_profiles (user_id, display_name) VALUES (?, ?)
		 ON DUPLICATE KEY UPDATE display_name = VALUES(display_name)`, uid, name); err != nil {
		respondError(c, http.StatusInternalServerError, "保存昵称失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"display_name": name})
}

type changePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePassword 校验原密码后更新为新密码（个人中心的安全设置）。
func (h *Handlers) ChangePassword(c *gin.Context) {
	uid := c.GetInt64(middleware.ContextKeyUserID)

	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "请求体无效")
		return
	}
	if len(req.NewPassword) < 8 {
		respondError(c, http.StatusBadRequest, "新密码至少 8 位")
		return
	}
	if req.NewPassword == req.OldPassword {
		respondError(c, http.StatusBadRequest, "新密码不能与原密码相同")
		return
	}

	var hash string
	if err := h.DB.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, uid).Scan(&hash); err != nil {
		respondError(c, http.StatusNotFound, "用户不存在")
		return
	}
	if !h.Auth.CheckPassword(hash, req.OldPassword) {
		respondError(c, http.StatusBadRequest, "原密码不正确")
		return
	}

	newHash, err := h.Auth.HashPassword(req.NewPassword)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "密码处理失败")
		return
	}
	if _, err := h.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, newHash, uid); err != nil {
		respondError(c, http.StatusInternalServerError, "修改密码失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
