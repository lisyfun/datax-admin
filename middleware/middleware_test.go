package middleware

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"datax-admin/config"
	"datax-admin/models"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestCryptoMiddlewareFlushesStatusOnEmptyResponses(t *testing.T) {
	origKey := config.GlobalConfig.Security.EncryptionKey
	origManager := cryptoManager
	defer func() {
		config.GlobalConfig.Security.EncryptionKey = origKey
		cryptoManager = origManager
	}()

	config.GlobalConfig.Security.EncryptionKey = "0123456789abcdef0123456789abcdef"
	if err := InitCrypto(); err != nil {
		t.Fatalf("InitCrypto failed: %v", err)
	}

	codes := []int{http.StatusNoContent, http.StatusBadRequest, http.StatusForbidden, http.StatusInternalServerError}
	for _, want := range codes {
		r := gin.New()
		r.Use(CryptoMiddleware())
		r.GET("/empty", func(c *gin.Context) {
			c.Status(want)
		})

		req := httptest.NewRequest(http.MethodGet, "/empty", nil)
		req.Header.Set("Accept-Encryption", "true")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != want {
			t.Fatalf("empty response status mismatch: got %d, want %d", w.Code, want)
		}
		if w.Body.Len() != 0 {
			t.Fatalf("expected empty body for status %d, got %q", want, w.Body.String())
		}
	}
}

func TestLimitRequestBodyEnforcesDefaultCapAndSkipsWebSocket(t *testing.T) {
	origJSON := config.GlobalConfig.Server.MaxJSONBodyMB
	origFile := config.GlobalConfig.Server.MaxFileSize
	defer func() {
		config.GlobalConfig.Server.MaxJSONBodyMB = origJSON
		config.GlobalConfig.Server.MaxFileSize = origFile
	}()

	config.GlobalConfig.Server.MaxJSONBodyMB = 1 // 1MB
	config.GlobalConfig.Server.MaxFileSize = 2   // 2MB

	r := gin.New()
	r.Use(LimitRequestBody())
	r.POST("/test", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	})

	oversized := bytes.Repeat([]byte("a"), (1<<20)+1024)

	// 1. Missing Content-Type must still be capped by jsonLimit
	reqNoCT := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(oversized))
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, reqNoCT)
	if w1.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("missing Content-Type bypassed body limit: got %d, want 413", w1.Code)
	}

	// 2. text/plain must still be capped by jsonLimit
	reqPlain := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(oversized))
	reqPlain.Header.Set("Content-Type", "text/plain")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, reqPlain)
	if w2.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("text/plain bypassed body limit: got %d, want 413", w2.Code)
	}

	// 3. multipart/form-data uses uploadLimit (2MB) so 1MB+1KB succeeds
	reqMultipart := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(oversized))
	reqMultipart.Header.Set("Content-Type", "multipart/form-data; boundary=abc")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, reqMultipart)
	if w3.Code != http.StatusOK {
		t.Fatalf("multipart within uploadLimit failed: got %d, want 200", w3.Code)
	}

	// 4. WebSocket upgrade skips body limit
	reqWS := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(oversized))
	reqWS.Header.Set("Upgrade", "websocket")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, reqWS)
	if w4.Code != http.StatusOK {
		t.Fatalf("websocket upgrade should skip body limit: got %d, want 200", w4.Code)
	}

	// 5. /upload/chunk uses chunk body limit (capped by uploadLimit=2MB, not jsonLimit=1MB)
	r.POST("/api/v1/terminals/:id/upload/chunk", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	})
	reqChunkOK := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk", bytes.NewReader(oversized))
	reqChunkOK.Header.Set("Content-Type", "application/octet-stream")
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, reqChunkOK)
	if w5.Code != http.StatusOK {
		t.Fatalf("chunk within uploadLimit failed: got %d, want 200", w5.Code)
	}

	tooLargeChunk := bytes.Repeat([]byte("b"), (2<<20)+1024)
	reqChunkTooBig := httptest.NewRequest(http.MethodPost, "/api/v1/terminals/1/upload/chunk", bytes.NewReader(tooLargeChunk))
	reqChunkTooBig.Header.Set("Content-Type", "application/octet-stream")
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, reqChunkTooBig)
	if w6.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized chunk should return 413: got %d", w6.Code)
	}
}

func TestShouldSkipEncryptionForChunkUpload(t *testing.T) {
	if !shouldSkipEncryption("/api/v1/terminals/1/upload/chunk") {
		t.Fatalf("expected /upload/chunk to skip encryption")
	}
	if !shouldSkipEncryption("/api/v1/terminals/1/upload") {
		t.Fatalf("expected /upload to skip encryption")
	}
}

func TestClearSessionHonorsCookieSecureConfig(t *testing.T) {
	origSecure := config.GlobalConfig.Auth.CookieSecure
	defer func() {
		config.GlobalConfig.Auth.CookieSecure = origSecure
	}()

	config.GlobalConfig.Auth.CookieSecure = true

	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	r := gin.New()
	r.Use(sessions.Sessions("datax_session", store))
	r.POST("/clear", func(c *gin.Context) {
		sess := sessions.Default(c)
		sess.Set("userID", uint(1))
		clearSession(c, sess)
		c.Status(http.StatusOK)
	})

	// Plain HTTP request without X-Forwarded-Proto
	req := httptest.NewRequest(http.MethodPost, "/clear", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected Set-Cookie header from clearSession")
	}
	if !cookies[0].Secure {
		t.Fatalf("expected Secure=true on cleared cookie when auth.cookie_secure=true")
	}
	if cookies[0].MaxAge >= 0 {
		t.Fatalf("expected MaxAge<0 on cleared cookie, got %d", cookies[0].MaxAge)
	}
}

// --- Lightweight SQL driver stub to test middleware/permission.go query count & caching ---

type mwStubHandler func(query string, args []driver.NamedValue) (driver.Rows, error)

var (
	mwStubMu       sync.Mutex
	mwStubHandlers = map[string]mwStubHandler{}
	mwStubOnce     sync.Once
)

type mwStubDriver struct{}

func (d *mwStubDriver) Open(dsn string) (driver.Conn, error) {
	return &mwStubConn{dsn: dsn}, nil
}

type mwStubConn struct{ dsn string }

func (c *mwStubConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (c *mwStubConn) Close() error                        { return nil }
func (c *mwStubConn) Begin() (driver.Tx, error)           { return &mwStubTx{}, nil }

func (c *mwStubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	mwStubMu.Lock()
	h := mwStubHandlers[c.dsn]
	mwStubMu.Unlock()
	if h == nil {
		return &mwStubRows{cols: []string{"1"}}, nil
	}
	return h(query, args)
}

type mwStubTx struct{}

func (t *mwStubTx) Commit() error   { return nil }
func (t *mwStubTx) Rollback() error { return nil }

type mwStubRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *mwStubRows) Columns() []string { return r.cols }
func (r *mwStubRows) Close() error      { return nil }
func (r *mwStubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func openMWStubGormDB(t *testing.T, name string, h mwStubHandler) *gorm.DB {
	t.Helper()
	mwStubOnce.Do(func() {
		sql.Register("mw_stub_driver", &mwStubDriver{})
	})
	mwStubMu.Lock()
	mwStubHandlers[name] = h
	mwStubMu.Unlock()
	t.Cleanup(func() {
		mwStubMu.Lock()
		delete(mwStubHandlers, name)
		mwStubMu.Unlock()
	})
	sqlDB, err := sql.Open("mw_stub_driver", name)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	gdb, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open failed: %v", err)
	}
	return gdb
}

func TestPermissionContextCachingAdminAndNonAdmin(t *testing.T) {
	origDB := models.DB
	defer func() { models.DB = origDB }()

	t.Run("admin hits DB once per request", func(t *testing.T) {
		var queryCount atomic.Int32
		models.DB = openMWStubGormDB(t, "perm_admin", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			queryCount.Add(1)
			if !strings.Contains(query, "roles.status = 1") || !strings.Contains(query, "user_roles.deleted_at IS NULL") {
				t.Errorf("unexpected permission query missing active/soft-delete filters: %s", query)
			}
			return &mwStubRows{
				cols: []string{"role_code", "perm_code"},
				data: [][]driver.Value{{"admin", ""}},
			}, nil
		})

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("userID", uint(1))

		ok, err := HasAnyPermissionContext(c, "system.users.list")
		if err != nil || !ok {
			t.Fatalf("expected admin allowed, got ok=%v err=%v", ok, err)
		}
		// Subsequent calls in same request must hit cache (0 extra DB queries)
		isAdm, err := IsAdminContext(c)
		if err != nil || !isAdm {
			t.Fatalf("expected cached admin=true, got ok=%v err=%v", isAdm, err)
		}
		ok2, err := HasAnyPermissionContext(c, "job.shell.execute")
		if err != nil || !ok2 {
			t.Fatalf("expected cached admin permission=true, got ok=%v err=%v", ok2, err)
		}
		if got := queryCount.Load(); got != 1 {
			t.Fatalf("expected exactly 1 DB query for admin request, got %d", got)
		}
	})

	t.Run("non-admin caches isAdmin=false and checked permissions", func(t *testing.T) {
		var queryCount atomic.Int32
		models.DB = openMWStubGormDB(t, "perm_user", func(query string, _ []driver.NamedValue) (driver.Rows, error) {
			n := queryCount.Add(1)
			if n == 1 {
				return &mwStubRows{
					cols: []string{"role_code", "perm_code"},
					data: [][]driver.Value{{"operator", "job.list.view"}},
				}, nil
			}
			return &mwStubRows{cols: []string{"code"}}, nil
		})

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("userID", uint(2))

		ok, err := HasAnyPermissionContext(c, "job.list.view")
		if err != nil || !ok {
			t.Fatalf("expected job.list.view allowed, got ok=%v err=%v", ok, err)
		}
		// Cached isAdmin=false -> 0 extra DB queries
		isAdm, err := IsAdminContext(c)
		if err != nil || isAdm {
			t.Fatalf("expected cached isAdmin=false, got %v err=%v", isAdm, err)
		}
		// Re-checking same perm -> 0 extra DB queries
		okRepeat, err := HasAnyPermissionContext(c, "job.list.view")
		if err != nil || !okRepeat {
			t.Fatalf("expected cached permission true, got %v err=%v", okRepeat, err)
		}
		if got := queryCount.Load(); got != 1 {
			t.Fatalf("expected 1 DB query before new perm check, got %d", got)
		}
		// Checking a different uncached perm -> 1 additional DB query, then cached false
		okOther, err := HasAnyPermissionContext(c, "job.shell.execute")
		if err != nil || okOther {
			t.Fatalf("expected job.shell.execute denied, got %v err=%v", okOther, err)
		}
		okOther2, err := HasAnyPermissionContext(c, "job.shell.execute")
		if err != nil || okOther2 {
			t.Fatalf("expected cached job.shell.execute denied, got %v err=%v", okOther2, err)
		}
		if got := queryCount.Load(); got != 2 {
			t.Fatalf("expected 2 total DB queries, got %d", got)
		}
	})
}
