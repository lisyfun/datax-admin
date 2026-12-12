package v1

import (
	"datax-admin/controllers"
	"datax-admin/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterSystemRoutes 注册系统安全设置相关路由。
// 安全开关会直接影响 SSH/Kafka/Redis 的证书与主机密钥校验强度，仅管理员可读写。
func RegisterSystemRoutes(authenticated *gin.RouterGroup) {
	c := controllers.NewSecuritySettingsController()
	admin := middleware.RequireAdmin()

	authenticated.GET("/system/security-settings", admin, c.GetSecuritySettings)
	authenticated.PUT("/system/security-settings", admin, c.UpdateSecuritySettings)
}
