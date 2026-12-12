package controllers

import (
	"net/http"
	"strings"

	"datax-admin/services"
	"datax-admin/types"

	"github.com/gin-gonic/gin"
)

// SecuritySettingsController SSH/Kafka/Redis 安全设置控制器（仅管理员可访问）。
type SecuritySettingsController struct {
	settingsService *services.SecuritySettingsService
}

// NewSecuritySettingsController 创建安全设置控制器。
func NewSecuritySettingsController() *SecuritySettingsController {
	return &SecuritySettingsController{
		settingsService: services.GetSecuritySettingsService(),
	}
}

func isSecuritySettingsValidationError(err error) bool {
	if err == nil {
		return false
	}
	return strings.HasPrefix(err.Error(), "Redis 主机白名单")
}

// GetSecuritySettings 获取当前生效的安全设置。
func (c *SecuritySettingsController) GetSecuritySettings(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"data": c.settingsService.Get()})
}

// UpdateSecuritySettings 更新安全设置并立即生效。
func (c *SecuritySettingsController) UpdateSecuritySettings(ctx *gin.Context) {
	var req types.UpdateSecuritySettingsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondBindError(ctx, err)
		return
	}

	operatorID := ctx.GetUint("userID")
	operatorName := ctx.GetString("username")

	dto, err := c.settingsService.Update(operatorID, operatorName, &req)
	if err != nil {
		services.LogOperation(
			operatorID,
			operatorName,
			"system",
			"update",
			"更新安全设置失败",
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
			req,
			0,
			err.Error(),
		)
		if isSecuritySettingsValidationError(err) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		respondError(ctx, http.StatusInternalServerError, "更新安全设置失败", err)
		return
	}

	services.LogOperation(
		operatorID,
		operatorName,
		"system",
		"update",
		"更新安全设置成功",
		ctx.ClientIP(),
		ctx.GetHeader("User-Agent"),
		req,
		1,
		"",
	)

	ctx.JSON(http.StatusOK, gin.H{"data": dto})
}
