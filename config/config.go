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
	Type            string `mapstructure:"type"` // 数据库类型: mysql, postgres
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
	// 如果指定了配置文件，使用指定的文件
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		// 默认配置
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./")
	}

	viper.AutomaticEnv()

	replacer := strings.NewReplacer(".", "_")
	viper.SetEnvKeyReplacer(replacer)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		log.Fatalf("Error unmarshaling config: %s", err)
	}

	// 配置中的敏感项允许通过环境变量注入。
	// 注意：viper 的 AutomaticEnv 不会作用于 Unmarshal，这里显式回读。
	if GlobalConfig.Auth.Secret == "" {
		GlobalConfig.Auth.Secret = viper.GetString("auth.secret")
	}
	if GlobalConfig.Database.Password == "" {
		GlobalConfig.Database.Password = viper.GetString("db.password")
	}
	if GlobalConfig.Security.EncryptionKey == "" {
		GlobalConfig.Security.EncryptionKey = viper.GetString("security.encryption_key")
	}
	if GlobalConfig.Init.DefaultPassword == "" {
		GlobalConfig.Init.DefaultPassword = viper.GetString("init.default_password")
	}
	if GlobalConfig.SSH.KnownHostsPath == "" {
		GlobalConfig.SSH.KnownHostsPath = viper.GetString("ssh.known_hosts_path")
	}
	if GlobalConfig.Server.ListenAddr == "" {
		GlobalConfig.Server.ListenAddr = viper.GetString("server.listen_addr")
	}
	if GlobalConfig.Init.PasswordFile == "" {
		GlobalConfig.Init.PasswordFile = viper.GetString("init.password_file")
	}

	// 布尔项：环境变量优先级高于配置文件
	if v := viper.GetString("auth.allow_register"); v != "" {
		GlobalConfig.Auth.AllowRegister = parseBool(v, GlobalConfig.Auth.AllowRegister)
	}
	if v := viper.GetString("auth.cookie_secure"); v != "" {
		GlobalConfig.Auth.CookieSecure = parseBool(v, GlobalConfig.Auth.CookieSecure)
	}
	if v := viper.GetString("ssh.insecure_ignore_host_key"); v != "" {
		GlobalConfig.SSH.InsecureIgnoreHostKey = parseBool(v, GlobalConfig.SSH.InsecureIgnoreHostKey)
	}
	if v := viper.GetString("ssh.trust_on_first_use"); v != "" {
		GlobalConfig.SSH.TrustOnFirstUse = parseBool(v, GlobalConfig.SSH.TrustOnFirstUse)
	}
	if v := viper.GetString("ssh.strict_host_key_checking"); v != "" {
		strict := parseBool(v, GlobalConfig.SSH.IsStrictHostKeyChecking())
		GlobalConfig.SSH.StrictHostKeyChecking = &strict
	}
	if v := viper.GetString("server.cors_allow_credentials"); v != "" {
		GlobalConfig.Server.CORSAllowCredentials = parseBool(v, GlobalConfig.Server.CORSAllowCredentials)
	}
	if v := viper.GetString("auth.login_limit.enabled"); v != "" {
		GlobalConfig.Auth.LoginLimit.Enabled = parseBool(v, GlobalConfig.Auth.LoginLimit.Enabled)
	}
	if v := viper.GetString("job.shell.enabled"); v != "" {
		GlobalConfig.Job.Shell.Enabled = parseBool(v, GlobalConfig.Job.Shell.Enabled)
	}
	if v := viper.GetString("job.http.allow_private_networks"); v != "" {
		GlobalConfig.Job.HTTP.AllowPrivateNetworks = parseBool(v, GlobalConfig.Job.HTTP.AllowPrivateNetworks)
	}
	if v := viper.GetString("redis.insecure_skip_verify"); v != "" {
		GlobalConfig.Redis.InsecureSkipVerify = parseBool(v, GlobalConfig.Redis.InsecureSkipVerify)
	}
	if v := viper.GetString("redis.allow_dangerous_commands"); v != "" {
		GlobalConfig.Redis.AllowDangerousCommands = parseBool(v, GlobalConfig.Redis.AllowDangerousCommands)
	}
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
