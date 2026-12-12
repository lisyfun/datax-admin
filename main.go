package main

import (
	"context"
	"datax-admin/config"
	"datax-admin/middleware"
	"datax-admin/models"
	"datax-admin/routes"
	"datax-admin/services"
	"datax-admin/utils/cache"
	"datax-admin/utils/logger"
	"datax-admin/utils/secret"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	// 初始化配置
	config.InitConfig()

	// 初始化日志系统
	if err := logger.Init(); err != nil {
		logger.Fatal("初始化日志系统失败: %v", err)
	}

	// 初始化敏感数据加密（必须在数据库初始化前完成，GORM 钩子会用到）
	if config.GlobalConfig.Security.EncryptionKey == "" {
		logger.Info("未配置 security.encryption_key，将使用 data/encryption.key（请持久化该文件，丢失后无法解密已有凭据）")
	}
	if err := secret.Init(config.GlobalConfig.Security.EncryptionKey); err != nil {
		logger.Fatal("初始化敏感数据加密失败: %v", err)
	}

	// 初始化数据库
	models.InitDB()

	// 首次启动时把配置文件中的 SSH/Kafka/Redis 安全策略写入数据库作为初始值；
	// 之后以数据库（管理后台「系统管理 → 安全设置」）为准，修改后立即生效。
	if err := services.GetSecuritySettingsService().SeedFromConfig(); err != nil {
		logger.Error("初始化安全策略配置失败（将回退到配置文件）: %v", err)
	}

	// 初始化加密中间件
	if err := middleware.InitCrypto(); err != nil {
		logger.Fatal("加密中间件初始化失败: %v", err)
	}

	// 初始化任务调度器并加载运行中的任务
	jobService := services.GetJobService()
	if err := jobService.InitJobScheduler(); err != nil {
		logger.Error("初始化任务调度器失败: %v", err)
	} else {
		logger.Info("任务调度器初始化成功")
	}

	// 初始化服务
	kafkaService := services.NewKafkaService()
	kafkaTopicService := services.NewKafkaTopicService(kafkaService)

	// 启动Kafka集群健康检查
	kafkaService.StartClusterHealthCheck(10 * time.Minute)

	// 启动主题同步任务
	kafkaTopicService.StartTopicSyncTask(5 * time.Minute)

	// 启动任务日志清理器
	var logCleaner *services.JobLogCleaner
	if config.GlobalConfig.JobLog.AutoCleanup {
		logCleaner = services.NewJobLogCleaner(time.Duration(config.GlobalConfig.JobLog.MaxAge) * 24 * time.Hour)
		logCleaner.StartAutoCleanup()
		logger.Info("任务日志自动清理器已启动，保留天数: %d", config.GlobalConfig.JobLog.MaxAge)
	}

	// 设置gin模式
	gin.SetMode(config.GlobalConfig.Server.Mode)

	// 创建路由
	r := gin.New()

	// 配置可信反向代理：默认不信任任何代理，避免客户端伪造 X-Forwarded-For
	// 绕过登录限流等基于来源 IP 的保护。部署在 nginx 之后时请配置
	// server.trusted_proxies（例如 ["127.0.0.1", "::1"]）。
	if len(config.GlobalConfig.Server.TrustedProxies) > 0 {
		if err := r.SetTrustedProxies(config.GlobalConfig.Server.TrustedProxies); err != nil {
			logger.Fatal("配置可信代理失败: %v", err)
		}
	} else if err := r.SetTrustedProxies(nil); err != nil {
		logger.Fatal("设置可信代理失败: %v", err)
	}

	// 使用自定义日志中间件
	// r.Use(middleware.GinLogger())
	r.Use(gin.Recovery())

	// 限制文件上传解析时占用的内存：超过该阈值的部分写入临时文件。
	// 单个文件大小上限仍由 server.max_file_size 控制。
	maxMemory := config.GlobalConfig.Server.MaxFileSize
	if maxMemory <= 0 || maxMemory > 32 {
		maxMemory = 32
	}
	r.MaxMultipartMemory = maxMemory << 20

	// 注册路由
	routes.SetupRoutes(r)

	// 启动 HTTP 服务器，显式设置超时，避免慢速连接长期占用资源。
	// 监听地址可通过 server.listen_addr 配置；生产环境建议仅监听 127.0.0.1，
	// 由同机 nginx 反向代理并终止 TLS，避免管理端口直接暴露到公网。
	addr := config.GlobalConfig.Server.EffectiveListenAddr()
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: config.GlobalConfig.Server.EffectiveReadHeaderTimeout(),
		ReadTimeout:       config.GlobalConfig.Server.EffectiveReadTimeout(),
		WriteTimeout:      config.GlobalConfig.Server.EffectiveWriteTimeout(),
		IdleTimeout:       config.GlobalConfig.Server.EffectiveIdleTimeout(),
	}
	// 监听系统终止信号，执行优雅停机
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	srvErrCh := make(chan error, 1)
	go func() {
		logger.Info("服务启动成功，监听地址 %s（生产环境建议仅监听 127.0.0.1 并由 nginx 反向代理）", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErrCh <- err
		}
	}()

	select {
	case err := <-srvErrCh:
		logger.Fatal("服务启动失败: %v", err)
	case <-signalCtx.Done():
		logger.Info("收到退出信号，开始优雅停机...")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP 服务优雅关闭失败: %v", err)
	}

	// 停止后台定时任务与资源池
	kafkaService.StopHealthCheck()
	kafkaTopicService.StopTopicSyncTask()
	if logCleaner != nil {
		logCleaner.Stop()
	}
	services.StopDashboardService()
	cache.GetManager().Stop()

	if models.DB != nil {
		if sqlDB, err := models.DB.DB(); err == nil {
			if closeErr := sqlDB.Close(); closeErr != nil {
				logger.Error("关闭数据库连接池失败: %v", closeErr)
			}
		}
	}

	logger.Info("服务已优雅退出")
	_ = logger.Close()
}
