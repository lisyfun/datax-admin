package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return p
}

func TestLoadConfig_EnvOverridesMinimalYAML(t *testing.T) {
	// 模拟极简 config.yaml：省略 db.schema、kafka.*、redis.ca_file、init.force_reset 等键
	cfgPath := writeTempConfig(t, `
server:
  port: ":28080"
db:
  type: mysql
  host: localhost
  port: 3306
  dbname: default_db
`)

	t.Setenv("DB_NAME", "override_via_db_name")
	t.Setenv("DB_SCHEMA", "analytics")
	t.Setenv("DB_PASSWORD", "s3cr3t pass'word")
	t.Setenv("KAFKA_INSECURE_SKIP_VERIFY", "true")
	t.Setenv("KAFKA_CA_FILE", "/etc/certs/kafka-ca.pem")
	t.Setenv("REDIS_CA_FILE", "/etc/certs/redis-ca.pem")
	t.Setenv("INIT_FORCE_RESET", "true")
	t.Setenv("AUTH_COOKIE_SECURE", "false")
	t.Setenv("SERVER_LISTEN_ADDR", "127.0.0.1:28080")
	t.Setenv("SECURITY_ENCRYPTION_KEY", "test-enc-key")

	cfg, err := loadConfigFromFile(cfgPath)
	if err != nil {
		t.Fatalf("loadConfigFromFile failed: %v", err)
	}

	if cfg.Database.DBName != "override_via_db_name" {
		t.Errorf("DB_NAME override failed: got %q, want %q", cfg.Database.DBName, "override_via_db_name")
	}
	if cfg.Database.Schema != "analytics" {
		t.Errorf("DB_SCHEMA override failed: got %q, want %q", cfg.Database.Schema, "analytics")
	}
	if cfg.Database.Password != "s3cr3t pass'word" {
		t.Errorf("DB_PASSWORD override failed: got %q", cfg.Database.Password)
	}
	if !cfg.Kafka.InsecureSkipVerify {
		t.Errorf("KAFKA_INSECURE_SKIP_VERIFY override failed: got false, want true")
	}
	if cfg.Kafka.CAFile != "/etc/certs/kafka-ca.pem" {
		t.Errorf("KAFKA_CA_FILE override failed: got %q", cfg.Kafka.CAFile)
	}
	if cfg.Redis.CAFile != "/etc/certs/redis-ca.pem" {
		t.Errorf("REDIS_CA_FILE override failed: got %q", cfg.Redis.CAFile)
	}
	if !cfg.Init.ForceReset {
		t.Errorf("INIT_FORCE_RESET override failed: got false, want true")
	}
	if cfg.Auth.CookieSecure {
		t.Errorf("AUTH_COOKIE_SECURE override failed: got true, want false")
	}
	if cfg.Server.ListenAddr != "127.0.0.1:28080" {
		t.Errorf("SERVER_LISTEN_ADDR override failed: got %q", cfg.Server.ListenAddr)
	}
	if cfg.Security.EncryptionKey != "test-enc-key" {
		t.Errorf("SECURITY_ENCRYPTION_KEY override failed: got %q", cfg.Security.EncryptionKey)
	}
}

func TestLoadConfig_DBDBNamePrecedenceOverDBName(t *testing.T) {
	cfgPath := writeTempConfig(t, `
db:
  dbname: yaml_db
`)

	t.Setenv("DB_NAME", "from_db_name")
	t.Setenv("DB_DBNAME", "from_db_dbname")

	cfg, err := loadConfigFromFile(cfgPath)
	if err != nil {
		t.Fatalf("loadConfigFromFile failed: %v", err)
	}
	if cfg.Database.DBName != "from_db_dbname" {
		t.Errorf("expected DB_DBNAME to take precedence over DB_NAME, got %q", cfg.Database.DBName)
	}
}

func TestLoadConfig_TemplateFilesValid(t *testing.T) {
	for _, name := range []string{"../config-mysql.yaml", "../config-postgres.yaml"} {
		cfg, err := loadConfigFromFile(name)
		if err != nil {
			t.Fatalf("load %s failed: %v", name, err)
		}
		if cfg.Database.DBName != "datax_admin" {
			t.Errorf("%s: unexpected dbname %q", name, cfg.Database.DBName)
		}
		if cfg.Database.Password != "" {
			t.Errorf("%s: template must not contain hardcoded db.password", name)
		}
		if cfg.Auth.Secret != "" {
			t.Errorf("%s: template must not contain hardcoded auth.secret", name)
		}
	}
}
