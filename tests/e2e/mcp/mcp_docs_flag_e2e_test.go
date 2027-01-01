//go:build e2e

// Spec 109 SCOPE-07 — TP-07-05 and TP-07-06 against the LIVE disposable stack.
//
// TP-07-05 (the flag gates the /mcp surface per train). The live stack boots
// with mcp.knowledge_server resolved true (the same value config/feature-flags
// .next.yaml carries), so /mcp is mounted and initialize succeeds. The other
// half, a build resolved from the `mvp` bundle (false) mounts nothing, cannot
// be shown on this one running stack; it is proven against the real resolver and
// the real mount by cmd/core TestMCPFlagBundles_GateTheMountPerTrain_TP_07_05
// (unit lane). This test ties the two together: it reads both bundles and fails
// unless the live stack's state equals the `next` bundle's value and differs from
// the `mvp` bundle's.
//
// TP-07-06 (regression). The toolsets and tools docs/API.md documents as
// delivered must equal, by two-way set equality, what the live server serves for
// a credential granted every toolset name; hospitality-read and memory-write
// must be documented as specified-not-delivered and appear in neither served
// set. Fails if documentation drifts ahead of what the server serves.
package mcp_e2e

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/smackerel/smackerel/internal/docs/mcpdocs"
)

func repoFile(t *testing.T, rel string) []byte {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "..", "..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("%s is not readable from the test binary: %v", rel, err)
	}
	return b
}

func bundleFlag(t *testing.T, train string) string {
	t.Helper()
	var b struct {
		Flags map[string]yaml.Node `yaml:"flags"`
	}
	if err := yaml.Unmarshal(repoFile(t, "config/feature-flags."+train+".yaml"), &b); err != nil {
		t.Fatal(err)
	}
	n, ok := b.Flags["mcpKnowledgeServer"]
	if !ok {
		t.Fatalf("train %s bundle does not declare mcpKnowledgeServer (no default is permitted)", train)
	}
	return n.Value
}

func TestE2E_MCP_FlagGatesTheLiveSurfacePerTrain_TP_07_05(t *testing.T) {
	l := newLive(t)
	next, mvp := bundleFlag(t, "next"), bundleFlag(t, "mvp")
	if next != "true" || mvp != "false" {
		t.Fatalf("bundles: next=%s mvp=%s, want true/false", next, mvp)
	}
	liveFlag := env(t, "SMACKEREL_MCP_KNOWLEDGE_SERVER") // required, no default: env() fails when unset
	if liveFlag != next || liveFlag == mvp {
		t.Fatalf("the live stack runs with %s but the next bundle says %s and mvp says %s", liveFlag, next, mvp)
	}
	tok := l.mint(t, "e2e-tp0705", l.audience, "mcp:context")
	r := l.do(t, http.MethodPost, tok, rpc(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}`))
	if r.status != http.StatusOK || !strings.Contains(string(r.body), `"serverInfo"`) {
		t.Fatalf("flag ON (next): /mcp initialize = %d %s, want 200 with serverInfo", r.status, r.body)
	}
}

func TestE2E_MCP_DocumentedDeliveredEqualsServed_TP_07_06(t *testing.T) {
	l := newLive(t)
	claims, err := mcpdocs.Parse(string(repoFile(t, "docs/API.md")))
	if err != nil {
		t.Fatal(err)
	}
	tok := l.mint(t, "e2e-tp0706", l.audience,
		"mcp:context", "mcp:memory-read", "mcp:person-context", "mcp:graph-read", "mcp:hospitality-read", "mcp:memory-write", "mcp:data-corpus")

	var list struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	r := l.do(t, http.MethodPost, tok, rpc(1, "tools/list", ""))
	if r.status != http.StatusOK || json.Unmarshal(r.body, &list) != nil {
		t.Fatalf("tools/list = %d %s", r.status, r.body)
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
					Toolset   string `json:"toolset"`
					Available bool   `json:"available"`
				} `json:"tools"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	r = l.do(t, http.MethodPost, tok, rpc(2, "tools/call", `{"name":"smackerel_server_context","arguments":{}}`))
	if r.status != http.StatusOK || json.Unmarshal(r.body, &sc) != nil {
		t.Fatalf("smackerel_server_context = %d %s", r.status, r.body)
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
		t.Fatalf("live server served nothing (tools=%v toolsets=%v)", servedTools, servedToolsets)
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
	}
	for _, n := range servedTools {
		if n == "smackerel_guesthost_context" {
			t.Errorf("smackerel_guesthost_context is served although hospitality-read is not delivered")
		}
	}

	// Per-train gating stays protected: bundle values are the documented ones.
	if bundleFlag(t, "next") != "true" || bundleFlag(t, "mvp") != "false" {
		t.Errorf("flag bundles drifted: next=%s mvp=%s", bundleFlag(t, "next"), bundleFlag(t, "mvp"))
	}
}
