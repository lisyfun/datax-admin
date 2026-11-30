package controllers

import (
	"datax-admin/middleware"
	"datax-admin/services"
	"datax-admin/types"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DashboardController 仪表盘控制器
type DashboardController struct {
	dashboardService *services.DashboardService
}

// NewDashboardController 创建仪表盘控制器
func NewDashboardController() *DashboardController {
	return &DashboardController{
		dashboardService: services.NewDashboardService(),
	}
}

// GetDashboardData 获取仪表盘数据。
//
// 最近登录记录（用户名/IP）与系统信息（OS、数据库版本、CPU/内存/磁盘等）
// 属于敏感信息：默认仅管理员可见；非管理员需要显式授予
// dashboard.logins / dashboard.system 权限后才能看到对应部分。
func (c *DashboardController) GetDashboardData(ctx *gin.Context) {
	resp, err := c.dashboardService.GetDashboardData()
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "获取仪表盘数据失败", err)
		return
	}

	userID := ctx.GetUint("userID")
	// HasAnyPermission 对管理员角色直接返回 true。
	showLogins, err := middleware.HasAnyPermission(userID, "dashboard.logins")
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "权限校验失败", err)
		return
	}
	showSystem, err := middleware.HasAnyPermission(userID, "dashboard.system")
	if err != nil {
		respondError(ctx, http.StatusInternalServerError, "权限校验失败", err)
		return
	}

	// 复制一份再裁剪，避免修改全局缓存中的共享对象。
	filtered := *resp
	if !showLogins {
		filtered.RecentLogins = nil
	}
	if !showSystem {
		filtered.SystemInfo = types.SystemInfo{}
	}

	ctx.JSON(http.StatusOK, filtered)
}
