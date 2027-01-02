//go:build integration

// Spec 109 SCOPE-07 — TP-07-04 against the ephemeral test stack's real
// Postgres. The toolsets docs/API.md documents as DELIVERED must equal, by
// two-way set equality, the toolsets and tool names the MCP server built from
// the production adapters actually serves for a credential granted everything;
// hospitality-read and memory-write must be documented as specified-not-
// delivered with a reason and must appear in neither served set. A docs-only
// assertion would pass while the server serves a different set, which is the
// exact dishonesty this feature exists to prevent.
package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/digest"
	"github.com/smackerel/smackerel/internal/docs/mcpdocs"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/mcpdomain"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
	"github.com/smackerel/smackerel/internal/retrieval/routing/strategies/vaguerecall"
	"github.com/smackerel/smackerel/internal/topics"
)

func TestMCPDocsEqualServedSet_TP_07_04(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "..", "..", "docs", "API.md"))
	if err != nil {
		t.Fatalf("docs/API.md is not readable from the test binary: %v", err)
	}
	claims, err := mcpdocs.Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}

	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}
	fx := mcptest.NewFixture(t, mcpCtxAudience)
	v, err := authz.NewVerifier(fx.VerifyOptions(), mcpCtxAudience, mcpRegistryStore(t, pool))
	if err != nil {
		t.Fatal(err)
	}

	src := mcpdomain.NewSources(&digest.Generator{Pool: pool}, topics.NewLifecycle(pool))
	cm, err := capability.ContextManifest(capability.ContextDeps{Briefs: src.Briefs, Topics: src.Topics,
		ActiveTopicsLimit: 3, ToolTimeout: 10 * time.Second, ServerName: "smackerel", ServerVersion: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	rcfg := config.RetrievalRoutingConfig{Enabled: true, IntentConfidenceThreshold: 0.65, VagueRecallEnabled: true,
		WholeDocumentEnabled: true, StructuredAggregateEnabled: true, Contracts: map[string][]string{"place": {"dossier", "vague_recall"}}}
	reg, err := routing.NewContractRegistry(rcfg)
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := mcpdomain.NewCorpus(pool)
	if err != nil {
		t.Fatal(err)
	}
	exec, err := routing.NewExecutor(routing.NewRouter(rcfg, reg), vaguerecall.New(corpus))
	if err != nil {
		t.Fatal(err)
	}
	mem, err := mcpdomain.NewMemory(exec, corpus, reg)
	if err != nil {
		t.Fatal(err)
	}
	mm, err := capability.MemoryManifest(capability.MemoryDeps{QueryMaxChars: mcpRecallQueryMaxChars(t), Memory: mem, RecallLimit: 3, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	people, err := mcpdomain.NewPersonSource(pool)
	if err != nil {
		t.Fatal(err)
	}
	pm, err := capability.PersonManifest(capability.PersonDeps{CandidateLimit: 5, People: people, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	graph, err := mcpdomain.NewGraphSource(pool)
	if err != nil {
		t.Fatal(err)
	}
	gm, err := capability.GraphManifest(capability.GraphDeps{Graph: graph, GraphLimit: 3, ToolTimeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := capability.Manifest(cm, mm, pm, gm)
	if err != nil {
		t.Fatal(err)
	}
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := transport.New(mcpWithSSTBounds(t, transport.Config{Verifier: v, Manifest: func() []capability.Descriptor { return manifest },
		Audit: w, ServerName: "smackerel", ServerVersion: "integration", MaxRequestBytes: 1 << 16}))
	if err != nil {
		t.Fatal(err)
	}

	// A credential holding EVERY toolset name the spec defines, including the two
	// that must not be served, plus the corpus data scope.
	// (memory-write is granted here by direct fixture row: the operator store
	// would refuse it, and the point is that even a granted row serves no tool.)
	_, tok := fx.MintClient(t, mcpProvisioner(pool), "tp0704-"+time.Now().UTC().Format("150405.000000000"),
		mcptest.Local(capability.ToolsetContext, capability.ToolsetMemoryRead, capability.ToolsetPersonContext, capability.ToolsetGraphRead,
			capability.ToolsetHospitalityRead, capability.ToolsetID("memory-write")).WithCorpus())
	rpc := func(method string, params any) []byte {
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
		r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(string(body)))
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		return rec.Body.Bytes()
	}

	var list struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rpc("tools/list", map[string]any{}), &list); err != nil {
		t.Fatal(err)
	}
	var servedTools []string
	for _, x := range list.Result.Tools {
		servedTools = append(servedTools, x.Name)
	}
	sort.Strings(servedTools)

	var sc struct {
		Result struct {
			StructuredContent struct {
				Tools []struct {
					Name      string `json:"name"`
					Toolset   string `json:"toolset"`
					Available bool   `json:"available"`
				} `json:"tools"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rpc("tools/call", map[string]any{"name": "smackerel_server_context", "arguments": map[string]any{}}), &sc); err != nil {
		t.Fatal(err)
	}
	set := map[string]bool{}
	for _, x := range sc.Result.StructuredContent.Tools {
		if x.Available {
			set[x.Toolset] = true
		}
	}
	var servedToolsets []string
	for k := range set {
		servedToolsets = append(servedToolsets, k)
	}
	sort.Strings(servedToolsets)

	if len(servedTools) == 0 || len(servedToolsets) == 0 {
		t.Fatalf("server served nothing (tools=%v toolsets=%v): an empty set would pass a lenient equality", servedTools, servedToolsets)
	}
	if do, so := mcpdocs.Diff(claims.DeliveredTools(), servedTools); len(do)+len(so) != 0 {
		t.Errorf("documented-delivered tools != served tools: documented-only=%v served-only=%v", do, so)
	}
	if !reflect.DeepEqual(claims.DeliveredToolsets(), servedToolsets) {
		t.Errorf("documented-delivered toolsets %v != served toolsets %v", claims.DeliveredToolsets(), servedToolsets)
	}
	for _, ts := range []string{"hospitality-read", "memory-write"} {
		if claims.NotDelivered[ts] == "" {
			t.Errorf("%s is not documented as specified-not-delivered with a reason", ts)
		}
		for _, s := range servedToolsets {
			if s == ts {
				t.Errorf("%s is served although documented as not delivered", ts)
			}
		}
		if _, ok := claims.Delivered[ts]; ok {
			t.Errorf("%s is documented as delivered", ts)
		}
	}
	for _, n := range servedTools {
		if n == "smackerel_guesthost_context" {
			t.Errorf("smackerel_guesthost_context is served although hospitality-read is not delivered")
		}
	}
}
