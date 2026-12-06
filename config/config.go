package config

import (
	"log"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"db"`
	DataX    DataXConfig    `mapstructure:"datax"`
	Logger   LoggerConfig   `mapstructure:"logger"`
	Auth     AuthConfig     `mapstructure:"auth"`
	JobLog   JobLogConfig   `mapstructure:"job_log"`
	Init     InitDataConfig `mapstructure:"init"`
	Security SecurityConfig `mapstructure:"security"`
	SSH      SSHConfig      `mapstructure:"ssh"`
	Kafka    KafkaConfig    `mapstructure:"kafka"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Job      JobConfig      `mapstructure:"job"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	// ListenAddr 实际监听地址（例如 "127.0.0.1:28080"）。
	// 为空时回退到 Port。生产环境建议仅监听 127.0.0.1，由同机 nginx 反向代理，
	// 避免管理端口直接暴露到公网。
	ListenAddr string `mapstructure:"listen_addr"`
	Mode       string `mapstructure:"mode"`
	BasePath   string `mapstructure:"base_path"`
	// MaxFileSize 单个上传文件的大小上限（MB），同时作为整个 multipart 请求体的上限。
	MaxFileSize int64 `mapstructure:"max_file_size"`
	// MaxJSONBodyMB JSON 请求体大小上限（MB）。
	MaxJSONBodyMB int64 `mapstructure:"max_json_body_mb"`
	// ReadHeaderTimeoutSeconds 读取请求头的超时（秒），防御慢速请求头攻击。
	ReadHeaderTimeoutSeconds int `mapstructure:"read_header_timeout"`
	// ReadTimeoutSeconds 读取整个请求（含请求体）的超时（秒）。
	ReadTimeoutSeconds int `mapstructure:"read_timeout"`
	// WriteTimeoutSeconds 写响应的超时（秒）。0 表示不限制（大文件下载等）。
	WriteTimeoutSeconds int `mapstructure:"write_timeout"`
	// IdleTimeoutSeconds keep-alive 空闲连接超时（秒）。
	IdleTimeoutSeconds int `mapstructure:"idle_timeout"`
	// AllowedOrigins CORS 允许的来源。为空表示不放开任何跨域请求（仅同源可用）。
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	// CORSAllowCredentials 是否允许跨域请求携带 Cookie。
	// 默认 false；只有显式配置为 true 且 AllowedOrigins 非空时才生效。
	CORSAllowCredentials bool `mapstructure:"cors_allow_credentials"`
	// TrustedProxies 可信反向代理的 IP/CIDR 列表。
	// 为空时不信任任何代理的 X-Forwarded-For，避免客户端伪造来源 IP。
	TrustedProxies []string `mapstructure:"trusted_proxies"`
}

// EffectiveListenAddr 返回实际监听地址。
func (c ServerConfig) EffectiveListenAddr() string {
	if c.ListenAddr != "" {
		return c.ListenAddr
	}
	return c.Port
}

// EffectiveReadHeaderTimeout 返回读取请求头超时。
func (c ServerConfig) EffectiveReadHeaderTimeout() time.Duration {
	if c.ReadHeaderTimeoutSeconds <= 0 {
		return 10 * time.Second
	}
	return time.Duration(c.ReadHeaderTimeoutSeconds) * time.Second
}

// EffectiveReadTimeout 返回读取请求超时，0 表示不限制。
func (c ServerConfig) EffectiveReadTimeout() time.Duration {
	return time.Duration(c.ReadTimeoutSeconds) * time.Second
}

// EffectiveWriteTimeout 返回写响应超时，0 表示不限制。
func (c ServerConfig) EffectiveWriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSeconds) * time.Second
}

// EffectiveIdleTimeout 返回空闲连接超时。
func (c ServerConfig) EffectiveIdleTimeout() time.Duration {
	if c.IdleTimeoutSeconds <= 0 {
		return 120 * time.Second
	}
	return time.Duration(c.IdleTimeoutSeconds) * time.Second
}

// EffectiveMaxJSONBodyBytes 返回 JSON 请求体上限，默认 16MB。
func (c ServerConfig) EffectiveMaxJSONBodyBytes() int64 {
	if c.MaxJSONBodyMB <= 0 {
		return 16 << 20
	}
	return c.MaxJSONBodyMB << 20
}

// EffectiveMaxUploadBytes 返回 multipart 请求体总大小上限。
func (c ServerConfig) EffectiveMaxUploadBytes() int64 {
	size := c.MaxFileSize
	if size <= 0 {
		size = 100
	}
	return size << 20
}

type DatabaseConfig struct {
	Type            string `mapstructure:"type"` // 数据库类型: mysql, postgres, gaussdb
	Host            string `mapstructure:"host"`
	Port            string `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	LogMode         string `mapstructure:"log_mode"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	TimeZone        string `mapstructure:"time_zone"`
	Charset         string `mapstructure:"charset"`
	SSLMode         string `mapstructure:"ssl_mode"` // PostgreSQL SSL模式
	Schema          string `mapstructure:"schema"`   // PostgreSQL Schema
}

type DataXConfig struct {
	Home string `mapstructure:"home"`
	Bin  string `mapstructure:"bin"`
}

type LoggerConfig struct {
	LogPath    string `mapstructure:"log_path"`    // 日志文件路径
	MaxSize    int    `mapstructure:"max_size"`    // 单个日志文件最大大小（MB）
	MaxBackups int    `mapstructure:"max_backups"` // 最大保留的旧日志文件数
	MaxAge     int    `mapstructure:"max_age"`     // 日志文件保留的最大天数
	Compress   bool   `mapstructure:"compress"`    // 是否压缩旧日志文件
}

// AuthConfig Auth配置
type AuthConfig struct {
	Secret        string `mapstructure:"secret"`         // Session 密钥（建议用 AUTH_SECRET 环境变量注入）
	Expiration    int    `mapstructure:"expiration"`     // Session 过期时间(秒)
	AllowRegister bool   `mapstructure:"allow_register"` // 是否允许公开注册（默认 false）
	CookieSecure  bool   `mapstructure:"cookie_secure"`  // 是否只通过 HTTPS 发送会话 Cookie
	// LoginLimit 登录失败锁定策略。
	LoginLimit LoginLimitConfig `mapstructure:"login_limit"`
}

// LoginLimitConfig 登录失败锁定（进程内实现）。
//
// 注意：限流状态保存在当前进程内存中，多实例部署时各实例独立计数，
// 攻击者可以通过打到不同实例来放大尝试次数。多实例场景应改为在网关或
// Redis 等共享存储中限流。默认关闭，避免攻击者用错误密码把所有账号锁死
// （账户锁定 DoS）。
type LoginLimitConfig struct {
	// Enabled 是否启用登录失败锁定，默认 false。
	Enabled bool `mapstructure:"enabled"`
	// MaxAttempts 同一 IP + 用户名在窗口内的最大失败次数。
	MaxAttempts int `mapstructure:"max_attempts"`
	// MaxAttemptsPerUser 同一用户名（不限 IP）在窗口内的最大失败次数。
	MaxAttemptsPerUser int `mapstructure:"max_attempts_per_user"`
	// MaxAttemptsPerIP 同一 IP（不限用户名）在窗口内的最大失败次数，用于限制撞库扫描。
	MaxAttemptsPerIP int `mapstructure:"max_attempts_per_ip"`
	// WindowSeconds 统计窗口（秒），默认 900。
	WindowSeconds int `mapstructure:"window_seconds"`
}

// EffectiveWindow 返回统计窗口。
func (c LoginLimitConfig) EffectiveWindow() time.Duration {
	if c.WindowSeconds <= 0 {
		return 15 * time.Minute
	}
	return time.Duration(c.WindowSeconds) * time.Second
}

// SecurityConfig 敏感数据加密配置
type SecurityConfig struct {
	// EncryptionKey 用于加密数据库中的 SSH/Kafka/Redis 凭据。
	// 为空时使用 SECURITY_ENCRYPTION_KEY 环境变量，或自动生成 data/encryption.key。
	EncryptionKey string `mapstructure:"encryption_key"`
}

// KafkaConfig Kafka 客户端安全配置
type KafkaConfig struct {
	// InsecureSkipVerify 跳过 TLS 证书与主机名校验。
	// 危险：仅建议在测试环境使用，生产环境应配置 ca_file 或使用受信任证书。
	InsecureSkipVerify bool `mapstructure:"insecure_skip_verify"`
	// CAFile 自签 CA 证书路径（PEM），用于校验 Kafka broker 证书。
	CAFile string `mapstructure:"ca_file"`
}

// RedisConfig Redis 客户端安全配置。
type RedisConfig struct {
	// InsecureSkipVerify 跳过 TLS 证书与主机名校验（仅测试环境使用）。
	InsecureSkipVerify bool `mapstructure:"insecure_skip_verify"`
	// CAFile 自签 CA 证书路径（PEM）。
	CAFile string `mapstructure:"ca_file"`
	// AllowedHosts 允许连接的 Redis 主机白名单（精确主机名或 CIDR）。
	// 为空表示不限制（保持向后兼容）；生产环境建议配置以限制可探测的内网目标。
	AllowedHosts []string `mapstructure:"allowed_hosts"`
	// AllowDangerousCommands 是否允许通过命令控制台执行危险命令。
	// 默认 false，始终拦截 CONFIG/SLAVEOF/MODULE/DEBUG/FLUSHALL 等命令。
	AllowDangerousCommands bool `mapstructure:"allow_dangerous_commands"`
}

// JobConfig 任务安全配置
type JobConfig struct {
	Shell ShellJobConfig `mapstructure:"shell"`
	HTTP  HTTPJobConfig  `mapstructure:"http"`
}

// ShellJobConfig Shell 任务安全配置。
// Shell 任务等价于在服务器上执行任意命令，默认关闭，需显式开启。
type ShellJobConfig struct {
	Enabled bool `mapstructure:"enabled"`
	// AllowedCommands 命令白名单（按完整命令字符串精确匹配）。
	// 为空表示开启后允许任意命令（不推荐）。
	AllowedCommands []string `mapstructure:"allowed_commands"`
}

// HTTPJobConfig HTTP 任务安全配置（SSRF 与资源限制）。
type HTTPJobConfig struct {
	// AllowPrivateNetworks 是否允许访问 loopback/私网/link-local/云元数据地址。
	// 默认 false，禁止访问内网目标。
	AllowPrivateNetworks bool `mapstructure:"allow_private_networks"`
	// AllowedHosts 允许访问的主机白名单（精确主机名或 *.example.com）。
	// 为空表示除内网地址外不限制。
	AllowedHosts []string `mapstructure:"allowed_hosts"`
	// TimeoutSeconds 强制超时时间（秒），默认 30，必须大于 0。
	TimeoutSeconds int `mapstructure:"timeout_seconds"`
	// MaxResponseBytes 响应体写入日志的最大字节数，默认 1MB。
	MaxResponseBytes int64 `mapstructure:"max_response_bytes"`
}

// SSHConfig SSH 连接安全配置
type SSHConfig struct {
	KnownHostsPath string `mapstructure:"known_hosts_path"` // known_hosts 路径，为空使用 data/known_hosts
	// InsecureIgnoreHostKey 完全跳过主机密钥校验。危险：仅建议测试环境使用。
	InsecureIgnoreHostKey bool `mapstructure:"insecure_ignore_host_key"`
	// StrictHostKeyChecking 严格模式（默认 true）：拒绝 known_hosts 中不存在的主机。
	// 使用指针以区分「未配置」（默认 true）与显式 false。
	StrictHostKeyChecking *bool `mapstructure:"strict_host_key_checking"`
	// TrustOnFirstUse 首次连接未知主机时，将其主机密钥写入 known_hosts 并放行（TOFU）。
	// 默认 false。仅在确实需要自动化纳管新主机时显式开启。
	TrustOnFirstUse bool `mapstructure:"trust_on_first_use"`
}

// IsStrictHostKeyChecking 返回是否启用严格主机密钥校验（默认 true）。
func (c SSHConfig) IsStrictHostKeyChecking() bool {
	if c.StrictHostKeyChecking == nil {
		return true
	}
	return *c.StrictHostKeyChecking
}

// JobLogConfig 任务日志配置
type JobLogConfig struct {
	MaxAge      int  `mapstructure:"max_age"`      // 日志保留天数
	AutoCleanup bool `mapstructure:"auto_cleanup"` // 是否启用自动清理
}

type InitDataConfig struct {
	ForceReset      bool   `mapstructure:"force_reset"`      // 是否强制重新初始化数据
	DefaultPassword string `mapstructure:"default_password"` // 默认管理员密码
	// PasswordFile 随机生成的初始管理员口令写入位置（权限 0600）。
	// 口令不会写入 stdout 或 logs/app.log。默认为 data/initial_admin_password.txt。
	PasswordFile string `mapstructure:"password_file"`
}

// EffectivePasswordFile 返回初始管理员口令文件的路径。
func (c InitDataConfig) EffectivePasswordFile() string {
	if c.PasswordFile != "" {
		return c.PasswordFile
	}
	return "data/initial_admin_password.txt"
}

var GlobalConfig Config

// EffectiveTimeout 返回 HTTP 任务的有效超时时间。
func (c HTTPJobConfig) EffectiveTimeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return 30 * time.Second
	}
	return time.Duration(c.TimeoutSeconds) * time.Second
}

// EffectiveMaxResponseBytes 返回 HTTP 任务响应的最大记录字节数。
func (c HTTPJobConfig) EffectiveMaxResponseBytes() int64 {
	if c.MaxResponseBytes <= 0 {
		return 1 << 20 // 1MB
	}
	return c.MaxResponseBytes
}

func InitConfig() {
	InitConfigWithFile("")
}

func InitConfigWithFile(configFile string) {
	cfg, err := loadConfigFromFile(configFile)
	if err != nil {
		log.Fatalf("%v", err)
	}
	GlobalConfig = cfg
}

// bindEnvKeys 显式绑定所有支持通过环境变量注入的配置项。
// viper 的 AutomaticEnv 在 Unmarshal 时不会读取 YAML 中缺失的键，
// 显式 BindEnv 可确保即使配置文件省略某键，对应环境变量依然生效。
func bindEnvKeys(v *viper.Viper) {
	// db.dbname 同时兼容 DB_DBNAME（viper 默认映射）与 DB_NAME（README 文档约定）
	_ = v.BindEnv("db.dbname", "DB_DBNAME", "DB_NAME")

	keys := []string{
		// server
		"server.port",
		"server.listen_addr",
		"server.mode",
		"server.base_path",
		"server.max_file_size",
		"server.max_json_body_mb",
		"server.read_header_timeout",
		"server.read_timeout",
		"server.write_timeout",
		"server.idle_timeout",
		"server.cors_allow_credentials",
		// db
		"db.type",
		"db.host",
		"db.port",
		"db.username",
		"db.password",
		"db.log_mode",
		"db.max_idle_conns",
		"db.max_open_conns",
		"db.conn_max_lifetime",
		"db.time_zone",
		"db.charset",
		"db.ssl_mode",
		"db.schema",
		// datax
		"datax.home",
		"datax.bin",
		// logger
		"logger.log_path",
		"logger.max_size",
		"logger.max_backups",
		"logger.max_age",
		"logger.compress",
		// auth
		"auth.secret",
		"auth.expiration",
		"auth.allow_register",
		"auth.cookie_secure",
		"auth.login_limit.enabled",
		"auth.login_limit.max_attempts",
		"auth.login_limit.max_attempts_per_user",
		"auth.login_limit.max_attempts_per_ip",
		"auth.login_limit.window_seconds",
		// job_log
		"job_log.max_age",
		"job_log.auto_cleanup",
		// init
		"init.force_reset",
		"init.default_password",
		"init.password_file",
		// security
		"security.encryption_key",
		// ssh
		"ssh.known_hosts_path",
		"ssh.insecure_ignore_host_key",
		"ssh.strict_host_key_checking",
		"ssh.trust_on_first_use",
		// kafka
		"kafka.insecure_skip_verify",
		"kafka.ca_file",
		// redis
		"redis.insecure_skip_verify",
		"redis.ca_file",
		"redis.allow_dangerous_commands",
		// job
		"job.shell.enabled",
		"job.http.allow_private_networks",
		"job.http.timeout_seconds",
		"job.http.max_response_bytes",
	}

	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}

func loadConfigFromFile(configFile string) (Config, error) {
	v := viper.New()
	if configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath("./")
	}

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	bindEnvKeys(v)

	if err := v.ReadInConfig(); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	// 布尔项显式按 parseBool 兼容更多值（1/0/true/false/yes/no/on/off）
	if val := v.GetString("auth.allow_register"); val != "" {
		cfg.Auth.AllowRegister = parseBool(val, cfg.Auth.AllowRegister)
	}
	if val := v.GetString("auth.cookie_secure"); val != "" {
		cfg.Auth.CookieSecure = parseBool(val, cfg.Auth.CookieSecure)
	}
	if val := v.GetString("ssh.insecure_ignore_host_key"); val != "" {
		cfg.SSH.InsecureIgnoreHostKey = parseBool(val, cfg.SSH.InsecureIgnoreHostKey)
	}
	if val := v.GetString("ssh.trust_on_first_use"); val != "" {
		cfg.SSH.TrustOnFirstUse = parseBool(val, cfg.SSH.TrustOnFirstUse)
	}
	if val := v.GetString("ssh.strict_host_key_checking"); val != "" {
		strict := parseBool(val, cfg.SSH.IsStrictHostKeyChecking())
		cfg.SSH.StrictHostKeyChecking = &strict
	}
	if val := v.GetString("server.cors_allow_credentials"); val != "" {
		cfg.Server.CORSAllowCredentials = parseBool(val, cfg.Server.CORSAllowCredentials)
	}
	if val := v.GetString("auth.login_limit.enabled"); val != "" {
		cfg.Auth.LoginLimit.Enabled = parseBool(val, cfg.Auth.LoginLimit.Enabled)
	}
	if val := v.GetString("job.shell.enabled"); val != "" {
		cfg.Job.Shell.Enabled = parseBool(val, cfg.Job.Shell.Enabled)
	}
	if val := v.GetString("job.http.allow_private_networks"); val != "" {
		cfg.Job.HTTP.AllowPrivateNetworks = parseBool(val, cfg.Job.HTTP.AllowPrivateNetworks)
	}
	if val := v.GetString("kafka.insecure_skip_verify"); val != "" {
		cfg.Kafka.InsecureSkipVerify = parseBool(val, cfg.Kafka.InsecureSkipVerify)
	}
	if val := v.GetString("redis.insecure_skip_verify"); val != "" {
		cfg.Redis.InsecureSkipVerify = parseBool(val, cfg.Redis.InsecureSkipVerify)
	}
	if val := v.GetString("redis.allow_dangerous_commands"); val != "" {
		cfg.Redis.AllowDangerousCommands = parseBool(val, cfg.Redis.AllowDangerousCommands)
	}
	if val := v.GetString("init.force_reset"); val != "" {
		cfg.Init.ForceReset = parseBool(val, cfg.Init.ForceReset)
	}
	if val := v.GetString("job_log.auto_cleanup"); val != "" {
		cfg.JobLog.AutoCleanup = parseBool(val, cfg.JobLog.AutoCleanup)
	}

	return cfg, nil
}

func parseBool(v string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
