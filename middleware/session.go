package middleware

import (
	"crypto/rand"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/logger"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie" // 添加cookie存储作为备选
	"github.com/gin-gonic/gin"
)

// InitSession 初始化Session中间件
func InitSession() gin.HandlerFunc {
	authConfig := config.GlobalConfig.Auth

	secret := authConfig.Secret
	if secret == "" {
		// 未配置时随机生成，保证每次启动密钥不同（重启后旧会话失效）。
		b := make([]byte, 48)
		if _, err := rand.Read(b); err != nil {
			logger.Fatal("生成会话密钥失败: %v", err)
		}
		secret = base64.RawURLEncoding.EncodeToString(b)
		logger.Warn("未配置 auth.secret，已生成临时会话密钥；重启后所有会话将失效。" +
			"生产环境请通过 AUTH_SECRET 注入 >=32 字节随机密钥（openssl rand -base64 48）")
	} else if len(secret) < 32 {
		// 短密钥可被暴力破解，直接拒绝启动，而不是静默补零。
		logger.Fatal("auth.secret 长度不足 32 字节（当前 %d 字节），拒绝启动。"+
			"请使用 openssl rand -base64 48 生成并注入 AUTH_SECRET", len(secret))
	}
	// 长密钥按原样使用（Cookie 签名使用 HMAC，无固定长度要求），不做静默截断。

	defaultMaxAge := authConfig.Expiration
	if defaultMaxAge == 0 {
		defaultMaxAge = 86400 // 默认1天
	}

	store := cookie.NewStore([]byte(secret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   defaultMaxAge,
		HttpOnly: true,
		Secure:   authConfig.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	sessionMiddleware := sessions.Sessions("datax_session", store)

	return func(c *gin.Context) {
		// 服务端密钥轮换（例如未配置 AUTH_SECRET 时每次启动随机生成）后，
		// 旧 Cookie 无法通过签名校验。gin-contrib/sessions 此时会返回 nil 会话，
		// 后续 Get/Set 会触发空指针 panic，导致登录也返回 500。
		// 这里提前校验并丢弃无效 Cookie，让请求以全新会话继续。
		origCtx := c.Request.Context()
		if _, err := store.Get(c.Request, "datax_session"); err != nil {
			discardCookie(c.Request, "datax_session")
			// gorilla/sessions 会把（带错误的）解析结果缓存在 request context 中，
			// 必须丢弃该 context，否则后续读取仍会拿到 nil 会话。
			c.Request = c.Request.WithContext(origCtx)
		}
		sessionMiddleware(c)
	}
}

// discardCookie 从请求中移除指定 Cookie，同时保留其它 Cookie。
func discardCookie(r *http.Request, name string) {
	cookies := r.Cookies()
	r.Header.Del("Cookie")
	for _, cookie := range cookies {
		if cookie.Name == name {
			continue
		}
		r.AddCookie(cookie)
	}
}

// SessionAuth Session认证中间件
func SessionAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 安全地获取session
		session := sessions.Default(c)
		if session == nil {
			// cookie 损坏或签名不匹配（例如服务端密钥轮换后），按未登录处理
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证信息或会话已过期"})
			c.Abort()
			return
		}

		userID := session.Get("userID")

		if userID == nil {
			clearSession(c, session)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证信息或会话已过期"})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中，与JWT方式保持一致
		// 确保userID是uint类型
		var uid uint
		switch v := userID.(type) {
		case uint:
			uid = v
		case int:
			uid = uint(v)
		case float64:
			uid = uint(v)
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "用户ID类型错误"})
			c.Abort()
			return
		}

		// 检查用户状态是否有效
		var user models.User
		if err := models.DB.First(&user, uid).Error; err != nil {
			// 用户不存在，清除session
			clearSession(c, session)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			c.Abort()
			return
		}

		// 检查会话版本：修改密码/登出后版本号递增，已签发的 Cookie 立即失效，
		// 即使 Cookie 被窃取也无法继续使用。
		expectedVersion := user.SessionVersion
		if expectedVersion == 0 {
			expectedVersion = 1
		}
		if v, ok := sessionUint(session.Get("sessionVersion")); !ok || v != expectedVersion {
			clearSession(c, session)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "会话已失效，请重新登录"})
			c.Abort()
			return
		}

		// 检查用户是否被禁用
		if user.Status == 0 {
			// 用户被禁用，清除session
			clearSession(c, session)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户已被禁用"})
			c.Abort()
			return
		}

		c.Set("userID", uid)
		c.Set("username", session.Get("username"))
		c.Next()
	}
}

// isHTTPS 判断当前请求是否 HTTPS 或经由代理为 HTTPS
func isHTTPS(c *gin.Context) bool {
	if c.Request.TLS != nil {
		return true
	}
	proto := c.GetHeader("X-Forwarded-Proto")
	return strings.EqualFold(proto, "https")
}

// cookieSecure 会话 Cookie 是否带 Secure 标记。
// 与登录/登出逻辑保持一致：配置项 auth.cookie_secure=true 或请求本身为 HTTPS 时开启。
func cookieSecure(c *gin.Context) bool {
	return config.GlobalConfig.Auth.CookieSecure || isHTTPS(c)
}

// clearSession 立即清除当前会话 Cookie。
func clearSession(c *gin.Context, session sessions.Session) {
	session.Clear()
	session.Options(sessions.Options{
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cookieSecure(c),
		SameSite: http.SameSiteLaxMode,
	})
	_ = session.Save()
}

// sessionUint 将会话中存储的版本号转换为 uint。
// 不同存储/gob 编码可能得到不同整型，这里做兼容处理。
func sessionUint(v any) (uint, bool) {
	switch n := v.(type) {
	case uint:
		return n, true
	case uint64:
		return uint(n), true
	case int:
		return uint(n), true
	case int64:
		return uint(n), true
	case float64:
		return uint(n), true
	default:
		return 0, false
	}
}
