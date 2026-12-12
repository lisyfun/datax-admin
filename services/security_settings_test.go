package services

import (
	"datax-admin/config"
	"datax-admin/models"
	"reflect"
	"testing"
)

func TestNormalizeRedisAllowedHosts(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		want    []string
		wantErr bool
	}{
		{
			name:  "hostname ip and cidr",
			input: []string{" redis.local ", "10.0.0.1", "10.0.0.0/8", ""},
			want:  []string{"redis.local", "10.0.0.1", "10.0.0.0/8"},
		},
		{
			name:  "deduplicate case insensitive",
			input: []string{"Redis.Local", "redis.local"},
			want:  []string{"Redis.Local"},
		},
		{
			name:  "ipv6",
			input: []string{"::1", "fd00::/8"},
			want:  []string{"::1", "fd00::/8"},
		},
		{
			name:    "invalid cidr",
			input:   []string{"10.0.0.0/33"},
			wantErr: true,
		},
		{
			name:    "invalid hostname",
			input:   []string{"bad host"},
			wantErr: true,
		},
		{
			name:    "invalid characters",
			input:   []string{"redis$local"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeRedisAllowedHosts(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result=%v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSecuritySettingsFallbackToConfig(t *testing.T) {
	origDB := models.DB
	origConfig := config.GlobalConfig
	defer func() {
		models.DB = origDB
		config.GlobalConfig = origConfig
	}()

	models.DB = nil
	config.GlobalConfig.Redis.AllowedHosts = []string{"10.0.0.0/8"}
	config.GlobalConfig.Redis.AllowDangerousCommands = true
	config.GlobalConfig.Kafka.InsecureSkipVerify = true
	strict := false
	config.GlobalConfig.SSH.StrictHostKeyChecking = &strict
	config.GlobalConfig.SSH.TrustOnFirstUse = true

	got := NewSecuritySettingsService().Get()
	if !reflect.DeepEqual(got.RedisAllowedHosts, []string{"10.0.0.0/8"}) {
		t.Fatalf("RedisAllowedHosts = %v", got.RedisAllowedHosts)
	}
	if !got.RedisAllowDangerousCommands || !got.KafkaInsecureSkipVerify || !got.SSHTrustOnFirstUse {
		t.Fatalf("bool fallbacks not applied: %+v", got)
	}
	if got.SSHStrictHostKeyChecking {
		t.Fatalf("SSHStrictHostKeyChecking should follow config (false)")
	}
}
