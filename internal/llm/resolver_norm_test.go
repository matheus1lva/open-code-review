// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package llm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestNormalizeAuthHeader covers every branch of NormalizeAuthHeader,
// including the empty pass-through, the two canonical forms, the "bearer"
// alias, and the unsupported-value error.
func TestNormalizeAuthHeader(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"  ", "", false},
		{"x-api-key", "x-api-key", false},
		{"X-API-KEY", "x-api-key", false},
		{"authorization", "authorization", false},
		{"Bearer", "authorization", false},
		{"  Authorization  ", "authorization", false},
		{"cookie", "", true},
	}
	for _, c := range cases {
		got, err := NormalizeAuthHeader(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("NormalizeAuthHeader(%q) err=%v, wantErr=%v", c.in, err, c.wantErr)
			continue
		}
		if got != c.want {
			t.Errorf("NormalizeAuthHeader(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestTryCCEnv covers tryCCEnv: the model-override branch, a successful resolve
// from the ANTHROPIC_* environment, and the incomplete-environment miss.
func TestTryCCEnv(t *testing.T) {
	t.Run("model override wins over env model", func(t *testing.T) {
		t.Setenv(envCCBaseURL, "https://cc.example")
		t.Setenv(envCCToken, "tok")
		t.Setenv(envCCModel, "env-model")

		ep, ok, err := tryCCEnv("override-model")
		if err != nil || !ok {
			t.Fatalf("tryCCEnv: ok=%v err=%v", ok, err)
		}
		if ep.Model != "override-model" {
			t.Errorf("model = %q, want override-model", ep.Model)
		}
		if ep.Protocol != ProtocolAnthropic || ep.AuthHeader != "authorization" {
			t.Errorf("unexpected protocol/auth: %q %q", ep.Protocol, ep.AuthHeader)
		}
	})

	t.Run("incomplete environment is a miss", func(t *testing.T) {
		t.Setenv(envCCBaseURL, "https://cc.example")
		t.Setenv(envCCToken, "")
		t.Setenv(envCCModel, "m")

		_, ok, err := tryCCEnv("")
		if err != nil || ok {
			t.Fatalf("tryCCEnv should miss on empty token: ok=%v err=%v", ok, err)
		}
	})
}

func TestClaudeCodeOAuthToken_EnvironmentOverridesCredentialsFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	credentialsPath := filepath.Join(home, ".claude", ".credentials.json")
	if err := os.MkdirAll(filepath.Dir(credentialsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(credentialsPath, []byte(`{"claudeAiOauth":{"accessToken":"file-token"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "  env-token  ")

	token, err := ClaudeCodeOAuthToken()
	if err != nil {
		t.Fatalf("ClaudeCodeOAuthToken: %v", err)
	}
	if token != "env-token" {
		t.Errorf("token = %q, want env-token", token)
	}
}

func TestClaudeCodeOAuthToken_ReadsConfigDirCredentials(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "")
	configDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", configDir)
	data, err := json.Marshal(map[string]any{
		"claudeAiOauth": map[string]string{"accessToken": "file-token"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, ".credentials.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}

	token, err := ClaudeCodeOAuthToken()
	if err != nil {
		t.Fatalf("ClaudeCodeOAuthToken: %v", err)
	}
	if token != "file-token" {
		t.Errorf("token = %q, want file-token", token)
	}
}

func TestClaudeCodeOAuthToken_InvalidCredentials(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "")
	configDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", configDir)
	if err := os.WriteFile(filepath.Join(configDir, ".credentials.json"), []byte("not-json"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ClaudeCodeOAuthToken(); err == nil {
		t.Fatal("ClaudeCodeOAuthToken should reject malformed credentials")
	}
}

func TestTryCCOAuth(t *testing.T) {
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "oauth-token")
	t.Setenv("ANTHROPIC_BASE_URL", "")
	t.Setenv("ANTHROPIC_MODEL", "claude-sonnet-4-6")

	ep, ok, err := tryCCOAuth("")
	if err != nil || !ok {
		t.Fatalf("tryCCOAuth: ok=%v err=%v", ok, err)
	}
	if ep.URL != "https://api.anthropic.com/v1/messages" {
		t.Errorf("URL = %q, want https://api.anthropic.com/v1/messages", ep.URL)
	}
	if ep.Token != "oauth-token" || ep.Model != "claude-sonnet-4-6" {
		t.Errorf("endpoint = %+v", ep)
	}
	if ep.Protocol != ProtocolAnthropic || ep.AuthHeader != "authorization" || !ep.OAuth {
		t.Errorf("protocol/auth/oauth = %q/%q/%v", ep.Protocol, ep.AuthHeader, ep.OAuth)
	}

	ep, ok, err = tryCCOAuth("claude-opus-4-6")
	if err != nil || !ok || ep.Model != "claude-opus-4-6" {
		t.Fatalf("tryCCOAuth override: endpoint=%+v ok=%v err=%v", ep, ok, err)
	}
}
