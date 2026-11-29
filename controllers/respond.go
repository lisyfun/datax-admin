package controllers

import (
	"net/http"

	"datax-admin/utils/logger"
	"datax-admin/utils/redact"

	"github.com/gin-gonic/gin"
)

// 统一的对外错误响应。
//
// 审计要求：内部错误（数据库连接串、SQL、文件路径、内网主机等）只能写入服务端日志，
// 不能原样返回给客户端。所有控制器都应通过这里的方法返回错误。
// 客户端需要看到的业务提示通过 publicMsg（固定文案）或白名单（allowed）显式给出。

// logRequestError 记录完整错误细节（仅服务端），并做敏感信息脱敏。
func logRequestError(ctx *gin.Context, err error) {
	if err == nil {
		return
	}
	logger.Error("请求处理失败: method=%s path=%s user_id=%d err=%s",
		ctx.Request.Method, ctx.Request.URL.Path, ctx.GetUint("userID"), redact.Redact(err.Error()))
}

// respondError 以固定对外文案返回错误，完整错误只写服务端日志。
func respondError(ctx *gin.Context, status int, publicMsg string, err error) {
	logRequestError(ctx, err)
	ctx.JSON(status, gin.H{"error": publicMsg})
}

// respondBindError 请求参数解析失败。绑定错误可能包含结构体字段名，对外统一文案。
func respondBindError(ctx *gin.Context, err error) {
	respondError(ctx, http.StatusBadRequest, "请求参数错误", err)
}

// respondInternalError 内部错误，对外统一文案。
func respondInternalError(ctx *gin.Context, err error) {
	respondError(ctx, http.StatusInternalServerError, "服务器内部错误", err)
}

// respondClientError 返回业务错误：仅当 err 的消息恰好命中 allowed 白名单时
// 才把该业务提示返回给客户端，否则返回 fallback。
// 白名单中的文案均由服务层显式构造，不含主机、SQL、路径等内部信息。
func respondClientError(ctx *gin.Context, status int, err error, fallback string, allowed ...string) {
	logRequestError(ctx, err)
	msg := fallback
	if err != nil {
		for _, a := range allowed {
			if err.Error() == a {
				msg = a
				break
			}
		}
	}
	ctx.JSON(status, gin.H{"error": msg})
}
