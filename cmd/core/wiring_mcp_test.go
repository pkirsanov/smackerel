package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/smackerel/smackerel/internal/config"
)

// DoD 01-10 — mcp.knowledge_server (and its companions) resolve fail-loud with
// NO default: absent or malformed aborts startup, and each refusal names the
// offending key.
func TestResolveMCPSettings_FailLoudNoDefault(t *testing.T) {
	good := map[string]string{
		mcpKnowledgeServerEnvVar: "true",
		mcpAudienceEnvVar:        "smackerel-mcp-test",
		mcpMaxRequestBytesEnvVar: "1048576",
	}
	s, err := resolveMCPSettings(good)
	if err != nil || !s.Enabled || s.Audience != "smackerel-mcp-test" || s.MaxRequestBytes != 1048576 {
		t.Fatalf("good env: %+v err=%v", s, err)
	}
	off := map[string]string{mcpKnowledgeServerEnvVar: "false", mcpAudienceEnvVar: "a", mcpMaxRequestBytesEnvVar: "10"}
	if s, err := resolveMCPSettings(off); err != nil || s.Enabled {
		t.Fatalf("explicit false must resolve to disabled: %+v %v", s, err)
	}

	clone := func(drop string, set map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range good {
			m[k] = v
		}
		if drop != "" {
			delete(m, drop)
		}
		for k, v := range set {
			m[k] = v
		}
		return m
	}
	cases := map[string]struct {
		env  map[string]string
		want string
	}{
		"flag absent":      {clone(mcpKnowledgeServerEnvVar, nil), mcpKnowledgeServerEnvVar},
		"flag empty":       {clone("", map[string]string{mcpKnowledgeServerEnvVar: ""}), mcpKnowledgeServerEnvVar},
		"flag 1":           {clone("", map[string]string{mcpKnowledgeServerEnvVar: "1"}), mcpKnowledgeServerEnvVar},
		"flag TRUE":        {clone("", map[string]string{mcpKnowledgeServerEnvVar: "TRUE"}), mcpKnowledgeServerEnvVar},
		"flag yes":         {clone("", map[string]string{mcpKnowledgeServerEnvVar: "yes"}), mcpKnowledgeServerEnvVar},
		"audience absent":  {clone(mcpAudienceEnvVar, nil), mcpAudienceEnvVar},
		"audience empty":   {clone("", map[string]string{mcpAudienceEnvVar: ""}), mcpAudienceEnvVar},
		"bound absent":     {clone(mcpMaxRequestBytesEnvVar, nil), mcpMaxRequestBytesEnvVar},
		"bound zero":       {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "0"}), mcpMaxRequestBytesEnvVar},
		"bound negative":   {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "-5"}), mcpMaxRequestBytesEnvVar},
		"bound not number": {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "lots"}), mcpMaxRequestBytesEnvVar},
		"everything empty": {map[string]string{}, mcpKnowledgeServerEnvVar},
	}
	for name, c := range cases {
		_, err := resolveMCPSettings(c.env)
		if err == nil {
			t.Errorf("%s: startup was not refused", name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: refusal %q does not name %s", name, err, c.want)
		}
	}
}

func TestMountMCP_DisabledMountsNothing_EnabledMountsAtMCP(t *testing.T) {
	mux := chi.NewRouter()
	cfg := &config.Config{}
	if err := mountMCP(mux, mcpSettings{Enabled: false}, cfg, nil, "t"); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("flag off: /mcp = %d, want 404 (nothing mounted)", rec.Code)
	}

	// Enabled with no signing key must REFUSE to mount, not mount a verifier
	// that can never succeed (or worse, one that skips verification).
	err := mountMCP(mux, mcpSettings{Enabled: true, Audience: "a", MaxRequestBytes: 10}, cfg, nopExec{}, "t")
	if err == nil || !strings.Contains(err.Error(), "signing") {
		t.Fatalf("enabled without signing material must refuse: %v", err)
	}
}

type nopExec struct{}

func (nopExec) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
