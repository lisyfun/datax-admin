package controllers

import (
	"datax-admin/services"
	"datax-admin/types"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ShellPolicyController Shell 任务安全策略控制器
type ShellPolicyController struct {
	policyService *services.ShellPolicyService
}

// NewShellPolicyController 创建 Shell 安全策略控制器
func NewShellPolicyController() *ShellPolicyController {
	return &ShellPolicyController{
		policyService: services.GetShellPolicyService(),
	}
}

func isShellPolicyValidationError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.HasPrefix(msg, "不支持的脚本解释器") ||
		strings.HasPrefix(msg, "脚本最大长度必须在") ||
		strings.HasPrefix(msg, "工作目录白名单") ||
		strings.HasPrefix(msg, "启用 Shell 任务时") ||
		msg == "策略参数不能为空" ||
		msg == "校验请求不能为空"
}

// GetShellPolicy 获取当前生效的 Shell 安全策略
func (c *ShellPolicyController) GetShellPolicy(ctx *gin.Context) {
	dto, err := c.policyService.GetPolicy()
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取 Shell 安全策略失败", err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": dto})
}

// UpdateShellPolicy 更新 Shell 安全策略（仅管理员）
func (c *ShellPolicyController) UpdateShellPolicy(ctx *gin.Context) {
	var req types.UpdateShellPolicyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	operatorID := ctx.GetUint("userID")
	operatorName := ctx.GetString("username")

	dto, err := c.policyService.UpdatePolicy(operatorID, operatorName, &req)
	if err != nil {
		services.LogOperation(
			operatorID,
			operatorName,
			"job",
			"update",
			"更新 Shell 安全策略失败",
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
			req,
			0,
			err.Error(),
		)
		if isShellPolicyValidationError(err) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		respondError(ctx, http.StatusInternalServerError, "更新 Shell 安全策略失败", err)
		return
	}

	services.LogOperation(
		operatorID,
		operatorName,
		"job",
		"update",
		"更新 Shell 安全策略成功",
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		req,
		1,
		"",
	)

	ctx.JSON(http.StatusOK, gin.H{"data": dto})
}

// ValidateShellScript 使用 AST 安全策略预检 Shell 脚本（支持传入草稿 policy 做保存前 dry-run）
func (c *ShellPolicyController) ValidateShellScript(ctx *gin.Context) {
	var req types.ValidateShellScriptRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	res, err := c.policyService.ValidateScript(&req)
	if err != nil {
		if isShellPolicyValidationError(err) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		respondError(ctx, http.StatusInternalServerError, "Shell 脚本安全校验失败", err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": res})
}
