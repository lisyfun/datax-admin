package services

import (
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/types"
	"datax-admin/utils/logger"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// SecuritySettingsService 提供数据库持久化 + 内存缓存的 SSH/Kafka/Redis 安全策略读取与更新。
//
// 设计目标：这些安全开关原本只能通过 config.yaml 修改、改完必须重启；现在改为存数据库，
// 各连接点在每次建连/执行命令时读取内存快照，保存后立即生效。
//
// 兼容策略：首次启动时以配置文件中的值为初始种子（见 SeedFromConfig），
// 数据库不可用或无记录时回退到配置文件，保证老部署行为不变。
type SecuritySettingsService struct {
	mu       sync.RWMutex
	cached   *types.SecuritySettingsDTO
	cachedDB *gorm.DB
	cachedAt time.Time
}

// securitySettingsCacheTTL 内存缓存有效期。
// 本实例保存后会立即刷新缓存；设置一个较短 TTL 是为了让多实例部署时
// 其他实例也能在有限时间内看到另一实例的修改（无需重启或手工通知）。
const securitySettingsCacheTTL = 30 * time.Second

var (
	securitySettingsServiceOnce     sync.Once
	securitySettingsServiceInstance *SecuritySettingsService
)

// GetSecuritySettingsService 获取全局单例 SecuritySettingsService。
func GetSecuritySettingsService() *SecuritySettingsService {
	securitySettingsServiceOnce.Do(func() {
		securitySettingsServiceInstance = &SecuritySettingsService{}
	})
	return securitySettingsServiceInstance
}

// NewSecuritySettingsService 创建独立实例（便于单元测试隔离）。
func NewSecuritySettingsService() *SecuritySettingsService {
	return &SecuritySettingsService{}
}

// InvalidateCache 清空内存缓存，下次读取时重新从数据库加载。
func (s *SecuritySettingsService) InvalidateCache() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = nil
	s.cachedDB = nil
	s.cachedAt = time.Time{}
}

// Get 返回当前生效的安全策略快照。
// 数据库不可用（如单元测试）或读取失败时回退到配置文件，不阻断业务。
func (s *SecuritySettingsService) Get() *types.SecuritySettingsDTO {
	db := models.DB
	if db == nil {
		// 测试/未初始化场景：不缓存，始终以当前配置为准。
		return defaultSecuritySettings()
	}

	s.mu.RLock()
	if s.cacheFreshLocked(db) {
		dto := cloneSecuritySettings(s.cached)
		s.mu.RUnlock()
		return dto
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cacheFreshLocked(db) {
		return cloneSecuritySettings(s.cached)
	}

	dto := s.loadFromDB(db)
	s.cached = dto
	s.cachedDB = db
	s.cachedAt = time.Now()
	return cloneSecuritySettings(dto)
}

// cacheFreshLocked 判断缓存是否可用；调用方必须已持有 s.mu（读或写锁）。
func (s *SecuritySettingsService) cacheFreshLocked(db *gorm.DB) bool {
	return s.cached != nil && s.cachedDB == db && time.Since(s.cachedAt) < securitySettingsCacheTTL
}

// SeedFromConfig 在数据库为空时用配置文件中的值初始化安全策略。
// 已存在记录时不覆盖，避免重启后把管理后台的修改改回配置文件的值。
func (s *SecuritySettingsService) SeedFromConfig() error {
	db := models.DB
	if db == nil {
		return nil
	}

	var count int64
	if err := db.Model(&models.SecuritySetting{}).Count(&count).Error; err != nil {
		return fmt.Errorf("查询安全策略配置失败: %w", err)
	}
	if count > 0 {
		return nil
	}

	record := dtoToModel(defaultSecuritySettings(), 0, "system")
	record.ID = 1
	if err := db.Create(&record).Error; err != nil {
		// 并发启动时可能已被其他实例创建，重新读取即可。
		var exists int64
		if countErr := db.Model(&models.SecuritySetting{}).Count(&exists).Error; countErr == nil && exists > 0 {
			s.InvalidateCache()
			return nil
		}
		return fmt.Errorf("初始化安全策略配置失败: %w", err)
	}

	s.InvalidateCache()
	logger.Info("安全策略配置已从配置文件初始化到数据库，后续可在「系统管理 → 安全设置」中动态修改")
	return nil
}

// Update 校验并持久化安全策略，写库后立即刷新内存缓存。
func (s *SecuritySettingsService) Update(operatorID uint, operatorName string, req *types.UpdateSecuritySettingsRequest) (*types.SecuritySettingsDTO, error) {
	if req == nil {
		return nil, errors.New("安全策略参数不能为空")
	}

	allowedHosts, err := normalizeRedisAllowedHosts(req.RedisAllowedHosts)
	if err != nil {
		return nil, err
	}

	db := models.DB
	if db == nil {
		return nil, errors.New("数据库未初始化")
	}

	dto := &types.SecuritySettingsDTO{
		SSHInsecureIgnoreHostKey:    req.SSHInsecureIgnoreHostKey,
		SSHStrictHostKeyChecking:    req.SSHStrictHostKeyChecking,
		SSHTrustOnFirstUse:          req.SSHTrustOnFirstUse,
		KafkaInsecureSkipVerify:     req.KafkaInsecureSkipVerify,
		RedisInsecureSkipVerify:     req.RedisInsecureSkipVerify,
		RedisAllowedHosts:           allowedHosts,
		RedisAllowDangerousCommands: req.RedisAllowDangerousCommands,
	}
	record := dtoToModel(dto, operatorID, operatorName)

	var existing models.SecuritySetting
	loadErr := db.First(&existing, 1).Error
	switch {
	case loadErr == nil:
		record.ID = existing.ID
		record.CreatedAt = existing.CreatedAt
		if err := db.Save(&record).Error; err != nil {
			return nil, fmt.Errorf("保存安全策略失败: %w", err)
		}
	case errors.Is(loadErr, gorm.ErrRecordNotFound):
		record.ID = 1
		if err := db.Create(&record).Error; err != nil {
			return nil, fmt.Errorf("保存安全策略失败: %w", err)
		}
	default:
		return nil, fmt.Errorf("查询安全策略失败: %w", loadErr)
	}

	s.InvalidateCache()
	logger.Info("安全策略配置已更新: operator=%s", operatorName)
	return s.Get(), nil
}

// loadFromDB 从数据库加载配置；无记录或出错时回退到配置文件。
func (s *SecuritySettingsService) loadFromDB(db *gorm.DB) *types.SecuritySettingsDTO {
	var record models.SecuritySetting
	if err := db.First(&record, 1).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Error("读取安全策略配置失败，回退到配置文件: %v", err)
		}
		return defaultSecuritySettings()
	}
	return modelToSecuritySettingsDTO(&record)
}

// defaultSecuritySettings 以配置文件（含环境变量覆盖）作为默认值。
func defaultSecuritySettings() *types.SecuritySettingsDTO {
	cfg := config.GlobalConfig
	hosts := make([]string, len(cfg.Redis.AllowedHosts))
	copy(hosts, cfg.Redis.AllowedHosts)
	return &types.SecuritySettingsDTO{
		SSHInsecureIgnoreHostKey:    cfg.SSH.InsecureIgnoreHostKey,
		SSHStrictHostKeyChecking:    cfg.SSH.IsStrictHostKeyChecking(),
		SSHTrustOnFirstUse:          cfg.SSH.TrustOnFirstUse,
		KafkaInsecureSkipVerify:     cfg.Kafka.InsecureSkipVerify,
		RedisInsecureSkipVerify:     cfg.Redis.InsecureSkipVerify,
		RedisAllowedHosts:           hosts,
		RedisAllowDangerousCommands: cfg.Redis.AllowDangerousCommands,
	}
}

func modelToSecuritySettingsDTO(m *models.SecuritySetting) *types.SecuritySettingsDTO {
	dto := &types.SecuritySettingsDTO{
		SSHInsecureIgnoreHostKey:    m.SSHInsecureIgnoreHostKey,
		SSHStrictHostKeyChecking:    m.SSHStrictHostKeyChecking,
		SSHTrustOnFirstUse:          m.SSHTrustOnFirstUse,
		KafkaInsecureSkipVerify:     m.KafkaInsecureSkipVerify,
		RedisInsecureSkipVerify:     m.RedisInsecureSkipVerify,
		RedisAllowedHosts:           unmarshalHostList(m.RedisAllowedHosts),
		RedisAllowDangerousCommands: m.RedisAllowDangerousCommands,
		UpdatedByName:               m.UpdatedByName,
	}
	if !m.UpdatedAt.IsZero() {
		updatedAt := m.UpdatedAt
		dto.UpdatedAt = &updatedAt
	}
	return dto
}

func dtoToModel(dto *types.SecuritySettingsDTO, operatorID uint, operatorName string) models.SecuritySetting {
	return models.SecuritySetting{
		SSHInsecureIgnoreHostKey:    dto.SSHInsecureIgnoreHostKey,
		SSHStrictHostKeyChecking:    dto.SSHStrictHostKeyChecking,
		SSHTrustOnFirstUse:          dto.SSHTrustOnFirstUse,
		KafkaInsecureSkipVerify:     dto.KafkaInsecureSkipVerify,
		RedisInsecureSkipVerify:     dto.RedisInsecureSkipVerify,
		RedisAllowedHosts:           marshalHostList(dto.RedisAllowedHosts),
		RedisAllowDangerousCommands: dto.RedisAllowDangerousCommands,
		UpdatedBy:                   operatorID,
		UpdatedByName:               operatorName,
		UpdatedAt:                   time.Now(),
	}
}

func cloneSecuritySettings(src *types.SecuritySettingsDTO) *types.SecuritySettingsDTO {
	if src == nil {
		return defaultSecuritySettings()
	}
	dst := *src
	dst.RedisAllowedHosts = append([]string{}, src.RedisAllowedHosts...)
	return &dst
}

func marshalHostList(list []string) string {
	if list == nil {
		list = []string{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func unmarshalHostList(raw string) []string {
	if raw == "" {
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
		return []string{}
	}
	return list
}

// allowedHostnamePattern 允许的主机名：字母数字开头结尾，中间可含点、下划线、连字符。
var allowedHostnamePattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9._-]{0,251}[A-Za-z0-9])?$`)

// normalizeRedisAllowedHosts 清洗并校验 Redis 主机白名单。
// 支持精确主机名、IP 与 CIDR；空列表表示不限制（保持向后兼容）。
func normalizeRedisAllowedHosts(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, entry := range raw {
		host := strings.TrimSpace(entry)
		if host == "" {
			continue
		}
		if strings.ContainsAny(host, " \t\r\n") {
			return nil, fmt.Errorf("Redis 主机白名单条目不能包含空白字符: %s", host)
		}
		if strings.Contains(host, "/") {
			if _, _, err := net.ParseCIDR(host); err != nil {
				return nil, fmt.Errorf("Redis 主机白名单 CIDR 格式无效: %s", host)
			}
		} else if net.ParseIP(host) == nil && !allowedHostnamePattern.MatchString(host) {
			return nil, fmt.Errorf("Redis 主机白名单条目格式无效: %s", host)
		}

		key := strings.ToLower(host)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, host)
	}
	return out, nil
}
