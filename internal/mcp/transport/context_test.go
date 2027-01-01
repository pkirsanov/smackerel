package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
)

type stubBriefs struct{ text string }

func (s stubBriefs) LatestBrief(context.Context) (capability.Brief, bool, error) {
	return capability.Brief{Date: "2026-12-30", Text: s.text, WordCount: 2, GeneratedAt: time.Date(2026, 12, 30, 7, 0, 0, 0, time.UTC)}, true, nil
}

type stubTopics struct{}

func (stubTopics) ActiveTopics(_ context.Context, limit int) ([]capability.Topic, error) {
	return []capability.Topic{{Name: "go", LifecycleState: "hot", CaptureCount30d: 3, Momentum: 1.5}}, nil
}

func contextHarness(t *testing.T, briefs capability.BriefSource) *harness {
	t.Helper()
	return newHarness(t, func(*harness) []capability.Descriptor {
		ds, err := capability.ContextManifest(capability.ContextDeps{
			Briefs: briefs, Topics: stubTopics{}, ActiveTopicsLimit: 5, ToolTimeout: time.Second,
			ServerName: "smackerel", ServerVersion: "test",
		})
		if err != nil {
			t.Fatal(err)
		}
		// A granted-elsewhere tool so a context-only credential must NOT see it.
		return append(ds, tool(nil, "smackerel_recall", capability.ToolsetMemoryRead, capability.EgressLocal, true,
			func(context.Context, capability.Invocation) (capability.Result, error) {
				return capability.Result{Content: map[string]string{"r": "x"}}, nil
			}))
	})
}

func rawPost(h *harness, token, body string, hdr map[string]string) []byte {
	r := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.srv.ServeHTTP(w, r)
	return w.Body.Bytes()
}

// SCN-109-003 (scope-02 slice) over the real transport and the real context
// manifest: client A (context only) sees exactly the three context tools in D5
// row order; the list is byte-identical across distinct servers ("connections")
// built independently; and memory-read tools are absent.
func TestToolsList_ContextOnlyCredential_ByteIdenticalAcrossConnections(t *testing.T) {
	var first []byte
	for i := 0; i < 5; i++ {
		h := contextHarness(t, stubBriefs{"x"}) // a fresh server per iteration
		tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
		got := rawPost(h, tok, rpc(1, "tools/list", ""), nil)
		if first == nil {
			first = got
			var out struct {
				Result struct {
					Tools []struct{ Name string } `json:"tools"`
				} `json:"result"`
			}
			if err := json.Unmarshal(got, &out); err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, tl := range out.Result.Tools {
				names = append(names, tl.Name)
			}
			want := "smackerel_active_topics,smackerel_daily_brief,smackerel_server_context"
			if strings.Join(names, ",") != want {
				t.Fatalf("client A sees %v, want %s", names, want)
			}
			continue
		}
		if string(got) != string(first) {
			t.Fatalf("tools/list differs between connections:\n%s\n%s", first, got)
		}
	}
}

// R-109-UX12 over the real transport: an ungranted-but-registered name and a
// never-existed name are byte-identical (the response carries the request id,
// so both use id 7).
func TestToolsCall_UngrantedAndNonexistentAreByteIdentical(t *testing.T) {
	h := contextHarness(t, stubBriefs{"x"})
	tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	a := rawPost(h, tok, rpc(7, "tools/call", `{"name":"smackerel_recall","arguments":{}}`), nil)
	b := rawPost(h, tok, rpc(7, "tools/call", `{"name":"totally.nonexistent","arguments":{}}`), nil)
	if string(a) != string(b) || !strings.Contains(string(a), "-32601") {
		t.Fatalf("ungranted vs nonexistent differ or are not method-not-found:\n%s\n%s", a, b)
	}
}

func TestToolsCall_DailyBrief_ServiceOutputAndOneLedgerRow(t *testing.T) {
	h := contextHarness(t, stubBriefs{"hello brief"})
	tok := h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext))
	out := rawPost(h, tok, rpc(1, "tools/call", `{"name":"smackerel_daily_brief","arguments":{}}`), nil)
	if !strings.Contains(string(out), "hello brief") || strings.Contains(string(out), `"isError":true`) {
		t.Fatalf("brief result: %s", out)
	}
	if len(h.audit.rows) != 1 || h.audit.rows[0].Tool != "smackerel_daily_brief" || h.audit.rows[0].ClientID != "client-a" {
		t.Fatalf("ledger rows = %+v, want exactly one for the call", h.audit.rows)
	}
}

// smackerel_server_context is a pure function of the presented credential:
// two credentials on the same server get different answers, and the protocol
// version is the one THIS request states.
func TestToolsCall_ServerContext_VariesWithCredentialAndRequest(t *testing.T) {
	h := contextHarness(t, stubBriefs{"x"})
	call := func(tok string, hdr map[string]string) string {
		return string(rawPost(h, tok, rpc(1, "tools/call", `{"name":"smackerel_server_context","arguments":{}}`), hdr))
	}
	a := call(h.mint(t, "client-a", mcptest.Local(capability.ToolsetContext)), map[string]string{"MCP-Protocol-Version": "2025-06-18"})
	b := call(h.mint(t, "client-b", mcptest.Local(capability.ToolsetContext, capability.ToolsetMemoryRead).WithCorpus()), nil)
	if a == b {
		t.Fatal("two different credentials got identical server_context output")
	}
	if !strings.Contains(a, `protocol_version\":\"2025-06-18`) || strings.Contains(a, "smackerel_recall") {
		t.Fatalf("A: wrong version or leaked an ungranted tool: %s", a)
	}
	if !strings.Contains(b, `smackerel_recall`) || !strings.Contains(b, `protocol_version\":\"2025-03-26`) {
		t.Fatalf("B: memory-read tool or legacy default version missing: %s", b)
	}
}
