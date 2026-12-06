package services

import (
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/types"
	"datax-admin/utils/shellpolicy"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"gorm.io/gorm"
)

// ShellPolicyService 提供 DB 持久化 + 内存缓存的 Shell 安全策略管理与 AST 校验。
type ShellPolicyService struct {
	mu           sync.RWMutex
	cached       *types.ShellSecurityPolicyDTO
	cachedDB     *gorm.DB
	testOverride *shellpolicy.Policy
}

var (
	shellPolicyServiceOnce     sync.Once
	shellPolicyServiceInstance *ShellPolicyService
)

// GetShellPolicyService 获取全局单例 ShellPolicyService。
func GetShellPolicyService() *ShellPolicyService {
	shellPolicyServiceOnce.Do(func() {
		shellPolicyServiceInstance = &ShellPolicyService{}
	})
	return shellPolicyServiceInstance
}

// NewShellPolicyService 创建独立的 ShellPolicyService 实例（便于单元测试隔离）。
func NewShellPolicyService() *ShellPolicyService {
	return &ShellPolicyService{}
}

// setTestOverride 仅用于同包单元测试覆盖内存策略；传入 nil 清除覆盖。
func (s *ShellPolicyService) setTestOverride(p *shellpolicy.Policy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p == nil {
		s.testOverride = nil
		return
	}
	cp := shellpolicy.NormalizePolicy(*p)
	s.testOverride = &cp
}

// InvalidateCache 清空内存缓存，下次读取时从数据库重新加载。
func (s *ShellPolicyService) InvalidateCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = nil
	s.cachedDB = nil
}

// seedPolicyFromConfig 生成默认初始策略（若 YAML 显式配置了 job.shell，则无缝继承作为初始种子）。
func seedPolicyFromConfig() shellpolicy.Policy {
	p := shellpolicy.DefaultPolicy()
	cfg := config.GlobalConfig.Job.Shell
	if cfg.Enabled {
		p.Enabled = true
	}
	if len(cfg.AllowedCommands) > 0 {
		p.AllowedCommands = shellpolicy.NormalizeList(cfg.AllowedCommands, false)
	}
	return shellpolicy.NormalizePolicy(p)
}

func marshalStringSlice(list []string) string {
	if list == nil {
		list = []string{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func unmarshalStringSlice(raw string, fallback []string) []string {
	if raw == "" {
		if fallback != nil {
			out := make([]string, len(fallback))
			copy(out, fallback)
			return out
		}
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		if fallback != nil {
			out := make([]string, len(fallback))
			copy(out, fallback)
			return out
		}
		return []string{}
	}
	if list == nil {
		return []string{}
	}
	return list
}

func policyToModel(p shellpolicy.Policy, operatorID uint, operatorName string) models.ShellSecurityPolicy {
	norm := shellpolicy.NormalizePolicy(p)
	return models.ShellSecurityPolicy{
		Enabled:             norm.Enabled,
		AllowedInterpreters: marshalStringSlice(norm.AllowedInterpreters),
		AllowedCommands:     marshalStringSlice(norm.AllowedCommands),
		BlockedCommands:     marshalStringSlice(norm.BlockedCommands),
		AllowedWorkDirs:     marshalStringSlice(norm.AllowedWorkDirs),
		BlockCommandSubst:   norm.BlockCommandSubst,
		BlockPipe:           norm.BlockPipe,
		BlockRedirect:       norm.BlockRedirect,
		MaxScriptLength:     norm.MaxScriptLength,
		UpdatedBy:           operatorID,
		UpdatedByName:       operatorName,
	}
}

func modelToDTO(m *models.ShellSecurityPolicy) *types.ShellSecurityPolicyDTO {
	interps := shellpolicy.NormalizeList(unmarshalStringSlice(m.AllowedInterpreters, shellpolicy.DefaultAllowedInterpreters()), true)
	allowedCmds := shellpolicy.NormalizeList(unmarshalStringSlice(m.AllowedCommands, []string{}), false)
	blockedCmds := shellpolicy.NormalizeList(unmarshalStringSlice(m.BlockedCommands, []string{}), false)
	workDirs := shellpolicy.NormalizeWorkDirs(unmarshalStringSlice(m.AllowedWorkDirs, []string{}))
	maxLen := m.MaxScriptLength
	if maxLen <= 0 {
		maxLen = shellpolicy.DefaultMaxScriptLength
	}
	dto := &types.ShellSecurityPolicyDTO{
		Enabled:             m.Enabled,
		AllowedInterpreters: interps,
		AllowedCommands:     allowedCmds,
		BlockedCommands:     blockedCmds,
		AllowedWorkDirs:     workDirs,
		BlockCommandSubst:   m.BlockCommandSubst,
		BlockPipe:           m.BlockPipe,
		BlockRedirect:       m.BlockRedirect,
		MaxScriptLength:     maxLen,
		UpdatedByName:       m.UpdatedByName,
	}
	if !m.UpdatedAt.IsZero() {
		t := m.UpdatedAt
		dto.UpdatedAt = &t
	}
	return dto
}

func dtoToPolicy(dto *types.ShellSecurityPolicyDTO) shellpolicy.Policy {
	if dto == nil {
		return shellpolicy.DefaultPolicy()
	}
	return shellpolicy.Policy{
		Enabled:             dto.Enabled,
		AllowedInterpreters: append([]string{}, dto.AllowedInterpreters...),
		AllowedCommands:     append([]string{}, dto.AllowedCommands...),
		BlockedCommands:     append([]string{}, dto.BlockedCommands...),
		AllowedWorkDirs:     append([]string{}, dto.AllowedWorkDirs...),
		BlockCommandSubst:   dto.BlockCommandSubst,
		BlockPipe:           dto.BlockPipe,
		BlockRedirect:       dto.BlockRedirect,
		MaxScriptLength:     dto.MaxScriptLength,
	}
}

func clonePolicyDTO(src *types.ShellSecurityPolicyDTO) *types.ShellSecurityPolicyDTO {
	if src == nil {
		return nil
	}
	cp := *src
	cp.AllowedInterpreters = append([]string{}, src.AllowedInterpreters...)
	cp.AllowedCommands = append([]string{}, src.AllowedCommands...)
	cp.BlockedCommands = append([]string{}, src.BlockedCommands...)
	cp.AllowedWorkDirs = append([]string{}, src.AllowedWorkDirs...)
	if src.UpdatedAt != nil {
		t := *src.UpdatedAt
		cp.UpdatedAt = &t
	}
	return &cp
}

func policyToDTO(p shellpolicy.Policy) *types.ShellSecurityPolicyDTO {
	norm := shellpolicy.NormalizePolicy(p)
	return &types.ShellSecurityPolicyDTO{
		Enabled:             norm.Enabled,
		AllowedInterpreters: norm.AllowedInterpreters,
		AllowedCommands:     norm.AllowedCommands,
		BlockedCommands:     norm.BlockedCommands,
		AllowedWorkDirs:     norm.AllowedWorkDirs,
		BlockCommandSubst:   norm.BlockCommandSubst,
		BlockPipe:           norm.BlockPipe,
		BlockRedirect:       norm.BlockRedirect,
		MaxScriptLength:     norm.MaxScriptLength,
	}
}

func updateReqToPolicy(req *types.UpdateShellPolicyRequest) shellpolicy.Policy {
	return shellpolicy.Policy{
		Enabled:             req.Enabled,
		AllowedInterpreters: append([]string{}, req.AllowedInterpreters...),
		AllowedCommands:     append([]string{}, req.AllowedCommands...),
		BlockedCommands:     append([]string{}, req.BlockedCommands...),
		AllowedWorkDirs:     append([]string{}, req.AllowedWorkDirs...),
		BlockCommandSubst:   req.BlockCommandSubst,
		BlockPipe:           req.BlockPipe,
		BlockRedirect:       req.BlockRedirect,
		MaxScriptLength:     req.MaxScriptLength,
	}
}

// GetPolicy 获取当前生效的 Shell 安全策略 DTO（带内存缓存，首次访问若表为空则自动初始化默认行）。
func (s *ShellPolicyService) GetPolicy() (*types.ShellSecurityPolicyDTO, error) {
	db := models.DB

	s.mu.RLock()
	if s.testOverride != nil {
		dto := policyToDTO(*s.testOverride)
		s.mu.RUnlock()
		return dto, nil
	}
	if db != nil && s.cached != nil && s.cachedDB == db {
		dto := clonePolicyDTO(s.cached)
		s.mu.RUnlock()
		return dto, nil
	}
	s.mu.RUnlock()

	// 单元测试等无 DB 场景：平滑回退至配置/默认策略，不触发空指针
	if db == nil {
		return policyToDTO(seedPolicyFromConfig()), nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.testOverride != nil {
		return policyToDTO(*s.testOverride), nil
	}
	if s.cached != nil && s.cachedDB == db {
		return clonePolicyDTO(s.cached), nil
	}

	var record models.ShellSecurityPolicy
	err := db.Order("id ASC").First(&record).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("查询 Shell 安全策略失败: %w", err)
		}
		seed := policyToModel(seedPolicyFromConfig(), 0, "system")
		if createErr := db.Create(&seed).Error; createErr != nil {
			// 并发初始化时尝试重新读取已写入记录
			if retryErr := db.Order("id ASC").First(&record).Error; retryErr != nil {
				return nil, fmt.Errorf("初始化 Shell 安全策略失败: %w", createErr)
			}
		} else {
			record = seed
		}
	}

	dto := modelToDTO(&record)
	s.cached = dto
	s.cachedDB = db
	return clonePolicyDTO(dto), nil
}

// GetActivePolicy 返回用于 AST 校验的 Policy 值对象。
func (s *ShellPolicyService) GetActivePolicy() (shellpolicy.Policy, error) {
	dto, err := s.GetPolicy()
	if err != nil {
		return shellpolicy.DefaultPolicy(), err
	}
	return dtoToPolicy(dto), nil
}

// IsShellEnabled 返回当前策略是否启用了 Shell 任务。
func (s *ShellPolicyService) IsShellEnabled() (bool, error) {
	p, err := s.GetActivePolicy()
	if err != nil {
		return false, err
	}
	return p.Enabled, nil
}

// UpdatePolicy 校验并持久化新的 Shell 安全策略，同时原子刷新内存缓存。
func (s *ShellPolicyService) UpdatePolicy(operatorID uint, operatorName string, req *types.UpdateShellPolicyRequest) (*types.ShellSecurityPolicyDTO, error) {
	if req == nil {
		return nil, errors.New("策略参数不能为空")
	}

	raw := updateReqToPolicy(req)
	if err := shellpolicy.ValidatePolicyConfig(raw); err != nil {
		return nil, err
	}
	norm := shellpolicy.NormalizePolicy(raw)
	if norm.Enabled && len(norm.AllowedInterpreters) == 0 {
		return nil, errors.New("启用 Shell 任务时至少需要选择一个允许的解释器")
	}

	db := models.DB
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	modelData := policyToModel(norm, operatorID, operatorName)
	var existing models.ShellSecurityPolicy
	err := db.Order("id ASC").First(&existing).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("查询现有 Shell 安全策略失败: %w", err)
		}
		if err := db.Create(&modelData).Error; err != nil {
			return nil, fmt.Errorf("创建 Shell 安全策略失败: %w", err)
		}
		existing = modelData
	} else {
		updates := map[string]any{
			"enabled":              modelData.Enabled,
			"allowed_interpreters": modelData.AllowedInterpreters,
			"allowed_commands":     modelData.AllowedCommands,
			"blocked_commands":     modelData.BlockedCommands,
			"allowed_work_dirs":    modelData.AllowedWorkDirs,
			"block_command_subst":  modelData.BlockCommandSubst,
			"block_pipe":           modelData.BlockPipe,
			"block_redirect":       modelData.BlockRedirect,
			"max_script_length":    modelData.MaxScriptLength,
			"updated_by":           operatorID,
			"updated_by_name":      operatorName,
		}
		if err := db.Model(&existing).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("更新 Shell 安全策略失败: %w", err)
		}
		if err := db.First(&existing, existing.ID).Error; err != nil {
			return nil, fmt.Errorf("读取更新后的 Shell 安全策略失败: %w", err)
		}
	}

	dto := modelToDTO(&existing)
	s.cached = dto
	s.cachedDB = db
	return clonePolicyDTO(dto), nil
}

// ValidateScript 对脚本执行 AST 策略校验；若传入 overridePolicy，则使用临时草稿策略做预检预览。
func (s *ShellPolicyService) ValidateScript(req *types.ValidateShellScriptRequest) (*types.ValidateShellScriptResponse, error) {
	if req == nil {
		return nil, errors.New("校验请求不能为空")
	}

	var policy shellpolicy.Policy
	if req.Policy != nil {
		raw := updateReqToPolicy(req.Policy)
		if err := shellpolicy.ValidatePolicyConfig(raw); err != nil {
			return nil, err
		}
		policy = shellpolicy.NormalizePolicy(raw)
	} else {
		var err error
		policy, err = s.GetActivePolicy()
		if err != nil {
			return nil, err
		}
	}

	res := shellpolicy.Validate(policy, req.Interpreter, req.Command, req.WorkDir)
	return &types.ValidateShellScriptResponse{
		Allowed:           res.Allowed,
		Reason:            res.Reason,
		ExtractedCommands: res.ExtractedCommands,
		Warnings:          res.Warnings,
	}, nil
}

// ShellPolicyError 表示由 Shell AST 安全策略拒绝触发的明确业务校验错误，
// 可安全直接展示给调用方。
type ShellPolicyError struct {
	Msg string
}

func (e *ShellPolicyError) Error() string {
	return e.Msg
}

// IsShellPolicyError 判断错误是否为 Shell AST 安全策略拒绝错误。
func IsShellPolicyError(err error) bool {
	var target *ShellPolicyError
	return errors.As(err, &target)
}

// ValidateShellJobParams 使用当前生效的 DB 策略校验 JobShellParams（供创建/更新/执行期调用）。
func (s *ShellPolicyService) ValidateShellJobParams(params *models.JobShellParams) error {
	if params == nil {
		return &ShellPolicyError{Msg: "shell参数不能为空"}
	}
	policy, err := s.GetActivePolicy()
	if err != nil {
		return err
	}
	if !policy.Enabled {
		return ErrShellJobDisabled
	}
	res := shellpolicy.Validate(policy, params.Interpreter, params.Command, params.WorkDir)
	if !res.Allowed {
		return &ShellPolicyError{Msg: res.Reason}
	}
	return nil
}
