package v1

import (
	"datax-admin/controllers"
	"datax-admin/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterOperationLogRoutes 注册操作日志相关路由
func RegisterOperationLogRoutes(authenticated *gin.RouterGroup) {
	logController := controllers.NewOperationLogController()

	// 查看权限与删除/清空权限分离：删除类操作仅限管理员，
	// 避免只读日志权限即可销毁审计记录。
	logPerm := middleware.RequirePermission("system.logs")
	deletePerm := middleware.RequireAdmin()
	authenticated.GET("/operation-logs", logPerm, logController.GetLogList)
	authenticated.DELETE("/operation-logs/:id", deletePerm, logController.DeleteLog)
	authenticated.POST("/operation-logs/batch-delete", deletePerm, logController.BatchDeleteLogs)
	authenticated.POST("/operation-logs/clear", deletePerm, logController.ClearLogs)
}
