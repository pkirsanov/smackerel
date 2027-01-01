package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

type spyGraph struct {
	calls int
	n     projection.GraphNeighbors
}

func (s *spyGraph) Neighbors(context.Context, capability.NeighborQuery) (projection.GraphNeighbors, bool, error) {
	s.calls++
	return s.n, true, nil
}

func (s *spyGraph) Topic(context.Context, capability.TopicQuery) (projection.GraphTopic, bool, error) {
	s.calls++
	return projection.GraphTopic{TopicID: "t_1", Name: "Go", LifecycleState: "hot"}, true, nil
}

func graphHarness(t *testing.T, src capability.GraphSource) *harness {
	t.Helper()
	return newHarness(t, func(*harness) []capability.Descriptor {
		ds, err := capability.GraphManifest(capability.GraphDeps{Graph: src, GraphLimit: 5, ToolTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		return ds
	})
}

const neighborsCall = `{"name":"smackerel_graph_neighbors","arguments":{"node_type":"topic","node_id":"t_1"}}`

func postWithHeader(h *harness, token, body string) (*httptest.ResponseRecorder, []byte) {
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	return w, w.Body.Bytes()
}

// TP-05-02 over the real transport — gate-2 and gate-3 denials carry NO
// WWW-Authenticate header and NO envelope (method-not-found bytes identical to
// a never-existing name); the service is never entered.
func TestGraphGate2AndGate3DenialsCarryNoChallenge_TP_05_02(t *testing.T) {
	sp := &spyGraph{}
	h := graphHarness(t, sp)
	tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	wa, a := postWithHeader(h, tok, rpc(7, "tools/call", neighborsCall))
	wb, b := postWithHeader(h, tok, rpc(7, "tools/call", `{"name":"totally.nonexistent","arguments":{"node_type":"topic","node_id":"t_1"}}`))
	if string(a) != string(b) || !strings.Contains(string(a), "-32601") {
		t.Fatalf("gate-2 denial vs nonexistent differ or are not method-not-found:\n%s\n%s", a, b)
	}
	for _, w := range []*httptest.ResponseRecorder{wa, wb} {
		if v := w.Header().Get("WWW-Authenticate"); v != "" {
			t.Fatalf("gate-2 denial carries a challenge %q", v)
		}
	}
	if strings.Contains(string(a), "observed:") || strings.Contains(string(a), "scope") {
		t.Fatalf("gate-2 denial carries an envelope or scope name: %s", a)
	}
	if sp.calls != 0 {
		t.Fatalf("graph service entered %d times for an ungranted client", sp.calls)
	}

	// Gate 3: granted but the graph service is not wired (not ready).
	nr := graphHarness(t, nil)
	gtok := nr.mint(t, "client-g", mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead))
	w3, c := postWithHeader(nr, gtok, rpc(8, "tools/call", neighborsCall))
	if !strings.Contains(string(c), "-32601") || w3.Header().Get("WWW-Authenticate") != "" || strings.Contains(string(c), "observed:") {
		t.Fatalf("gate-3 denial: header=%q body=%s", w3.Header().Get("WWW-Authenticate"), c)
	}
	if len(h.audit.rows) != 2 || h.audit.rows[0].Outcome != refusal.UnauthorizedToolset {
		t.Fatalf("gate-2 ledger rows = %+v", h.audit.rows)
	}
	if len(nr.audit.rows) != 1 || nr.audit.rows[0].Outcome != refusal.CapabilityUnavailable {
		t.Fatalf("gate-3 ledger rows = %+v", nr.audit.rows)
	}
}

// TP-05-02 / SCN-109-010 over the real transport — a gate-4 denial on a graph
// tool the credential legitimately holds carries the step-up challenge naming
// exactly one scope, and the rest of the response names no registered scope.
func TestGraphGate4DenialCarriesOneScopeChallenge_TP_05_02(t *testing.T) {
	sp := &spyGraph{}
	h := graphHarness(t, sp)
	tok := h.mint(t, "client-r", mcptest.Local(capability.ToolsetContext, capability.ToolsetGraphRead).Remote())
	w, body := postWithHeader(h, tok, rpc(1, "tools/call", neighborsCall))
	ch := w.Header().Get("WWW-Authenticate")
	if n := strings.Count(ch, `scope="`); n != 1 || !strings.Contains(ch, authz.ScopeEgressRemoteGrant) || !strings.Contains(ch, "insufficient_scope") {
		t.Fatalf("challenge = %q, want exactly one scope %s", ch, authz.ScopeEgressRemoteGrant)
	}
	whole := ch + string(body)
	for _, other := range []string{"memory-read", "person-context", "hospitality-read", "corpus", "graph-read"} {
		if strings.Contains(whole, other) {
			t.Fatalf("response leaks scope name %q: %s", other, whole)
		}
	}
	if !strings.Contains(string(body), `"isError":true`) || !strings.Contains(string(body), "observed:") {
		t.Fatalf("gate-4 denial lost its envelope: %s", body)
	}
	if sp.calls != 0 {
		t.Fatal("the graph service ran for a denied egress class")
	}
	if len(h.audit.rows) != 1 || h.audit.rows[0].Outcome != refusal.UnauthorizedEgressClass {
		t.Fatalf("ledger = %+v", h.audit.rows)
	}
	// Granted remote: served, no challenge.
	h.reg.Update("client-r", func(s *mcptest.ClientSpec) { s.RemoteGranted = true })
	gt := tok
	w2, out := postWithHeader(h, gt, rpc(2, "tools/call", neighborsCall))
	if w2.Header().Get("WWW-Authenticate") != "" || strings.Contains(string(out), `"isError":true`) || sp.calls != 1 {
		t.Fatalf("granted remote call: header=%q calls=%d body=%s", w2.Header().Get("WWW-Authenticate"), sp.calls, out)
	}
}

// SCN-109-004 slice — a granted client sees both tools and gets service output
// with lifecycle_state, a resource_link and one authorized row.
func TestGraphGrantedReturnsServiceOutput(t *testing.T) {
	sp := &spyGraph{n: projection.GraphNeighbors{
		Node:      projection.GraphNode{NodeType: "topic", NodeID: "t_1", Label: "Go", LifecycleState: "active"},
		Neighbors: []projection.GraphNeighbor{{Direction: "in", EdgeType: "BELONGS_TO", Weight: 1, Node: projection.GraphNode{NodeType: "artifact", NodeID: "a_1", LifecycleState: "processed"}}},
	}}
	h := graphHarness(t, sp)
	tok := h.mint(t, "client-g", mcptest.Local(capability.ToolsetGraphRead))
	list := string(rawPost(h, tok, rpc(1, "tools/list", ""), nil))
	if !strings.Contains(list, "smackerel_graph_neighbors") || !strings.Contains(list, "smackerel_graph_topic") {
		t.Fatalf("granted client does not see both tools: %s", list)
	}
	if list != string(rawPost(h, tok, rpc(1, "tools/list", ""), nil)) {
		t.Fatal("tools/list is not byte-identical across repeated calls")
	}
	out := string(rawPost(h, tok, rpc(3, "tools/call", neighborsCall), nil))
	if !strings.Contains(out, `"lifecycle_state":"active"`) || !strings.Contains(out, "smackerel://topic/t_1") || strings.Contains(out, "content_raw") || strings.Contains(out, `"isError":true`) {
		t.Fatalf("graph result: %s", out)
	}
	if sp.calls != 1 || len(h.audit.rows) != 1 || h.audit.rows[0].Outcome != refusal.Authorized || h.audit.rows[0].Tool != "smackerel_graph_neighbors" {
		t.Fatalf("calls=%d rows=%+v", sp.calls, h.audit.rows)
	}
}
