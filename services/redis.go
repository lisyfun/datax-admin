package services

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/logger"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	redisMinDB              = 0
	redisMaxDB              = 15
	maxRedisListCount       = 1000
	maxRedisExportCount     = 1000
	maxRedisCountBatch      = 1000
	maxRedisCountIterations = 200
	maxRedisCollectionItems = 1000
	// MaxRedisBulkLines 批量 CLI 单次允许的最大命令条数
	MaxRedisBulkLines  = 100
	redisLookupTimeout = 5 * time.Second
)

var (
	redisCAsOnce sync.Once
	redisCAs     *x509.CertPool
)

// newRedisTLSConfig 构建 Redis 客户端 TLS 配置。
// 默认校验证书与主机名；仅当安全设置中开启「跳过 TLS 证书校验」时跳过，
// 也可通过配置文件 redis.ca_file 指定自签 CA。
func newRedisTLSConfig(host string) *tls.Config {
	security := GetSecuritySettingsService().Get()
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         host,
		InsecureSkipVerify: security.RedisInsecureSkipVerify, // #nosec G402 -- 配置项控制，默认安全
	}
	if pool := redisRootCAs(); pool != nil {
		cfg.RootCAs = pool
	}
	return cfg
}

// redisRootCAs 懒加载并缓存 redis.ca_file 指定的 CA 证书。
func redisRootCAs() *x509.CertPool {
	redisCAsOnce.Do(func() {
		path := config.GlobalConfig.Redis.CAFile
		if path == "" {
			return
		}
		// #nosec G304 -- 路径来自运维配置项 redis.ca_file，不接受外部请求输入
		pem, err := os.ReadFile(path)
		if err != nil {
			logger.Error("读取 Redis CA 证书失败: %v", err)
			return
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			logger.Error("解析 Redis CA 证书失败: %s", path)
			return
		}
		redisCAs = pool
	})
	return redisCAs
}

// validateRedisDB 校验 Redis DB 索引范围（默认 0..15），防止恶意构造任意 DB 导致客户端池无限增长。
func validateRedisDB(db int) error {
	if db < redisMinDB || db > redisMaxDB {
		return fmt.Errorf("无效的 Redis DB 索引: %d (允许范围 %d-%d)", db, redisMinDB, redisMaxDB)
	}
	return nil
}

func redisAllowlistMatchIP(ip net.IP, allowed []string) bool {
	for _, raw := range allowed {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if parsed := net.ParseIP(entry); parsed != nil && parsed.Equal(ip) {
			return true
		}
		if _, cidr, err := net.ParseCIDR(entry); err == nil && cidr.Contains(ip) {
			return true
		}
	}
	return false
}

func redisAllowlistMatchHost(host string, allowed []string) bool {
	for _, raw := range allowed {
		if strings.EqualFold(strings.TrimSpace(raw), host) {
			return true
		}
	}
	return false
}

// validateRedisTarget 按 redis.allowed_hosts 限制连接目标。
// 白名单为空时保持向后兼容（不限制）；配置后支持精确主机名、IP 与 CIDR。
func validateRedisTarget(host string) error {
	return validateRedisTargetWithContext(context.Background(), host)
}

func validateRedisTargetWithContext(ctx context.Context, host string) error {
	allowed := GetSecuritySettingsService().Get().RedisAllowedHosts
	if len(allowed) == 0 {
		return nil
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return fmt.Errorf("Redis 主机为空")
	}

	if ip := net.ParseIP(host); ip != nil {
		if redisAllowlistMatchIP(ip, allowed) {
			return nil
		}
		return fmt.Errorf("Redis 主机 %s 不在允许的白名单中", host)
	}

	if redisAllowlistMatchHost(host, allowed) {
		return nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, redisLookupTimeout)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(lookupCtx, "ip", host)
	if err != nil {
		return fmt.Errorf("解析 Redis 主机失败: %v", err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("解析 Redis 主机失败: 无可用地址")
	}
	// 所有解析出的 IP 都必须在白名单内，防止多 A 记录或 DNS 重绑定绕过
	for _, ip := range ips {
		if !redisAllowlistMatchIP(ip, allowed) {
			return fmt.Errorf("Redis 主机 %s 解析地址 %s 不在允许的白名单中", host, ip.String())
		}
	}
	return nil
}

// newRedisSafeDialer 返回在拨号阶段校验白名单的自定义 Dialer，消除 DNS 重绑定窗口。
func newRedisSafeDialer() func(ctx context.Context, network, addr string) (net.Conn, error) {
	baseDialer := &net.Dialer{
		Timeout:   redisLookupTimeout,
		KeepAlive: 30 * time.Second,
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		allowed := GetSecuritySettingsService().Get().RedisAllowedHosts
		if len(allowed) == 0 {
			return baseDialer.DialContext(ctx, network, addr)
		}

		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("无效的 Redis 地址: %v", err)
		}
		host = strings.ToLower(strings.TrimSpace(host))

		if ip := net.ParseIP(host); ip != nil {
			if !redisAllowlistMatchIP(ip, allowed) {
				return nil, fmt.Errorf("Redis 主机 %s 不在允许的白名单中", host)
			}
			return baseDialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		}

		if redisAllowlistMatchHost(host, allowed) {
			return baseDialer.DialContext(ctx, network, addr)
		}

		lookupCtx, cancel := context.WithTimeout(ctx, redisLookupTimeout)
		defer cancel()
		ips, err := net.DefaultResolver.LookupIP(lookupCtx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("解析 Redis 主机失败: %v", err)
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("解析 Redis 主机失败: 无可用地址")
		}
		for _, ip := range ips {
			if !redisAllowlistMatchIP(ip, allowed) {
				return nil, fmt.Errorf("Redis 主机 %s 解析地址 %s 不在允许的白名单中", host, ip.String())
			}
		}

		// 直接拨号已校验的 IP，避免二次 DNS 查询引发重绑定
		var lastErr error
		for _, ip := range ips {
			conn, dialErr := baseDialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		return nil, lastErr
	}
}

// 危险命令黑名单：防止通过命令控制台修改实例配置、主从关系、加载模块、污染连接池 DB 或阻塞实例。
var redisDangerousCommands = map[string]bool{
	"CONFIG":       true,
	"SLAVEOF":      true,
	"REPLICAOF":    true,
	"MODULE":       true,
	"DEBUG":        true,
	"SHUTDOWN":     true,
	"FLUSHALL":     true,
	"FLUSHDB":      true,
	"SCRIPT":       true,
	"EVAL":         true,
	"EVALSHA":      true,
	"EVAL_RO":      true,
	"EVALSHA_RO":   true,
	"FCALL":        true,
	"FCALL_RO":     true,
	"FUNCTION":     true,
	"ACL":          true,
	"MIGRATE":      true,
	"RESTORE":      true,
	"MONITOR":      true,
	"SYNC":         true,
	"PSYNC":        true,
	"SAVE":         true,
	"BGSAVE":       true,
	"BGREWRITEAOF": true,
	"CLUSTER":      true,
	"FAILOVER":     true,
	"SWAPDB":       true,
	"SELECT":       true,
	"KEYS":         true,
	"CLIENT":       true,
}

// checkRedisCommand 拦截危险命令；安全设置中开启 allow_dangerous_commands 时放行。
func checkRedisCommand(argv []string) error {
	if GetSecuritySettingsService().Get().RedisAllowDangerousCommands || len(argv) == 0 {
		return nil
	}
	cmd := strings.ToUpper(strings.TrimSpace(argv[0]))
	if redisDangerousCommands[cmd] {
		return fmt.Errorf("命令 %s 已被禁用（如需执行请在「系统管理 → 安全设置」中开启危险命令）", cmd)
	}
	return nil
}

// RedisService 封装 Redis 连接与基础操作
type RedisService struct{}

var (
	redisClientsMu sync.RWMutex
	redisClients   = make(map[string]*redis.Client)
)

func clientKey(connID uint, db int) string { return fmt.Sprintf("%d:%d", connID, db) }

// InvalidateConnection 关闭并移除指定连接 ID 缓存的全部 Redis 客户端（所有 DB）。
// 在连接更新或删除时调用，避免继续复用旧配置/已删连接。
func (s *RedisService) InvalidateConnection(connID uint) {
	prefix := fmt.Sprintf("%d:", connID)
	var toClose []*redis.Client

	redisClientsMu.Lock()
	for k, c := range redisClients {
		if strings.HasPrefix(k, prefix) {
			delete(redisClients, k)
			if c != nil {
				toClose = append(toClose, c)
			}
		}
	}
	redisClientsMu.Unlock()

	for _, c := range toClose {
		_ = c.Close()
	}
}

// getClientByConnectionIDAndDB 根据连接ID与DB获取/创建 Redis 客户端
func (s *RedisService) getClientByConnectionIDAndDB(ctx context.Context, connID uint, db int) (*redis.Client, error) {
	if err := validateRedisDB(db); err != nil {
		return nil, err
	}

	key := clientKey(connID, db)
	redisClientsMu.RLock()
	if c, ok := redisClients[key]; ok {
		redisClientsMu.RUnlock()
		return c, nil
	}
	redisClientsMu.RUnlock()

	// 加载连接配置
	var conn models.RedisConnection
	if err := models.DB.WithContext(ctx).First(&conn, connID).Error; err != nil {
		return nil, err
	}

	// 限制连接目标（redis.allowed_hosts）
	if err := validateRedisTargetWithContext(ctx, conn.Host); err != nil {
		return nil, err
	}

	// 构建 options
	addr := net.JoinHostPort(conn.Host, strconv.Itoa(conn.Port))
	opts := &redis.Options{
		Addr:         addr,
		Username:     conn.Username,
		Password:     conn.Password,
		DB:           db,
		Dialer:       newRedisSafeDialer(),
		DialTimeout:  redisLookupTimeout,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// UseTLS 开启时启用 TLS，默认校验证书与主机名
	if conn.UseTLS {
		opts.TLSConfig = newRedisTLSConfig(conn.Host)
	}

	client := redis.NewClient(opts)
	// 连接测试；失败时必须立即关闭客户端避免泄漏连接池与 goroutine
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	// 写锁下二次检查，避免并发创建时覆盖泄漏旧客户端
	redisClientsMu.Lock()
	if existing, ok := redisClients[key]; ok {
		redisClientsMu.Unlock()
		_ = client.Close()
		return existing, nil
	}
	redisClients[key] = client
	redisClientsMu.Unlock()

	return client, nil
}

// Ping 测试指定连接的连通性
func (s *RedisService) Ping(ctx context.Context, connID uint, db int) error {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return err
	}
	return client.Ping(ctx).Err()
}

// fingerprint 生成简单指纹（用于日志或调试，不含敏感信息）
func fingerprint(host string, port int, db int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d/%d", host, port, db)))
	return hex.EncodeToString(h[:8])
}

// ListKeys 使用 SCAN 游标分页
func (s *RedisService) ListKeys(ctx context.Context, connID uint, db int, pattern string, cursor uint64, count int64) (nextCursor uint64, keys []string, err error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return 0, nil, err
	}
	if count <= 0 {
		count = 100
	} else if count > maxRedisListCount {
		count = maxRedisListCount
	}
	iter := client.Scan(ctx, cursor, pattern, count)
	keys, nextCursor, err = iter.Result()
	return
}

// FilterKeysByType 使用 Pipeline 批量查询键类型并按指定类型过滤，避免 N+1 往返。
func (s *RedisService) FilterKeysByType(ctx context.Context, connID uint, db int, keys []string, targetType string) ([]string, error) {
	if targetType == "" || len(keys) == 0 {
		return keys, nil
	}
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return nil, err
	}
	pipe := client.Pipeline()
	cmds := make([]*redis.StatusCmd, len(keys))
	for i, k := range keys {
		cmds[i] = pipe.Type(ctx, k)
	}
	if _, execErr := pipe.Exec(ctx); execErr != nil && execErr != redis.Nil {
		// 单个 key 失败时继续检查成功的命令结果，全部失败才返回错误
		allFailed := true
		for _, cmd := range cmds {
			if cmd.Err() == nil {
				allFailed = false
				break
			}
		}
		if allFailed {
			return nil, execErr
		}
	}
	filtered := make([]string, 0, len(keys))
	for i, cmd := range cmds {
		if cmd.Err() != nil {
			continue
		}
		if cmd.Val() == targetType {
			filtered = append(filtered, keys[i])
		}
	}
	return filtered, nil
}

// KeyType 获取 key 类型
func (s *RedisService) KeyType(ctx context.Context, connID uint, db int, key string) (string, error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return "", err
	}
	return client.Type(ctx, key).Result()
}

// GetValue 根据类型读取值（对集合类型做上限保护，防止超大 key 触发 OOM）
func (s *RedisService) GetValue(ctx context.Context, connID uint, db int, key string) (typ string, value any, err error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return "", nil, err
	}
	typ, err = client.Type(ctx, key).Result()
	if err != nil {
		return "", nil, err
	}
	switch typ {
	case "string":
		val, e := client.Get(ctx, key).Result()
		return typ, val, e
	case "hash":
		m := make(map[string]string)
		var cursor uint64
		for {
			if err := ctx.Err(); err != nil {
				return typ, nil, err
			}
			kvs, next, e := client.HScan(ctx, key, cursor, "", 200).Result()
			if e != nil {
				return typ, nil, e
			}
			for i := 0; i+1 < len(kvs); i += 2 {
				m[kvs[i]] = kvs[i+1]
				if len(m) >= maxRedisCollectionItems {
					return typ, m, nil
				}
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		return typ, m, nil
	case "list":
		arr, e := client.LRange(ctx, key, 0, maxRedisCollectionItems-1).Result()
		return typ, arr, e
	case "set":
		arr := make([]string, 0)
		var cursor uint64
		for {
			if err := ctx.Err(); err != nil {
				return typ, nil, err
			}
			members, next, e := client.SScan(ctx, key, cursor, "", 200).Result()
			if e != nil {
				return typ, nil, e
			}
			for _, member := range members {
				arr = append(arr, member)
				if len(arr) >= maxRedisCollectionItems {
					return typ, arr, nil
				}
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		return typ, arr, nil
	case "zset":
		zs, e := client.ZRangeWithScores(ctx, key, 0, maxRedisCollectionItems-1).Result()
		return typ, zs, e
	default:
		return typ, nil, nil
	}
}

// parseRedisStringSlice 将 []string 或 JSON 解码后的 []any 转换为 []string。
func parseRedisStringSlice(value any) ([]string, error) {
	switch v := value.(type) {
	case []string:
		return v, nil
	case []any:
		res := make([]string, 0, len(v))
		for _, item := range v {
			if item == nil {
				return nil, fmt.Errorf("collection element cannot be nil")
			}
			switch elem := item.(type) {
			case string:
				res = append(res, elem)
			case float64, int, int64, uint64, bool, json.Number:
				res = append(res, fmt.Sprint(elem))
			default:
				b, err := json.Marshal(elem)
				if err != nil {
					return nil, fmt.Errorf("unsupported element type: %T", item)
				}
				res = append(res, string(b))
			}
		}
		return res, nil
	default:
		return nil, fmt.Errorf("unsupported slice value type: %T", value)
	}
}

// parseRedisFloat 将 JSON/Go 数值转换为 float64（用于 ZSet score）。
func parseRedisFloat(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case json.Number:
		return n.Float64()
	case string:
		return strconv.ParseFloat(strings.TrimSpace(n), 64)
	default:
		return 0, fmt.Errorf("invalid zset score type: %T", v)
	}
}

// parseRedisZSetMembers 将 []redis.Z 或 JSON 解码后的 []any 转换为 []redis.Z。
func parseRedisZSetMembers(value any) ([]redis.Z, error) {
	switch v := value.(type) {
	case []redis.Z:
		return v, nil
	case []any:
		res := make([]redis.Z, 0, len(v))
		for _, item := range v {
			switch elem := item.(type) {
			case redis.Z:
				res = append(res, elem)
			case map[string]any:
				var rawScore, rawMember any
				var hasScore, hasMember bool
				for k, val := range elem {
					switch strings.ToLower(k) {
					case "score":
						rawScore = val
						hasScore = true
					case "member":
						rawMember = val
						hasMember = true
					}
				}
				if !hasScore || !hasMember || rawMember == nil {
					return nil, fmt.Errorf("zset element requires score and member")
				}
				score, err := parseRedisFloat(rawScore)
				if err != nil {
					return nil, err
				}
				var member any
				switch m := rawMember.(type) {
				case string:
					member = m
				case float64, int, int64, uint64, bool, json.Number:
					member = fmt.Sprint(m)
				default:
					b, err := json.Marshal(m)
					if err != nil {
						return nil, fmt.Errorf("unsupported zset member type: %T", rawMember)
					}
					member = string(b)
				}
				res = append(res, redis.Z{Score: score, Member: member})
			default:
				return nil, fmt.Errorf("unsupported zset element type: %T", item)
			}
		}
		return res, nil
	default:
		return nil, fmt.Errorf("unsupported zset value type: %T", value)
	}
}

// SetValue 根据类型写入值（string/hash/list/set/zset），可选 ttl 秒
func (s *RedisService) SetValue(ctx context.Context, connID uint, db int, key string, typ string, value any, ttlSeconds *int64) error {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return err
	}
	switch typ {
	case "string":
		if err := client.Set(ctx, key, value, 0).Err(); err != nil {
			return err
		}
	case "hash":
		switch v := value.(type) {
		case map[string]string:
			if err := client.HSet(ctx, key, v).Err(); err != nil {
				return err
			}
		case map[string]any:
			if err := client.HSet(ctx, key, v).Err(); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported hash value type")
		}
	case "list":
		items, err := parseRedisStringSlice(value)
		if err != nil {
			return fmt.Errorf("unsupported list value type: %w", err)
		}
		if err := client.Del(ctx, key).Err(); err != nil {
			return err
		}
		if len(items) > 0 {
			if err := client.RPush(ctx, key, toAnySlice(items)...).Err(); err != nil {
				return err
			}
		}
	case "set":
		members, err := parseRedisStringSlice(value)
		if err != nil {
			return fmt.Errorf("unsupported set value type: %w", err)
		}
		if err := client.Del(ctx, key).Err(); err != nil {
			return err
		}
		if len(members) > 0 {
			if err := client.SAdd(ctx, key, toAnySlice(members)...).Err(); err != nil {
				return err
			}
		}
	case "zset":
		members, err := parseRedisZSetMembers(value)
		if err != nil {
			return fmt.Errorf("unsupported zset value type: %w", err)
		}
		if err := client.Del(ctx, key).Err(); err != nil {
			return err
		}
		if len(members) > 0 {
			if err := client.ZAdd(ctx, key, members...).Err(); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported type: %s", typ)
	}

	if ttlSeconds != nil {
		if *ttlSeconds <= 0 {
			// persist
			if err := client.Persist(ctx, key).Err(); err != nil {
				return err
			}
		} else {
			if err := client.Expire(ctx, key, toDurationSeconds(*ttlSeconds)).Err(); err != nil {
				return err
			}
		}
	}
	return nil
}

// DeleteKey 删除键
func (s *RedisService) DeleteKey(ctx context.Context, connID uint, db int, key string) error {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return err
	}
	return client.Del(ctx, key).Err()
}

// GetTTL 获取 TTL（秒），-1 表示无过期，-2 表示不存在
func (s *RedisService) GetTTL(ctx context.Context, connID uint, db int, key string) (int64, error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return 0, err
	}
	d, err := client.TTL(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if d == -2*time.Second {
		return -2, nil
	}
	if d == -1*time.Second {
		return -1, nil
	}
	return int64(d.Seconds()), nil
}

// Expire 设置过期（秒），<=0 视为持久化
func (s *RedisService) Expire(ctx context.Context, connID uint, db int, key string, seconds int64) (bool, error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return false, err
	}
	if seconds <= 0 {
		if err := client.Persist(ctx, key).Err(); err != nil {
			return false, err
		}
		return true, nil
	}
	return client.Expire(ctx, key, toDurationSeconds(seconds)).Result()
}

// RenameKey 重命名键
func (s *RedisService) RenameKey(ctx context.Context, connID uint, db int, key string, newKey string) error {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return err
	}
	return client.Rename(ctx, key, newKey).Err()
}

// CopyKey 使用 Redis COPY 命令
func (s *RedisService) CopyKey(ctx context.Context, connID uint, db int, key string, destKey string, replace bool, destDB *int) (bool, error) {
	if destDB != nil {
		if err := validateRedisDB(*destDB); err != nil {
			return false, err
		}
	}
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return false, err
	}
	args := []any{"COPY", key, destKey}
	if destDB != nil {
		args = append(args, "DB", *destDB)
	}
	if replace {
		args = append(args, "REPLACE")
	}
	res, err := client.Do(ctx, args...).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// MoveKey 移动到目标DB
func (s *RedisService) MoveKey(ctx context.Context, connID uint, db int, key string, destDB int) (bool, error) {
	if err := validateRedisDB(destDB); err != nil {
		return false, err
	}
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return false, err
	}
	res, err := client.Do(ctx, "MOVE", key, destDB).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

func (s *RedisService) SelectDB(ctx context.Context, connID uint, db int) error {
	_, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	return err
}

// ExportKeys 依据 pattern 导出有限数量键及值
type ExportItem struct {
	Key   string      `json:"key"`
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
	TTL   int64       `json:"ttl"`
}

func (s *RedisService) ExportKeys(ctx context.Context, connID uint, db int, pattern string, count int64) ([]ExportItem, error) {
	if count <= 0 {
		count = 100
	} else if count > maxRedisExportCount {
		count = maxRedisExportCount
	}
	next, keys, err := s.ListKeys(ctx, connID, db, pattern, 0, count)
	_ = next
	if err != nil {
		return nil, err
	}
	if int64(len(keys)) > count {
		keys = keys[:count]
	}
	items := make([]ExportItem, 0, len(keys))
	for _, k := range keys {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		typ, val, err := s.GetValue(ctx, connID, db, k)
		if err != nil {
			continue
		}
		ttl, _ := s.GetTTL(ctx, connID, db, k)
		items = append(items, ExportItem{Key: k, Type: typ, Value: val, TTL: ttl})
	}
	return items, nil
}

func (s *RedisService) CountKeys(ctx context.Context, connID uint, db int, pattern string, batch int64) (int64, error) {
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return 0, err
	}
	if batch <= 0 {
		batch = 100
	} else if batch > maxRedisCountBatch {
		batch = maxRedisCountBatch
	}
	var cursor uint64 = 0
	var total int64 = 0
	for iter := 0; iter < maxRedisCountIterations; iter++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		keys, next, e := client.Scan(ctx, cursor, pattern, batch).Result()
		if e != nil {
			return 0, e
		}
		total += int64(len(keys))
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return total, nil
}

// 辅助：[]string -> []any
func toAnySlice(ss []string) []any {
	res := make([]any, len(ss))
	for i, s := range ss {
		res[i] = s
	}
	return res
}

// 秒转为 Duration
func toDurationSeconds(sec int64) time.Duration {
	return time.Second * time.Duration(sec)
}

// 结构化便捷方法
func (s *RedisService) HashSet(ctx context.Context, connID uint, db int, key string, fields map[string]string, ttlSeconds *int64) error {
	return s.SetValue(ctx, connID, db, key, "hash", fields, ttlSeconds)
}

func (s *RedisService) ListSet(ctx context.Context, connID uint, db int, key string, items []string, ttlSeconds *int64) error {
	return s.SetValue(ctx, connID, db, key, "list", items, ttlSeconds)
}

func (s *RedisService) SetSet(ctx context.Context, connID uint, db int, key string, members []string, ttlSeconds *int64) error {
	return s.SetValue(ctx, connID, db, key, "set", members, ttlSeconds)
}

func (s *RedisService) ZSetSet(ctx context.Context, connID uint, db int, key string, members []redis.Z, ttlSeconds *int64) error {
	var mv []redis.Z = members
	return s.SetValue(ctx, connID, db, key, "zset", mv, ttlSeconds)
}

func (s *RedisService) Execute(ctx context.Context, connID uint, db int, argv []string) (any, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("empty command")
	}
	if err := checkRedisCommand(argv); err != nil {
		return nil, err
	}
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return nil, err
	}
	args := make([]any, 0, len(argv))
	for _, a := range argv {
		args = append(args, a)
	}
	res, err := client.Do(ctx, args...).Result()
	if err != nil {
		return nil, err
	}
	return normalizeResult(res), nil
}

func normalizeResult(v any) any {
	switch t := v.(type) {
	case []byte:
		return string(t)
	case []interface{}:
		for i := range t {
			t[i] = normalizeResult(t[i])
		}
		return t
	case map[string]interface{}:
		for k := range t {
			t[k] = normalizeResult(t[k])
		}
		return t
	default:
		return v
	}
}

func (s *RedisService) ExecuteBulk(ctx context.Context, connID uint, db int, lines [][]string) ([]any, error) {
	if len(lines) > MaxRedisBulkLines {
		return nil, fmt.Errorf("单次批量执行命令条数不能超过 %d", MaxRedisBulkLines)
	}
	client, err := s.getClientByConnectionIDAndDB(ctx, connID, db)
	if err != nil {
		return nil, err
	}
	results := make([]any, len(lines))
	for i, argv := range lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(argv) == 0 {
			results[i] = nil
			continue
		}
		if err := checkRedisCommand(argv); err != nil {
			results[i] = map[string]any{"error": err.Error()}
			continue
		}
		args := make([]any, 0, len(argv))
		for _, a := range argv {
			args = append(args, a)
		}
		v, e := client.Do(ctx, args...).Result()
		if e != nil {
			results[i] = map[string]any{"error": e.Error()}
		} else {
			results[i] = normalizeResult(v)
		}
	}
	return results, nil
}
