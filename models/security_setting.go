package models

import "time"

// SecuritySetting 存储可由管理后台动态修改的 SSH/Kafka/Redis 安全策略。
// 单行表（ID=1）：首次启动时用配置文件中的值作为初始种子，之后以数据库为准，
// 保存后由 SecuritySettingsService 刷新内存缓存，下一次连接/命令即生效。
type SecuritySetting struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// SSH 主机密钥校验
	SSHInsecureIgnoreHostKey bool `gorm:"default:false;not null" json:"ssh_insecure_ignore_host_key"`
	SSHStrictHostKeyChecking bool `gorm:"default:true;not null" json:"ssh_strict_host_key_checking"`
	SSHTrustOnFirstUse       bool `gorm:"default:false;not null" json:"ssh_trust_on_first_use"`

	// Kafka TLS
	KafkaInsecureSkipVerify bool `gorm:"default:false;not null" json:"kafka_insecure_skip_verify"`

	// Redis 安全策略
	RedisInsecureSkipVerify     bool   `gorm:"default:false;not null" json:"redis_insecure_skip_verify"`
	RedisAllowedHosts           string `gorm:"type:text" json:"redis_allowed_hosts"` // JSON []string
	RedisAllowDangerousCommands bool   `gorm:"default:false;not null" json:"redis_allow_dangerous_commands"`

	UpdatedBy     uint      `gorm:"default:0" json:"updated_by"`
	UpdatedByName string    `gorm:"size:100;default:''" json:"updated_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定表名
func (SecuritySetting) TableName() string {
	return "security_settings"
}
