package v1

import (
	"datax-admin/controllers"
	"datax-admin/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterJobRoutes 注册任务管理相关路由
func RegisterJobRoutes(authenticated *gin.RouterGroup) {
	jobController := controllers.NewJobController()
	shellPolicyController := controllers.NewShellPolicyController()

	authenticated.GET("/jobs/shell-policy",
		middleware.RequirePermission("job.shell.execute", "job.list.query", "job.list", "job.list.create", "job.list.update", "job.list.execute"),
		shellPolicyController.GetShellPolicy,
	)
	authenticated.PUT("/jobs/shell-policy",
		middleware.RequireAdmin(),
		shellPolicyController.UpdateShellPolicy,
	)
	authenticated.POST("/jobs/shell-policy/validate",
		middleware.RequirePermission("job.shell.execute", "job.list.create", "job.list.update"),
		shellPolicyController.ValidateShellScript,
	)

	authenticated.POST("/jobs", middleware.RequirePermission("job.list.create"), jobController.CreateJob)
	authenticated.PUT("/jobs/:id", middleware.RequirePermission("job.list.update"), jobController.UpdateJob)
	authenticated.DELETE("/jobs/:id", middleware.RequirePermission("job.list.delete"), jobController.DeleteJob)
	authenticated.POST("/jobs/:id/start", middleware.RequirePermission("job.list.execute"), jobController.StartJob)
	authenticated.POST("/jobs/:id/stop", middleware.RequirePermission("job.list.execute"), jobController.StopJob)
	authenticated.POST("/jobs/:id/execute", middleware.RequirePermission("job.list.execute"), jobController.ExecuteJob)
	authenticated.POST("/jobs/execute", middleware.RequirePermission("job.list.execute"), jobController.ExecuteJobs)
	authenticated.GET("/jobs", middleware.RequirePermission("job.list.query", "job.list", "job.list.create", "job.list.update", "job.list.delete", "job.list.execute"), jobController.GetJobList)
	// 使用静态前缀 detail，避免与 /jobs/history 的静态段产生路由树冲突
	authenticated.GET("/jobs/detail/:id", middleware.RequirePermission("job.list.query", "job.list", "job.list.update", "job.list.execute"), jobController.GetJobDetail)
	authenticated.GET("/jobs/history", middleware.RequirePermission("job.history.query", "job.history"), jobController.GetJobHistoryList)
	authenticated.GET("/jobs/history/:id", middleware.RequirePermission("job.history.detail", "job.history.query", "job.history"), jobController.GetJobHistoryDetail)
	authenticated.GET("/jobs/history/:id/stream", middleware.RequirePermission("job.history.detail", "job.history.query", "job.history"), jobController.StreamJobHistoryLog)
	authenticated.POST("/jobs/history/:id/cancel", middleware.RequirePermission("job.list.execute"), jobController.CancelJobHistory)
	// 历史清理属于写操作，使用独立权限，避免只读查询权限即可删除历史与日志文件
	authenticated.POST("/jobs/history/clean", middleware.RequirePermission("job.history.delete"), jobController.CleanJobHistory)
}
