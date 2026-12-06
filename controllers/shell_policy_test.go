package controllers

import (
	"bytes"
	"datax-admin/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestShellPolicyController_GetAndValidateDryRun(t *testing.T) {
	gin.SetMode(gin.TestMode)

	origDB := models.DB
	models.DB = nil
	defer func() { models.DB = origDB }()

	ctrl := NewShellPolicyController()
	r := gin.New()
	r.GET("/api/v1/jobs/shell-policy", ctrl.GetShellPolicy)
	r.POST("/api/v1/jobs/shell-policy/validate", ctrl.ValidateShellScript)

	// 1. GET /jobs/shell-policy returns {data: ...}
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/shell-policy", nil)
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("GET shell-policy status=%d body=%s", w1.Code, w1.Body.String())
	}
	var getResp struct {
		Data struct {
			Enabled             bool     `json:"enabled"`
			AllowedInterpreters []string `json:"allowed_interpreters"`
			BlockCommandSubst   bool     `json:"block_command_subst"`
			MaxScriptLength     int      `json:"max_script_length"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w1.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("unmarshal GET response: %v", err)
	}
	if !getResp.Data.BlockCommandSubst || getResp.Data.MaxScriptLength <= 0 {
		t.Fatalf("unexpected default policy response: %+v", getResp.Data)
	}

	// 2. POST /jobs/shell-policy/validate with dry-run override policy
	body := `{
		"interpreter": "bash",
		"command": "echo hi; /bin/rm -rf /tmp/x",
		"policy": {
			"enabled": true,
			"allowed_interpreters": ["bash"],
			"allowed_commands": ["echo"],
			"blocked_commands": ["rm"],
			"allowed_work_dirs": [],
			"block_command_subst": true,
			"block_pipe": false,
			"block_redirect": false,
			"max_script_length": 4096
		}
	}`
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/shell-policy/validate", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("POST validate status=%d body=%s", w2.Code, w2.Body.String())
	}
	var valResp struct {
		Data struct {
			Allowed           bool     `json:"allowed"`
			Reason            string   `json:"reason"`
			ExtractedCommands []string `json:"extracted_commands"`
			Warnings          []string `json:"warnings"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &valResp); err != nil {
		t.Fatalf("unmarshal validate response: %v", err)
	}
	if valResp.Data.Allowed {
		t.Fatalf("expected /bin/rm to be rejected in dry-run validate")
	}
	if len(valResp.Data.ExtractedCommands) != 2 {
		t.Fatalf("expected 2 extracted commands, got %v", valResp.Data.ExtractedCommands)
	}
}
