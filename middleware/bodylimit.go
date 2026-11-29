package middleware

import (
	"net/http"
	"strings"

	"datax-admin/config"

	"github.com/gin-gonic/gin"
)

// LimitRequestBody 限制请求体大小，防止超大请求耗尽内存。
//
// - application/json：server.max_json_body_mb（默认 16MB）
// - multipart/form-data：server.max_file_size（默认 100MB，作为整个请求的上限）
//
// 其他类型（如 octet-stream、WebSocket 升级请求）不在此处限制，
// 由具体处理器或反向代理控制。
func LimitRequestBody() gin.HandlerFunc {
	serverCfg := config.GlobalConfig.Server
	jsonLimit := serverCfg.EffectiveMaxJSONBodyBytes()
	uploadLimit := serverCfg.EffectiveMaxUploadBytes()

	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}

		var limit int64
		contentType := c.ContentType()
		switch {
		case contentType == "application/json":
			limit = jsonLimit
		case strings.HasPrefix(contentType, "multipart/form-data"):
			limit = uploadLimit
		default:
			c.Next()
			return
		}

		if limit > 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}
