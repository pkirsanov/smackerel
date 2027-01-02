package transport

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

type spyMemory struct {
	recalls int
	last    capability.MemoryQuery
	res     capability.MemoryResult
	err     error
}

func (s *spyMemory) Recall(_ context.Context, q capability.MemoryQuery) (capability.MemoryResult, error) {
	s.recalls++
	s.last = q
	return s.res, s.err
}

func (s *spyMemory) GetArtifact(context.Context, string, routing.SourceFilter) (capability.MemoryResult, error) {
	s.recalls++
	return s.res, s.err
}

func memHarness(t *testing.T, sm *spyMemory) *harness {
	t.Helper()
	return newHarness(t, func(*harness) []capability.Descriptor {
		ds, err := capability.MemoryManifest(capability.MemoryDeps{Memory: sm, RecallLimit: 5, QueryMaxChars: 64, ToolTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		return ds
	})
}

func oneArt(id string, topicID string) projection.Artifact {
	var tps []projection.Topic
	if topicID != "" {
		tps = append(tps, projection.Topic{ID: topicID, Name: "Not In The URI"})
	}
	return projection.FromRetrieved(projection.Record{ArtifactID: id, Kind: "note", Title: "Alice Example alice@example.com", Topics: tps},
		routing.RetrievedSource{Kind: routing.SourceVagueRecallSet},
		routing.StrategySelection{Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonDefaultVagueRecall})
}

const recallCall = `{"name":"smackerel_recall","arguments":{"query":"phishing"}}`

// SCN-109-005 / TP-03-05 at the transport layer — gate 4 precedes dispatch: a
// declared-remote client with no grant gets the envelope, a denial ledger row,
// and the domain service is never entered (zero retrievals, not a post-filter).
// The metric movement is asserted against the real writer in the integration lane.
func TestMemoryRecall_RemoteWithoutGrant_ZeroDispatches(t *testing.T) {
	sm := &spyMemory{res: capability.MemoryResult{Artifacts: []projection.Artifact{oneArt("a1", "")}}}
	h := memHarness(t, sm)
	tok := h.mint(t, "remote-1", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus().Remote())
	w, out := h.post(t, tok, rpc(1, "tools/call", recallCall))
	res := out["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] != true || !strings.HasPrefix(text, "observed:") || !strings.Contains(text, "remote-inference") {
		t.Fatalf("not the egress envelope: %s", w.Body.String())
	}
	if sm.recalls != 0 {
		t.Fatalf("the corpus was read %d times for a denied egress class", sm.recalls)
	}
	if strings.Contains(w.Body.String(), "a1") || strings.Contains(w.Body.String(), "results") {
		t.Fatalf("a projection leaked into the denial: %s", w.Body.String())
	}
	if r := h.audit.rows[0]; r.Outcome != refusal.UnauthorizedEgressClass || r.DenialReason != refusal.UnauthorizedEgressClass || r.EgressClass != capability.EgressRemote {
		t.Fatalf("row = %+v", r)
	}
}

// SCN-109-006 — with the grant, the projection returns and EXACTLY one
// remote-egress ledger row is written; the counter moves by the same count.
func TestMemoryRecall_RemoteWithGrant_OneAuditedRowAndCounter(t *testing.T) {
	sm := &spyMemory{res: capability.MemoryResult{Artifacts: []projection.Artifact{oneArt("a1", "")}}}
	h := memHarness(t, sm)
	tok := h.mint(t, "remote-2", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus().Remote().Granted())
	_, out := h.post(t, tok, rpc(1, "tools/call", recallCall))
	if out["result"].(map[string]any)["isError"] != false || sm.recalls != 1 {
		t.Fatalf("granted remote call: %v recalls=%d", out, sm.recalls)
	}
	if len(h.audit.rows) != 1 || h.audit.rows[0].EgressClass != capability.EgressRemote || h.audit.rows[0].Outcome != refusal.Authorized {
		t.Fatalf("rows = %+v", h.audit.rows)
	}
}

// TP-03-03 shape at the transport layer — a client without the corpus data
// scope is byte-identical to a nonexistent tool, and the corpus is not read.
func TestMemoryRecall_CorpusScopeDenialIsByteIdenticalToNonexistent(t *testing.T) {
	sm := &spyMemory{}
	h := memHarness(t, sm)
	noCorpus := h.mint(t, "no-corpus", mcptest.Local(capability.ToolsetMemoryRead))
	_, a := h.post(t, noCorpus, rpc(7, "tools/call", recallCall))
	wa, _ := h.post(t, noCorpus, rpc(7, "tools/call", recallCall))
	wb, _ := h.post(t, noCorpus, rpc(7, "tools/call", `{"name":"totally.nonexistent","arguments":{"query":"phishing"}}`))
	if wa.Body.String() != wb.Body.String() {
		t.Fatalf("corpus denial differs from nonexistent (existence oracle):\n%s\n%s", wa.Body.String(), wb.Body.String())
	}
	if a["error"].(map[string]any)["code"] != float64(-32601) || sm.recalls != 0 {
		t.Fatalf("not a bare method-not-found: %v recalls=%d", a, sm.recalls)
	}
	for _, r := range h.audit.rows {
		if r.Outcome != refusal.UnauthorizedToolset || r.DenialReason != refusal.UnauthorizedToolset {
			t.Fatalf("ledger row %+v", r)
		}
	}
	// And the tool is not even discoverable.
	w, _ := h.post(t, noCorpus, rpc(8, "tools/list", ""))
	if strings.Contains(w.Body.String(), "smackerel_recall") {
		t.Fatalf("recall listed without the corpus scope: %s", w.Body.String())
	}
}

// R-109-RES1/RES3 + §9B.2 — resource_link entries ride beside the payload,
// every URI is one of the five templates and carries no PII; initialize
// advertises no resources capability and resources/list is unserved.
func TestMemoryRecall_ResourceLinksAndNoEnumeration(t *testing.T) {
	sm := &spyMemory{res: capability.MemoryResult{Artifacts: []projection.Artifact{oneArt("art-1", "top-1"), oneArt("a2", "")}}}
	h := memHarness(t, sm)
	tok := h.mint(t, "c1", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	w, out := h.post(t, tok, rpc(1, "tools/call", recallCall))
	content := out["result"].(map[string]any)["content"].([]any)
	var links []string
	for _, c := range content {
		m := c.(map[string]any)
		if m["type"] == "resource_link" {
			links = append(links, m["uri"].(string))
			if m["text"] != nil {
				t.Errorf("a resource_link must not carry a body: %v", m)
			}
		}
	}
	if strings.Join(links, ",") != "smackerel://artifact/art-1,smackerel://topic/top-1,smackerel://artifact/a2" {
		t.Fatalf("links = %v\n%s", links, w.Body.String())
	}
	for _, l := range links {
		if !projection.MatchesTemplate(l) || strings.ContainsAny(l, "@ ") || strings.Contains(l, "Alice") {
			t.Errorf("URI %q is outside the templates or carries PII", l)
		}
	}
	// No enumeration.
	_, init := h.post(t, tok, rpc(2, "initialize", `{"protocolVersion":"2025-06-18"}`))
	caps := init["result"].(map[string]any)["capabilities"].(map[string]any)
	if _, has := caps["resources"]; has || len(caps) != 1 {
		t.Fatalf("initialize advertises %v; only tools is permitted", caps)
	}
	for _, m := range []string{"resources/list", "resources/read", "resources/templates/list", "resources/subscribe"} {
		_, o := h.post(t, tok, rpc(3, m, ""))
		if e, ok := o["error"].(map[string]any); !ok || e["code"] != float64(-32601) {
			t.Errorf("%s served: %v", m, o)
		}
	}
}

// R-109-UX17/UX20 — a fallback is a success; a genuine error is isError=true
// with the envelope, and is NOT rendered as an empty result set.
func TestMemoryRecall_FallbackIsSuccess_ErrorIsNotEmpty(t *testing.T) {
	sm := &spyMemory{res: capability.MemoryResult{Provenance: capability.Provenance{RetrievalFellBack: true, RetrievalReason: "no_specialized_strategy", TraceToken: "strategy_fallback"},
		Artifacts: []projection.Artifact{oneArt("a1", "")}}}
	h := memHarness(t, sm)
	tok := h.mint(t, "c2", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	_, out := h.post(t, tok, rpc(1, "tools/call", recallCall))
	if out["result"].(map[string]any)["isError"] != false {
		t.Fatalf("fallback rendered as an error: %v", out)
	}
	if r := h.audit.rows[0]; r.Outcome != refusal.DegradedFallback || r.TraceToken != "strategy_fallback" {
		t.Fatalf("row = %+v", r)
	}

	sm.err = errors.New("provider down")
	w, out := h.post(t, tok, rpc(2, "tools/call", recallCall))
	res := out["result"].(map[string]any)
	if res["isError"] != true || res["structuredContent"] != nil || strings.Contains(w.Body.String(), `"results"`) || strings.Contains(strings.ToLower(w.Body.String()), "no results") {
		t.Fatalf("an error was rendered as an empty/successful result: %s", w.Body.String())
	}
	if r := h.audit.rows[1]; r.Outcome != refusal.ExecutionFailed {
		t.Fatalf("row = %+v", r)
	}
}

// F-109-006 — the source predicate comes only from THIS request's credential.
func TestMemoryRecall_SourcePredicateComesFromTheCredential(t *testing.T) {
	sm := &spyMemory{}
	h := memHarness(t, sm)
	tok := h.mint(t, "c3", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus().OnlySources("gmail"))
	h.post(t, tok, rpc(1, "tools/call", recallCall))
	if !sm.last.Sources.Restrict || len(sm.last.Sources.Allowed) != 1 || sm.last.Sources.Allowed[0] != "gmail" {
		t.Fatalf("predicate = %+v", sm.last.Sources)
	}
	open := h.mint(t, "c4", mcptest.Local(capability.ToolsetMemoryRead).WithCorpus())
	h.post(t, open, rpc(2, "tools/call", recallCall))
	if sm.last.Sources.Restrict {
		t.Fatalf("a credential without source claims must not be restricted: %+v", sm.last.Sources)
	}
}
