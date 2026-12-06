package models

import "time"

// ShellSecurityPolicy 存储数据库动态管理的 Shell 任务 AST 安全策略。
type ShellSecurityPolicy struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	Enabled             bool      `gorm:"default:false;not null" json:"enabled"`
	AllowedInterpreters string    `gorm:"type:text" json:"allowed_interpreters"` // JSON []string
	AllowedCommands     string    `gorm:"type:text" json:"allowed_commands"`     // JSON []string
	BlockedCommands     string    `gorm:"type:text" json:"blocked_commands"`     // JSON []string
	AllowedWorkDirs     string    `gorm:"type:text" json:"allowed_work_dirs"`    // JSON []string
	BlockCommandSubst   bool      `gorm:"default:true;not null" json:"block_command_subst"`
	BlockPipe           bool      `gorm:"default:false;not null" json:"block_pipe"`
	BlockRedirect       bool      `gorm:"default:false;not null" json:"block_redirect"`
	MaxScriptLength     int       `gorm:"default:16384;not null" json:"max_script_length"`
	UpdatedBy           uint      `gorm:"default:0" json:"updated_by"`
	UpdatedByName       string    `gorm:"size:100;default:''" json:"updated_by_name"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// TableName 指定表名
func (ShellSecurityPolicy) TableName() string {
	return "shell_security_policies"
}
