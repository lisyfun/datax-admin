package services

import (
	"bufio"
	"context"
	"datax-admin/config"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestRedisDangerousCommandsBlocked(t *testing.T) {
	origAllow := config.GlobalConfig.Redis.AllowDangerousCommands
	defer func() {
		config.GlobalConfig.Redis.AllowDangerousCommands = origAllow
	}()

	config.GlobalConfig.Redis.AllowDangerousCommands = false

	blocked := []string{
		"SELECT", "select", "KEYS", "CLIENT",
		"EVAL_RO", "EVALSHA_RO", "FCALL", "FCALL_RO",
		"CONFIG", "FLUSHALL", "FLUSHDB", "EVAL", "SHUTDOWN",
	}
	for _, cmd := range blocked {
		if err := checkRedisCommand([]string{cmd, "arg1"}); err == nil {
			t.Fatalf("expected dangerous command %q to be blocked", cmd)
		}
	}

	allowed := []string{"GET", "SET", "HGETALL", "SCAN", "TTL", "PING"}
	for _, cmd := range allowed {
		if err := checkRedisCommand([]string{cmd, "k"}); err != nil {
			t.Fatalf("expected safe command %q to be allowed, got: %v", cmd, err)
		}
	}

	config.GlobalConfig.Redis.AllowDangerousCommands = true
	if err := checkRedisCommand([]string{"SELECT", "1"}); err != nil {
		t.Fatalf("expected dangerous command allowed when AllowDangerousCommands=true, got: %v", err)
	}
}

func TestValidateRedisDBBounds(t *testing.T) {
	for _, valid := range []int{0, 1, 15} {
		if err := validateRedisDB(valid); err != nil {
			t.Fatalf("db=%d should be valid: %v", valid, err)
		}
	}
	for _, invalid := range []int{-1, 16, 100} {
		if err := validateRedisDB(invalid); err == nil {
			t.Fatalf("db=%d should be rejected", invalid)
		}
	}
}

func TestValidateRedisTargetAllowlist(t *testing.T) {
	orig := config.GlobalConfig.Redis.AllowedHosts
	defer func() { config.GlobalConfig.Redis.AllowedHosts = orig }()

	config.GlobalConfig.Redis.AllowedHosts = []string{"127.0.0.1", "10.0.0.0/24", "redis.internal"}

	if err := validateRedisTarget("127.0.0.1"); err != nil {
		t.Fatalf("127.0.0.1 should be allowed: %v", err)
	}
	if err := validateRedisTarget("10.0.0.42"); err != nil {
		t.Fatalf("10.0.0.42 in CIDR should be allowed: %v", err)
	}
	if err := validateRedisTarget("redis.internal"); err != nil {
		t.Fatalf("exact host should be allowed: %v", err)
	}
	if err := validateRedisTarget("192.168.1.5"); err == nil {
		t.Fatalf("192.168.1.5 should be rejected")
	}
}

func TestParseRedisSetValueJSONCollections(t *testing.T) {
	// JSON decode produces []any for arrays
	var listAny any
	if err := json.Unmarshal([]byte(`["a", "b", 123, true]`), &listAny); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	ss, err := parseRedisStringSlice(listAny)
	if err != nil {
		t.Fatalf("parseRedisStringSlice failed: %v", err)
	}
	want := []string{"a", "b", "123", "true"}
	if len(ss) != len(want) {
		t.Fatalf("len mismatch: got %v, want %v", ss, want)
	}
	for i := range want {
		if ss[i] != want[i] {
			t.Fatalf("elem %d mismatch: got %q, want %q", i, ss[i], want[i])
		}
	}

	// JSON decode for zset produces []any of map[string]any
	var zsetAny any
	if err := json.Unmarshal([]byte(`[{"score":1.5,"member":"alice"},{"Score":"2.5","Member":"bob"}]`), &zsetAny); err != nil {
		t.Fatalf("unmarshal zset: %v", err)
	}
	zs, err := parseRedisZSetMembers(zsetAny)
	if err != nil {
		t.Fatalf("parseRedisZSetMembers failed: %v", err)
	}
	if len(zs) != 2 || zs[0].Score != 1.5 || zs[0].Member != "alice" || zs[1].Score != 2.5 || zs[1].Member != "bob" {
		t.Fatalf("unexpected zset members: %+v", zs)
	}

	// Invalid zset element missing score
	var badZSet any
	_ = json.Unmarshal([]byte(`[{"member":"only"}]`), &badZSet)
	if _, err := parseRedisZSetMembers(badZSet); err == nil {
		t.Fatalf("expected error for zset element missing score")
	}
}

func TestRedisInvalidateConnectionConcurrent(t *testing.T) {
	svc := &RedisService{}

	// Seed dummy clients (closed via InvalidateConnection without dialing)
	c1 := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	c2 := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	other := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	defer func() {
		_ = other.Close()
		redisClientsMu.Lock()
		delete(redisClients, clientKey(9901, 0))
		delete(redisClients, clientKey(9901, 1))
		delete(redisClients, clientKey(9902, 0))
		redisClientsMu.Unlock()
	}()

	redisClientsMu.Lock()
	redisClients[clientKey(9901, 0)] = c1
	redisClients[clientKey(9901, 1)] = c2
	redisClients[clientKey(9902, 0)] = other
	redisClientsMu.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.InvalidateConnection(9901)
		}()
	}
	wg.Wait()

	redisClientsMu.RLock()
	_, ok1 := redisClients[clientKey(9901, 0)]
	_, ok2 := redisClients[clientKey(9901, 1)]
	_, okOther := redisClients[clientKey(9902, 0)]
	redisClientsMu.RUnlock()

	if ok1 || ok2 {
		t.Fatalf("expected conn 9901 entries to be evicted")
	}
	if !okOther {
		t.Fatalf("expected unrelated conn 9902 to remain cached")
	}
}

func TestRedisExecuteBulkRejectsTooManyLines(t *testing.T) {
	svc := &RedisService{}
	lines := make([][]string, MaxRedisBulkLines+1)
	for i := range lines {
		lines[i] = []string{"PING"}
	}
	if _, err := svc.ExecuteBulk(context.Background(), 1, 0, lines); err == nil {
		t.Fatalf("expected error when exceeding MaxRedisBulkLines")
	}
}

// newInMemoryFakeRedisClient serves a tiny subset of RESP2 over net.Pipe() (zero sockets).
func newInMemoryFakeRedisClient(t *testing.T, onCmd func(args []string) string) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:             "inmemory:6379",
		Protocol:         2,
		DisableIdentity:  true,
		MaxRetries:       0,
		PoolSize:         1,
		Dialer: func(_ context.Context, _, _ string) (net.Conn, error) {
			cSide, sSide := net.Pipe()
			go func() {
				defer sSide.Close()
				r := bufio.NewReader(sSide)
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimRight(line, "\r\n")
					if !strings.HasPrefix(line, "*") {
						return
					}
					n, err := strconv.Atoi(line[1:])
					if err != nil {
						return
					}
					args := make([]string, 0, n)
					for i := 0; i < n; i++ {
						lenLine, err := r.ReadString('\n')
						if err != nil {
							return
						}
						lenLine = strings.TrimRight(lenLine, "\r\n")
						if !strings.HasPrefix(lenLine, "$") {
							return
						}
						blen, err := strconv.Atoi(lenLine[1:])
						if err != nil {
							return
						}
						buf := make([]byte, blen+2)
						if _, err := io.ReadFull(r, buf); err != nil {
							return
						}
						args = append(args, string(buf[:blen]))
					}
					resp := onCmd(args)
					if _, err := sSide.Write([]byte(resp)); err != nil {
						return
					}
				}
			}()
			return cSide, nil
		},
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestRedisSetValueJSONCollectionsAndFilterKeysByTypePipeline(t *testing.T) {
	var mu sync.Mutex
	var cmds [][]string
	keyTypes := map[string]string{
		"k:str":  "string",
		"k:list": "list",
		"k:set":  "set",
		"k:zset": "zset",
	}

	fakeClient := newInMemoryFakeRedisClient(t, func(args []string) string {
		mu.Lock()
		cmds = append(cmds, append([]string(nil), args...))
		mu.Unlock()
		if len(args) == 0 {
			return "-ERR empty\r\n"
		}
		switch strings.ToUpper(args[0]) {
		case "HELLO":
			return "-ERR unknown command 'HELLO'\r\n"
		case "DEL", "RPUSH", "SADD", "ZADD":
			return ":1\r\n"
		case "TYPE":
			if len(args) >= 2 {
				if typ, ok := keyTypes[args[1]]; ok {
					return "+" + typ + "\r\n"
				}
			}
			return "+none\r\n"
		default:
			return "+OK\r\n"
		}
	})

	const testConnID uint = 8801
	redisClientsMu.Lock()
	redisClients[clientKey(testConnID, 0)] = fakeClient
	redisClientsMu.Unlock()
	t.Cleanup(func() {
		redisClientsMu.Lock()
		delete(redisClients, clientKey(testConnID, 0))
		redisClientsMu.Unlock()
	})

	svc := &RedisService{}
	ctx := context.Background()

	// 1. SetValue for list/set/zset with JSON-decoded []any
	var listVal, setVal, zsetVal any
	_ = json.Unmarshal([]byte(`["one","two"]`), &listVal)
	_ = json.Unmarshal([]byte(`["m1","m2"]`), &setVal)
	_ = json.Unmarshal([]byte(`[{"score":10,"member":"a"},{"score":20,"member":"b"}]`), &zsetVal)

	if err := svc.SetValue(ctx, testConnID, 0, "k:list", "list", listVal, nil); err != nil {
		t.Fatalf("SetValue list failed: %v", err)
	}
	if err := svc.SetValue(ctx, testConnID, 0, "k:set", "set", setVal, nil); err != nil {
		t.Fatalf("SetValue set failed: %v", err)
	}
	if err := svc.SetValue(ctx, testConnID, 0, "k:zset", "zset", zsetVal, nil); err != nil {
		t.Fatalf("SetValue zset failed: %v", err)
	}

	// 2. FilterKeysByType uses pipeline
	filtered, err := svc.FilterKeysByType(ctx, testConnID, 0, []string{"k:str", "k:list", "k:set", "k:zset"}, "list")
	if err != nil {
		t.Fatalf("FilterKeysByType failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "k:list" {
		t.Fatalf("unexpected filtered keys: %v", filtered)
	}
}
