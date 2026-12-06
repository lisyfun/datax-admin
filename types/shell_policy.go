package types

import "time"

// ShellSecurityPolicyDTO 对外返回及前端展示的 Shell 安全策略 DTO。
type ShellSecurityPolicyDTO struct {
	Enabled             bool       `json:"enabled"`
	AllowedInterpreters []string   `json:"allowed_interpreters"`
	AllowedCommands     []string   `json:"allowed_commands"`
	BlockedCommands     []string   `json:"blocked_commands"`
	AllowedWorkDirs     []string   `json:"allowed_work_dirs"`
	BlockCommandSubst   bool       `json:"block_command_subst"`
	BlockPipe           bool       `json:"block_pipe"`
	BlockRedirect       bool       `json:"block_redirect"`
	MaxScriptLength     int        `json:"max_script_length"`
	UpdatedByName       string     `json:"updated_by_name,omitempty"`
	UpdatedAt           *time.Time `json:"updated_at,omitempty"`
}

// UpdateShellPolicyRequest 更新 Shell 安全策略请求（也用于预检 dry-run 临时策略覆盖）。
type UpdateShellPolicyRequest struct {
	Enabled             bool     `json:"enabled"`
	AllowedInterpreters []string `json:"allowed_interpreters"`
	AllowedCommands     []string `json:"allowed_commands"`
	BlockedCommands     []string `json:"blocked_commands"`
	AllowedWorkDirs     []string `json:"allowed_work_dirs"`
	BlockCommandSubst   bool     `json:"block_command_subst"`
	BlockPipe           bool     `json:"block_pipe"`
	BlockRedirect       bool     `json:"block_redirect"`
	MaxScriptLength     int      `json:"max_script_length"`
}

// ValidateShellScriptRequest Shell 脚本 AST 策略预检请求。
type ValidateShellScriptRequest struct {
	Interpreter string                    `json:"interpreter"`
	Command     string                    `json:"command"`
	WorkDir     string                    `json:"work_dir"`
	Policy      *UpdateShellPolicyRequest `json:"policy,omitempty"`
}

// ValidateShellScriptResponse Shell 脚本 AST 策略预检结果。
type ValidateShellScriptResponse struct {
	Allowed           bool     `json:"allowed"`
	Reason            string   `json:"reason"`
	ExtractedCommands []string `json:"extracted_commands"`
	Warnings          []string `json:"warnings"`
}
