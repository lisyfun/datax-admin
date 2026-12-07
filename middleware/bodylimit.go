package middleware

import (
	"net/http"
	"strings"

	"datax-admin/config"

	"github.com/gin-gonic/gin"
)

// multipartOverheadBytes 为 multipart/form-data 边界、头部与表单字段预留的封装开销，
// 避免恰好等于 server.max_file_size 的单个文件被 MaxBytesReader 误拒；
// 单个文件本身大小仍由控制器按 EffectiveMaxUploadBytes() 严格校验。
const multipartOverheadBytes = 2 << 20 // 2MB

// maxChunkUploadBodyBytes 为原始二进制分片上传接口的单请求体上限（与分片最大 16MB 对齐），
// 避免 server.max_json_body_mb 调小时误拒合法分片，同时防止超大原始流耗尽资源。
const maxChunkUploadBodyBytes = 16 << 20 // 16MB

// LimitRequestBody 限制请求体大小，防止超大请求耗尽内存。
//
// - multipart/form-data：server.max_file_size（默认 100MB）+ 2MB 表单封装余量
// - 分片上传（.../upload/chunk）：min(16MB, server.max_file_size)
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
			if uploadLimit > 0 {
				limit = uploadLimit + multipartOverheadBytes
			} else {
				limit = uploadLimit
			}
		} else if strings.HasSuffix(c.Request.URL.Path, "/upload/chunk") {
			limit = maxChunkUploadBodyBytes
			if uploadLimit > 0 && uploadLimit < limit {
				limit = uploadLimit
			}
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
