package routes

import (
	"datax-admin/config"
	"datax-admin/middleware"
	v1 "datax-admin/routes/api/v1"
	"datax-admin/utils/logger"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 配置路由。
//
// 安全模型说明（L13）：本系统当前按「单租户、共享工作区」设计，
// 权限为功能级 RBAC（能否使用某类功能），不包含对象级/租户级归属校验。
// 即拥有任务、终端、Kafka、Redis 功能权限的用户可以看到并操作所有同类全局对象。
// 若需要多租户隔离，见 docs/security-model.md 中的方案与影响面说明。
func SetupRoutes(r *gin.Engine) {
	// 安全响应头
	r.Use(middleware.SecurityHeaders())

	// 请求体大小限制（必须在加密中间件读取请求体之前）
	r.Use(middleware.LimitRequestBody())

	// CORS 中间件配置。
	// 默认不放开任何跨域来源：只有显式配置 server.allowed_origins 才允许跨域，
	// 且只有显式设置 server.cors_allow_credentials=true 才允许携带 Cookie。
	allowed := config.GlobalConfig.Server.AllowedOrigins
	corsCfg := cors.Config{
		AllowOrigins:  allowed,
		AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders: []string{"Content-Length", "Content-Disposition"},
	}
	if len(allowed) == 0 {
		corsCfg.AllowOriginFunc = func(origin string) bool { return false }
		corsCfg.AllowCredentials = false
	} else {
		corsCfg.AllowCredentials = config.GlobalConfig.Server.CORSAllowCredentials
	}
	logger.Info("CORS 策略: allowed_origins=%v allow_credentials=%v", allowed, corsCfg.AllowCredentials)
	r.Use(cors.New(corsCfg))

	// 添加安全中间件
	// r.Use(middleware.SecurityMiddleware())

	// 初始化Session中间件 (新增)
	r.Use(middleware.InitSession())

	// 添加加密中间件
	r.Use(middleware.CryptoMiddleware())

	// WebSocket 路由 - 必须与普通 API 一样经过会话认证与权限校验
	wsGroup := r.Group(config.GlobalConfig.Server.BasePath + "/ws")
	wsGroup.Use(middleware.SessionAuth())
	v1.RegisterWebSocketRoutes(wsGroup)

	// API 路由组
	api := r.Group(config.GlobalConfig.Server.BasePath + "/api")
	{
		// API v1 路由组
		v1Group := api.Group("/v1")
		{
			// 公开路由
			public := v1Group.Group("")
			{
				v1.RegisterBaseRoutes(public)
				v1.RegisterAuthRoutes(public)
			}

			// 需要认证的路由 - 改为使用Session认证
			authenticated := v1Group.Group("")
			// authenticated.Use(middleware.JWTAuth()) // 注释掉JWT认证
			authenticated.Use(middleware.SessionAuth()) // 使用Session认证
			{
				v1.RegisterDashboardRoutes(authenticated)
				v1.RegisterUserRoutes(authenticated)
				v1.RegisterRoleRoutes(authenticated)
				v1.RegisterPermissionRoutes(authenticated)
				v1.RegisterJobRoutes(authenticated)
				v1.RegisterTerminalRoutes(authenticated)
				v1.RegisterKafkaRoutes(authenticated)
				v1.RegisterOperationLogRoutes(authenticated)
				v1.RegisterRedisRoutes(authenticated)
				v1.RegisterSystemRoutes(authenticated)
			}
		}
	}
}
