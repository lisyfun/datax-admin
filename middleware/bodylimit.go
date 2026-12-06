package middleware

import (
	"net/http"
	"strings"

	"datax-admin/config"

	"github.com/gin-gonic/gin"
)

// LimitRequestBody 限制请求体大小，防止超大请求耗尽内存。
//
// - multipart/form-data：server.max_file_size（默认 100MB，作为整个请求的上限）
// - 其他非 WebSocket 升级请求（包括 application/json、text/plain 或缺失 Content-Type）：
//   统一受 server.max_json_body_mb（默认 16MB）上限约束，防止通过省略/篡改 Content-Type 绕过。
func LimitRequestBody() gin.HandlerFunc {
	serverCfg := config.GlobalConfig.Server
	jsonLimit := serverCfg.EffectiveMaxJSONBodyBytes()
	uploadLimit := serverCfg.EffectiveMaxUploadBytes()

	return func(c *gin.Context) {
		if c.Request.Body == nil || isWebSocketUpgrade(c.Request) {
			c.Next()
			return
		}

		limit := jsonLimit
		if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
			limit = uploadLimit
		}

		if limit > 0 {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

func isWebSocketUpgrade(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket")
}
