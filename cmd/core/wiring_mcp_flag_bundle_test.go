package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"gopkg.in/yaml.v3"

	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
)

// Spec 109 Scope 07 (TP-07-05, code-level half): the value each release-train
// bundle carries for mcpKnowledgeServer, fed through the REAL resolver and the
// REAL mount, decides whether /mcp exists on the listener. `next` (true) serves
// a working initialize; `mvp` (false) mounts nothing, so the path is a 404.
func TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05(t *testing.T) {
	root := filepath.Join("..", "..")
	fx := mcptest.NewFixture(t, "smackerel-mcp-test")
	cfg := &config.Config{}
	cfg.Auth.SigningActivePrivateKey = fx.Priv
	cfg.Auth.SigningActiveKeyID = fx.KeyID

	want := map[string]int{"next": http.StatusOK, "mvp": http.StatusNotFound}
	for train, wantCode := range want {
		raw, err := os.ReadFile(filepath.Join(root, "config", "feature-flags."+train+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Flags map[string]yaml.Node `yaml:"flags"`
		}
		if err := yaml.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		flag, ok := b.Flags["mcpKnowledgeServer"]
		if !ok {
			t.Fatalf("train %s bundle does not declare mcpKnowledgeServer", train)
		}

		s, err := resolveMCPSettings(map[string]string{
			mcpKnowledgeServerEnvVar:   flag.Value,
			mcpAudienceEnvVar:          "smackerel-mcp-test",
			mcpMaxRequestBytesEnvVar:   "65536",
			mcpToolTimeoutEnvVar:       "5",
			mcpActiveTopicsLimitEnvVar: "5",
			mcpRecallLimitEnvVar:       "5",
			mcpGraphLimitEnvVar:        "5",
			mcpCredentialTTLEnvVar:     "5",

			mcpRecallQueryMaxCharsEnvVar: "100",
			mcpRateLimitPerClientEnvVar:  "30",
			mcpAllowedOriginsJSONEnvVar:  "[]",
		})
		if err != nil {
			t.Fatalf("train %s: %v", train, err)
		}
		mux := chi.NewRouter()
		clientID, jti := "client-"+train, "jti-"+train
		regDB := &fakeRegistryDB{clientID: clientID, tokenID: jti, toolsets: []string{"context"}}
		if err := mountMCP(mux, s, cfg, regDB, "t", mcpContextSources{}); err != nil {
			t.Fatalf("train %s: mount: %v", train, err)
		}
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+fx.MintBound(t, clientID, jti))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != wantCode {
			t.Fatalf("train %s (mcpKnowledgeServer=%s): /mcp = %d, want %d; body=%s", train, flag.Value, rec.Code, wantCode, rec.Body.String())
		}
		if wantCode == http.StatusOK && !strings.Contains(rec.Body.String(), `"serverInfo"`) {
			t.Fatalf("train %s: initialize did not return serverInfo: %s", train, rec.Body.String())
		}
	}
}
