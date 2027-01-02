package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/memreg"
	"github.com/smackerel/smackerel/internal/mcp/registry/opcli"
)

func mcpOperatorEnvMap(ttl string) map[string]string {
	env := map[string]string{
		mcpKnowledgeServerEnvVar: "true", mcpAudienceEnvVar: "smackerel-mcp-cmd-test", mcpMaxRequestBytesEnvVar: "1048576",
		mcpToolTimeoutEnvVar: "7", mcpActiveTopicsLimitEnvVar: "13", mcpRecallLimitEnvVar: "9", mcpGraphLimitEnvVar: "11",
		mcpRecallQueryMaxCharsEnvVar: "100", mcpRateLimitPerClientEnvVar: "30", mcpAllowedOriginsJSONEnvVar: "[]",
	}
	if ttl != "" {
		env[mcpCredentialTTLEnvVar] = ttl
	}
	return env
}

// TP-08-02 (cmd/core half): the operator command takes its audience and lifetime
// from the SST-derived settings, never from a default. An absent
// mcp.credential_ttl_hours refuses the command; the credential it mints carries
// the configured audience and lifetime, binds jti, carries no scope, and a
// legacy `auth enroll`-shaped token is still rejected at gate 1.
func TestMCPOperatorMintInput_FromSSTNoDefaults_TP_08_02(t *testing.T) {
	fx := mcptest.NewFixture(t, "smackerel-mcp-cmd-test")
	cfg := &config.Config{}
	cfg.Auth.SigningActivePrivateKey = fx.Priv
	cfg.Auth.SigningActiveKeyID = fx.KeyID
	cfg.Auth.AtRestHashingKey = "cmd-test-hash-key-not-the-signing-key"

	if _, err := resolveMCPSettings(mcpOperatorEnvMap("")); err == nil || !strings.Contains(err.Error(), mcpCredentialTTLEnvVar) {
		t.Fatalf("absent mcp.credential_ttl_hours must refuse and name the key: %v", err)
	}
	settings, err := resolveMCPSettings(mcpOperatorEnvMap("48"))
	if err != nil {
		t.Fatal(err)
	}
	in, err := mcpOperatorMintInput(cfg, settings)
	if err != nil {
		t.Fatal(err)
	}
	if in.Audience != "smackerel-mcp-cmd-test" || in.TTL != 48*time.Hour {
		t.Fatalf("mint input = %+v, want the SST audience and a 48h lifetime", in)
	}
	in.ClientID = "mcpc_cmd"
	m, err := opcli.Mint(in)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := auth.VerifyAndParse(m.WireToken, fx.VerifyOptions())
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Audience != "smackerel-mcp-cmd-test" || parsed.TokenID != m.TokenID || len(parsed.Scopes) != 0 || m.ExpiresAt.Sub(m.IssuedAt) != 48*time.Hour {
		t.Fatalf("parsed = %+v minted = %+v", parsed, m)
	}

	// Missing signing or hashing material refuses, no fallback to an empty key.
	for name, mut := range map[string]func(*config.Config){
		"no signing key": func(c *config.Config) { c.Auth.SigningActivePrivateKey = "" },
		"no key id":      func(c *config.Config) { c.Auth.SigningActiveKeyID = "" },
		"no hash key":    func(c *config.Config) { c.Auth.AtRestHashingKey = "" },
	} {
		c := *cfg
		mut(&c)
		if _, err := mcpOperatorMintInput(&c, settings); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	// The legacy path: a no-audience token (what auth enroll|rotate mint) is
	// rejected at gate 1 by the MCP verifier.
	legacy, err := auth.IssueToken(auth.IssueOptions{UserID: "mcpc_cmd", TokenID: "jti-legacy", SigningKey: fx.Priv, KeyID: fx.KeyID,
		TTL: time.Hour, Issuer: "smackerel", Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	v, err := authz.NewVerifier(fx.VerifyOptions(), settings.Audience, memreg.New())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Verify(bearerRequest(legacy.WireToken)); err == nil || !strings.Contains(err.Error(), "audience") {
		t.Fatalf("legacy token at gate 1: %v, want an audience rejection", err)
	}
}

// D-08-3: the operator command never goes through IssueAndPersistToken (no
// Audience field, and auth_tokens.user_id FKs auth_users, which would enrol MCP
// clients as first-party principals), and never hands the wire token to slog.
func TestMCPOperatorSurface_NeverUsesFirstPartyPersistence_TP_08_02(t *testing.T) {
	for _, f := range []string{"cmd_mcp.go", "../../internal/mcp/registry/opcli/opcli.go", "../../internal/mcp/registry/opcli/mint.go", "../../internal/mcp/registry/registry.go"} {
		b, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(b), "\n") {
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(trim, "//") {
				continue
			}
			for _, banned := range []string{"IssueAndPersistToken", "IssueAndPersistOptions", "BearerStore", "auth_tokens", "auth_users"} {
				if strings.Contains(line, banned) {
					t.Errorf("%s:%d uses %s: MCP clients must not enter the first-party principal tables", f, n+1, banned)
				}
			}
			if strings.Contains(line, "slog.") && (strings.Contains(line, "WireToken") || strings.Contains(line, "Credential")) {
				t.Errorf("%s:%d passes a credential to slog: %s", f, n+1, trim)
			}
		}
	}
}
