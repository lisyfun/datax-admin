package types

import "time"

// SecuritySettingsDTO 对外返回的 SSH/Kafka/Redis 安全策略配置。
// 这些配置存储在数据库并缓存在内存中，保存后立即生效，无需修改配置文件或重启服务。
type SecuritySettingsDTO struct {
	// SSH
	SSHInsecureIgnoreHostKey bool `json:"ssh_insecure_ignore_host_key"`
	SSHStrictHostKeyChecking bool `json:"ssh_strict_host_key_checking"`
	SSHTrustOnFirstUse       bool `json:"ssh_trust_on_first_use"`

	// Kafka
	KafkaInsecureSkipVerify bool `json:"kafka_insecure_skip_verify"`

	// Redis
	RedisInsecureSkipVerify     bool     `json:"redis_insecure_skip_verify"`
	RedisAllowedHosts           []string `json:"redis_allowed_hosts"`
	RedisAllowDangerousCommands bool     `json:"redis_allow_dangerous_commands"`

	UpdatedByName string     `json:"updated_by_name,omitempty"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
}

// UpdateSecuritySettingsRequest 更新安全策略配置请求。
type UpdateSecuritySettingsRequest struct {
	SSHInsecureIgnoreHostKey bool `json:"ssh_insecure_ignore_host_key"`
	SSHStrictHostKeyChecking bool `json:"ssh_strict_host_key_checking"`
	SSHTrustOnFirstUse       bool `json:"ssh_trust_on_first_use"`

	KafkaInsecureSkipVerify bool `json:"kafka_insecure_skip_verify"`

	RedisInsecureSkipVerify     bool     `json:"redis_insecure_skip_verify"`
	RedisAllowedHosts           []string `json:"redis_allowed_hosts"`
	RedisAllowDangerousCommands bool     `json:"redis_allow_dangerous_commands"`
}
