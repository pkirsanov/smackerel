package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/smackerel/smackerel/internal/config"
)

// DoD 01-10 — mcp.knowledge_server (and its companions) resolve fail-loud with
// NO default: absent or malformed aborts startup, and each refusal names the
// offending key.
func TestResolveMCPSettings_FailLoudNoDefault(t *testing.T) {
	good := map[string]string{
		mcpKnowledgeServerEnvVar:   "true",
		mcpAudienceEnvVar:          "smackerel-mcp-test",
		mcpMaxRequestBytesEnvVar:   "1048576",
		mcpToolTimeoutEnvVar:       "7",
		mcpActiveTopicsLimitEnvVar: "13",
		mcpRecallLimitEnvVar:       "9",
		mcpGraphLimitEnvVar:        "11",
		mcpCredentialTTLEnvVar:     "24",

		mcpRecallQueryMaxCharsEnvVar: "200",
		mcpRateLimitPerClientEnvVar:  "17",
		mcpAllowedOriginsJSONEnvVar:  `["https://ok.example"]`,
	}
	s, err := resolveMCPSettings(good)
	if err != nil || !s.Enabled || s.Audience != "smackerel-mcp-test" || s.MaxRequestBytes != 1048576 ||
		s.ToolTimeout != 7*time.Second || s.ActiveTopicsLimit != 13 || s.RecallLimit != 9 || s.GraphLimit != 11 || s.CredentialTTL != 24*time.Hour ||
		s.RecallQueryMaxChars != 200 || s.RateLimitPerClientPerMinute != 17 || len(s.AllowedOrigins) != 1 || s.AllowedOrigins[0] != "https://ok.example" {
		t.Fatalf("good env: %+v err=%v", s, err)
	}
	off := map[string]string{mcpKnowledgeServerEnvVar: "false", mcpAudienceEnvVar: "a", mcpMaxRequestBytesEnvVar: "10",
		mcpToolTimeoutEnvVar: "1", mcpActiveTopicsLimitEnvVar: "1", mcpRecallLimitEnvVar: "1", mcpGraphLimitEnvVar: "1", mcpCredentialTTLEnvVar: "1",
		mcpRecallQueryMaxCharsEnvVar: "1", mcpRateLimitPerClientEnvVar: "1", mcpAllowedOriginsJSONEnvVar: "[]"}
	if s, err := resolveMCPSettings(off); err != nil || s.Enabled {
		t.Fatalf("explicit false must resolve to disabled: %+v %v", s, err)
	} else if s.AllowedOrigins == nil || len(s.AllowedOrigins) != 0 {
		t.Fatalf("an explicit [] must resolve to an empty (non-nil) allow-list, got %#v", s.AllowedOrigins)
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
		"flag absent":         {clone(mcpKnowledgeServerEnvVar, nil), mcpKnowledgeServerEnvVar},
		"flag empty":          {clone("", map[string]string{mcpKnowledgeServerEnvVar: ""}), mcpKnowledgeServerEnvVar},
		"flag 1":              {clone("", map[string]string{mcpKnowledgeServerEnvVar: "1"}), mcpKnowledgeServerEnvVar},
		"flag TRUE":           {clone("", map[string]string{mcpKnowledgeServerEnvVar: "TRUE"}), mcpKnowledgeServerEnvVar},
		"flag yes":            {clone("", map[string]string{mcpKnowledgeServerEnvVar: "yes"}), mcpKnowledgeServerEnvVar},
		"audience absent":     {clone(mcpAudienceEnvVar, nil), mcpAudienceEnvVar},
		"audience empty":      {clone("", map[string]string{mcpAudienceEnvVar: ""}), mcpAudienceEnvVar},
		"bound absent":        {clone(mcpMaxRequestBytesEnvVar, nil), mcpMaxRequestBytesEnvVar},
		"bound zero":          {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "0"}), mcpMaxRequestBytesEnvVar},
		"bound negative":      {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "-5"}), mcpMaxRequestBytesEnvVar},
		"bound not number":    {clone("", map[string]string{mcpMaxRequestBytesEnvVar: "lots"}), mcpMaxRequestBytesEnvVar},
		"timeout absent":      {clone(mcpToolTimeoutEnvVar, nil), mcpToolTimeoutEnvVar},
		"timeout zero":        {clone("", map[string]string{mcpToolTimeoutEnvVar: "0"}), mcpToolTimeoutEnvVar},
		"timeout not num":     {clone("", map[string]string{mcpToolTimeoutEnvVar: "soon"}), mcpToolTimeoutEnvVar},
		"limit absent":        {clone(mcpActiveTopicsLimitEnvVar, nil), mcpActiveTopicsLimitEnvVar},
		"limit empty":         {clone("", map[string]string{mcpActiveTopicsLimitEnvVar: ""}), mcpActiveTopicsLimitEnvVar},
		"limit negative":      {clone("", map[string]string{mcpActiveTopicsLimitEnvVar: "-1"}), mcpActiveTopicsLimitEnvVar},
		"recall absent":       {clone(mcpRecallLimitEnvVar, nil), mcpRecallLimitEnvVar},
		"recall zero":         {clone("", map[string]string{mcpRecallLimitEnvVar: "0"}), mcpRecallLimitEnvVar},
		"recall not num":      {clone("", map[string]string{mcpRecallLimitEnvVar: "many"}), mcpRecallLimitEnvVar},
		"ttl absent":          {clone(mcpCredentialTTLEnvVar, nil), mcpCredentialTTLEnvVar},
		"ttl zero":            {clone("", map[string]string{mcpCredentialTTLEnvVar: "0"}), mcpCredentialTTLEnvVar},
		"ttl not num":         {clone("", map[string]string{mcpCredentialTTLEnvVar: "a year"}), mcpCredentialTTLEnvVar},
		"graph absent":        {clone(mcpGraphLimitEnvVar, nil), mcpGraphLimitEnvVar},
		"graph zero":          {clone("", map[string]string{mcpGraphLimitEnvVar: "0"}), mcpGraphLimitEnvVar},
		"graph not num":       {clone("", map[string]string{mcpGraphLimitEnvVar: "wide"}), mcpGraphLimitEnvVar},
		"query max absent":    {clone(mcpRecallQueryMaxCharsEnvVar, nil), mcpRecallQueryMaxCharsEnvVar},
		"query max zero":      {clone("", map[string]string{mcpRecallQueryMaxCharsEnvVar: "0"}), mcpRecallQueryMaxCharsEnvVar},
		"query max not num":   {clone("", map[string]string{mcpRecallQueryMaxCharsEnvVar: "long"}), mcpRecallQueryMaxCharsEnvVar},
		"rate limit absent":   {clone(mcpRateLimitPerClientEnvVar, nil), mcpRateLimitPerClientEnvVar},
		"rate limit zero":     {clone("", map[string]string{mcpRateLimitPerClientEnvVar: "0"}), mcpRateLimitPerClientEnvVar},
		"rate limit negative": {clone("", map[string]string{mcpRateLimitPerClientEnvVar: "-3"}), mcpRateLimitPerClientEnvVar},
		"origins absent":      {clone(mcpAllowedOriginsJSONEnvVar, nil), mcpAllowedOriginsJSONEnvVar},
		"origins empty":       {clone("", map[string]string{mcpAllowedOriginsJSONEnvVar: ""}), mcpAllowedOriginsJSONEnvVar},
		"origins null":        {clone("", map[string]string{mcpAllowedOriginsJSONEnvVar: "null"}), mcpAllowedOriginsJSONEnvVar},
		"origins not array":   {clone("", map[string]string{mcpAllowedOriginsJSONEnvVar: `"https://a"`}), mcpAllowedOriginsJSONEnvVar},
		"origins csv":         {clone("", map[string]string{mcpAllowedOriginsJSONEnvVar: "https://a,https://b"}), mcpAllowedOriginsJSONEnvVar},
		"origins blank entry": {clone("", map[string]string{mcpAllowedOriginsJSONEnvVar: `[""]`}), mcpAllowedOriginsJSONEnvVar},
		"everything empty":    {map[string]string{}, mcpKnowledgeServerEnvVar},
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
	if err := mountMCP(mux, mcpSettings{Enabled: false}, cfg, nil, "t", mcpContextSources{}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("flag off: /mcp = %d, want 404 (nothing mounted)", rec.Code)
	}

	// Enabled with no signing key must REFUSE to mount, not mount a verifier
	// that can never succeed (or worse, one that skips verification).
	valid := mcpSettings{Enabled: true, Audience: "a", MaxRequestBytes: 10, ToolTimeout: time.Second, ActiveTopicsLimit: 5, RecallLimit: 5, GraphLimit: 5, RecallQueryMaxChars: 64, RateLimitPerClientPerMinute: 30}
	err := mountMCP(mux, valid, cfg, &fakeRegistryDB{}, "t", mcpContextSources{})
	if err == nil || !strings.Contains(err.Error(), "signing") {
		t.Fatalf("enabled without signing material must refuse: %v", err)
	}

	// A zero per-tool timeout has no default to fall back on: the manifest
	// refuses to build and /mcp is not mounted.
	noTimeout := valid
	noTimeout.ToolTimeout = 0
	if err := mountMCP(mux, noTimeout, cfg, &fakeRegistryDB{}, "t", mcpContextSources{}); err == nil || !strings.Contains(err.Error(), "ToolTimeout") {
		t.Fatalf("zero tool timeout must refuse to mount: %v", err)
	}
}
