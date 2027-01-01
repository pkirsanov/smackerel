package capability

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/agent"

	// Registered for their side effects only: these packages register the 7
	// noop_* and 12 constant-success recommendation tools in the general agent
	// registry that the MCP manifest must never be derived from (SCN-109-004).
	_ "github.com/smackerel/smackerel/internal/annotation"
	_ "github.com/smackerel/smackerel/internal/digest"
	_ "github.com/smackerel/smackerel/internal/intelligence"
	_ "github.com/smackerel/smackerel/internal/recommendation/tools"
	_ "github.com/smackerel/smackerel/internal/retrieval/evergreen"
)

type fakeBriefs struct {
	b     Brief
	ok    bool
	err   error
	calls int
}

func (f *fakeBriefs) LatestBrief(context.Context) (Brief, bool, error) {
	f.calls++
	return f.b, f.ok, f.err
}

type fakeTopics struct {
	ts        []Topic
	err       error
	gotLimits []int
}

func (f *fakeTopics) ActiveTopics(_ context.Context, limit int) ([]Topic, error) {
	f.gotLimits = append(f.gotLimits, limit)
	return f.ts, f.err
}

func deps(b BriefSource, t TopicSource) ContextDeps {
	return ContextDeps{Briefs: b, Topics: t, ActiveTopicsLimit: 7, ToolTimeout: 3 * time.Second,
		ServerName: "smackerel", ServerVersion: "v-test"}
}

func byID(t *testing.T, ds []Descriptor, id ToolID) Descriptor {
	t.Helper()
	for _, d := range ds {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("descriptor %s not registered", id)
	return Descriptor{}
}

// TP-02-01 — both domain-service tools reach a real service and return ITS
// data; changing the service output changes the tool output (not a constant);
// all four hints are the literal D5 values, not derived from SideEffectClass.
func TestContextTools_HandlersReachDomainServices_AnnotationsExplicit_TP_02_01(t *testing.T) {
	briefs := &fakeBriefs{ok: true, b: Brief{Date: "2026-12-30", Text: "alpha", WordCount: 1, GeneratedAt: time.Date(2026, 12, 30, 7, 0, 0, 0, time.UTC)}}
	topics := &fakeTopics{ts: []Topic{{Name: "go", LifecycleState: "hot", CaptureCount30d: 4, Momentum: 2.5}}}
	ds, err := ContextManifest(deps(briefs, topics))
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 3 {
		t.Fatalf("context toolset registers %d tools, want 3", len(ds))
	}

	call := func(id ToolID) string {
		t.Helper()
		res, err := byID(t, ds, id).Handler(context.Background(), Invocation{Tool: id})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		b, _ := json.Marshal(res.Content)
		return string(b)
	}
	first := call(ToolDailyBrief)
	if !strings.Contains(first, `"text":"alpha"`) || !strings.Contains(first, `"has_brief":true`) {
		t.Fatalf("daily brief does not carry the service output: %s", first)
	}
	briefs.b.Text = "beta"
	if second := call(ToolDailyBrief); !strings.Contains(second, `"text":"beta"`) || second == first {
		t.Fatalf("daily brief ignored a changed service state (constant?): %s", second)
	}
	if briefs.calls != 2 {
		t.Fatalf("brief service called %d times, want 2", briefs.calls)
	}

	tp := call(ToolActiveTopics)
	if !strings.Contains(tp, `"name":"go"`) || !strings.Contains(tp, `"lifecycle_state":"hot"`) {
		t.Fatalf("active topics do not carry the service output: %s", tp)
	}
	if !reflect.DeepEqual(topics.gotLimits, []int{7}) {
		t.Fatalf("topic service got limits %v, want the configured bound [7]", topics.gotLimits)
	}

	// Annotations: the D5 row for every context tool is readOnly + idempotent,
	// neither destructive nor openWorld. Set literally on the Descriptor.
	want := Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}
	for _, d := range ds {
		if d.Annotations != want {
			t.Errorf("%s annotations = %+v, want the D5 row %+v", d.ID, d.Annotations, want)
		}
		if d.Toolset != ToolsetContext || len(d.RequiredData) != 0 || d.Egress != EgressLocal {
			t.Errorf("%s must be context / no data scope / local-inference, got %s %v %s", d.ID, d.Toolset, d.RequiredData, d.Egress)
		}
		if d.Timeout != 3*time.Second {
			t.Errorf("%s Timeout = %v, want the supplied tool timeout", d.ID, d.Timeout)
		}
	}
	// Adversarial: hints are NOT derived from agent.SideEffectClass. A
	// derivation from "read" cannot say idempotent=true; the source of the
	// descriptors must not reference SideEffectClass at all.
	src, err := os.ReadFile("context.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "SideEffect") {
		t.Fatal("context.go references SideEffectClass; annotations must be explicit literals")
	}
}

func TestContextTools_HonestEmptyAndFailureStates(t *testing.T) {
	briefs := &fakeBriefs{ok: false}
	topics := &fakeTopics{err: errors.New("db down")}
	ds, err := ContextManifest(deps(briefs, topics))
	if err != nil {
		t.Fatal(err)
	}
	res, err := byID(t, ds, ToolDailyBrief).Handler(context.Background(), Invocation{})
	if err != nil {
		t.Fatal(err)
	}
	if out := res.Content.(briefOut); out.HasBrief || out.Text != "" {
		t.Fatalf("no brief must report has_brief=false, got %+v", out)
	}
	_, err = byID(t, ds, ToolActiveTopics).Handler(context.Background(), Invocation{})
	var oe *OutcomeError
	if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeToolError {
		t.Fatalf("a failing service must surface as an OutcomeError(tool-error), got %v", err)
	}
	// Closed input schema: an argument is a schema violation.
	_, err = byID(t, ds, ToolDailyBrief).Handler(context.Background(), Invocation{Arguments: []byte(`{"date":"x"}`)})
	if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeInputSchemaViolation {
		t.Fatalf("extra argument must be input-schema-violation, got %v", err)
	}
	for _, ok := range []string{``, `null`, `{}`, ` { } `} {
		if _, err := byID(t, ds, ToolDailyBrief).Handler(context.Background(), Invocation{Arguments: []byte(ok)}); err != nil {
			t.Errorf("arguments %q must be accepted: %v", ok, err)
		}
	}
}

func TestContextManifest_UnwiredSourceIsNotReadyNotFabricated(t *testing.T) {
	ds, err := ContextManifest(deps(nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []ToolID{ToolDailyBrief, ToolActiveTopics} {
		if r := byID(t, ds, id).Readiness(context.Background()); r.Available || r.Reason == "" {
			t.Errorf("%s with no service must be unavailable with a reason, got %+v", id, r)
		}
	}
	if r := byID(t, ds, ToolServerContext).Readiness(context.Background()); !r.Available {
		t.Errorf("server_context depends on no external service, got %+v", r)
	}
}

func TestContextManifest_NoDefaultsRefusals(t *testing.T) {
	good := deps(nil, nil)
	for name, mut := range map[string]func(*ContextDeps){
		"zero limit":   func(d *ContextDeps) { d.ActiveTopicsLimit = 0 },
		"zero timeout": func(d *ContextDeps) { d.ToolTimeout = 0 },
		"no name":      func(d *ContextDeps) { d.ServerName = "" },
		"no version":   func(d *ContextDeps) { d.ServerVersion = "" },
	} {
		d := good
		mut(&d)
		if _, err := ContextManifest(d); err == nil {
			t.Errorf("%s: manifest built with a missing required setting", name)
		}
	}
}

func TestServerContext_IsPerCredentialStateNotAConstant(t *testing.T) {
	ds, _ := ContextManifest(deps(nil, nil))
	h := byID(t, ds, ToolServerContext).Handler
	run := func(inv Invocation) string {
		res, err := h(context.Background(), inv)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(res.Content)
		return string(b)
	}
	a := run(Invocation{Granted: []ToolsetID{ToolsetContext}, ProtocolVersion: "2025-06-18",
		ToolStatuses: func(context.Context) []ToolStatus {
			return []ToolStatus{{ToolDailyBrief, ToolsetContext, true}}
		}})
	b := run(Invocation{Granted: []ToolsetID{ToolsetMemoryRead, ToolsetContext, "memory-write"}, ProtocolVersion: "2025-11-25",
		ToolStatuses: func(context.Context) []ToolStatus {
			return []ToolStatus{{ToolDailyBrief, ToolsetContext, true}, {"smackerel_recall", ToolsetMemoryRead, false}}
		}})
	if a == b {
		t.Fatal("server_context returned identical output for different credentials: it is a constant")
	}
	for _, want := range []string{`"name":"smackerel"`, `"version":"v-test"`, `"protocol_version":"2025-06-18"`, `"granted_toolsets":["context"]`} {
		if !strings.Contains(a, want) {
			t.Errorf("credential A output lacks %s: %s", want, a)
		}
	}
	// D5 ordinal order, and a toolset that exports no names is not reported.
	if !strings.Contains(b, `"granted_toolsets":["context","memory-read"]`) || strings.Contains(b, "memory-write") {
		t.Errorf("credential B toolsets not in D5 order / leaked a non-exporting toolset: %s", b)
	}
	if !strings.Contains(b, `"available":false`) {
		t.Errorf("per-tool readiness not carried: %s", b)
	}
	// Byte-identical for the same inputs.
	if a2 := run(Invocation{Granted: []ToolsetID{ToolsetContext}, ProtocolVersion: "2025-06-18",
		ToolStatuses: func(context.Context) []ToolStatus {
			return []ToolStatus{{ToolDailyBrief, ToolsetContext, true}}
		}}); a2 != a {
		t.Fatal("server_context is not deterministic for identical inputs")
	}
	if _, err := h(context.Background(), Invocation{}); err == nil {
		t.Fatal("server_context without a per-request status resolver must fail, not fabricate")
	}
}

// TP-02-03 — registry isolation (SCN-109-004): set-difference against the
// real general agent registry, plus a source scan that nothing in this
// package derives the manifest from it.
func TestManifest_IsolatedFromGeneralAgentRegistry_TP_02_03(t *testing.T) {
	var noop, rec []string
	for _, tl := range agent.All() {
		switch {
		case strings.HasPrefix(tl.Name, "noop_"):
			noop = append(noop, tl.Name)
		case strings.HasPrefix(tl.Name, "recommendation_"):
			rec = append(rec, tl.Name)
		}
	}
	if len(noop) != 7 || len(rec) != 12 {
		t.Fatalf("registry fixture drifted: %d noop_* (want 7) and %d recommendation_* (want 12); the 19 non-capabilities are not all registered, so this test would pass vacuously", len(noop), len(rec))
	}
	ds, err := ContextManifest(deps(&fakeBriefs{}, &fakeTopics{}))
	if err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{}
	for _, d := range ds {
		served[string(d.ID)] = true
	}
	for _, n := range append(append([]string{}, noop...), rec...) {
		if served[n] {
			t.Errorf("non-capability %q is served over MCP", n)
		}
	}
	// No manifest name is an agent-registry name at all.
	for _, tl := range agent.All() {
		if served[tl.Name] {
			t.Errorf("manifest name %q is also a general-registry tool: possible derivation from agent.All()", tl.Name)
		}
	}
	// No file in this package consumes the registry (agent.Outcome is a
	// result type and is allowed; the registry accessors are not).
	banned := map[string]bool{"All": true, "Has": true, "Lookup": true, "RegisterTool": true, "ByName": true, "Get": true}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "agent" && banned[sel.Sel.Name] {
					t.Errorf("%s uses agent.%s: the MCP manifest must not touch the general registry", f, sel.Sel.Name)
				}
			}
			return true
		})
	}
}

// TP-02-07 — two-way set equality with the D5 inventory (for the context
// toolset's rows), T1, and T2 row order; plus the adversarial refusal of a
// well-formed name absent from the inventory.
func TestContextTools_WireNamesMatchInventory_TP_02_07(t *testing.T) {
	ds, err := ContextManifest(deps(&fakeBriefs{}, &fakeTopics{}))
	if err != nil {
		t.Fatal(err)
	}
	// The context rows of the inventory are exactly the three tools, in order.
	var inv []ToolID
	for _, n := range Inventory {
		switch n {
		case ToolActiveTopics, ToolDailyBrief, ToolServerContext:
			inv = append(inv, n)
		}
	}
	got := make([]ToolID, 0, len(ds))
	seen := map[ToolID]bool{}
	for _, d := range ds {
		got = append(got, d.ID)
		if seen[d.ID] {
			t.Errorf("duplicate %s", d.ID)
		}
		seen[d.ID] = true
		if !nameRule.MatchString(string(d.ID)) {
			t.Errorf("%q violates T1", d.ID)
		}
	}
	if !reflect.DeepEqual(got, inv) {
		t.Fatalf("manifest %v != inventory context rows %v (set equality and row order, T2)", got, inv)
	}
	// Inventory prefix order: the context rows are the first three rows.
	if !reflect.DeepEqual(Inventory[:3], got) {
		t.Fatalf("manifest order %v != first inventory rows %v", got, Inventory[:3])
	}

	// Adversarial: a well-formed, developer-registered name that the
	// inventory does not carry is refused at registration.
	rogue := okDesc("smackerel_rogue_tool", ToolsetContext)
	err = Validate(append(append([]Descriptor{}, ds...), rogue))
	if err == nil || !strings.Contains(err.Error(), "absent from the D5") {
		t.Fatalf("a name outside the D5 inventory was accepted: %v", err)
	}
	// Out-of-order registration is refused (T2).
	if err := Validate([]Descriptor{ds[1], ds[0]}); err == nil {
		t.Fatal("rows out of D5 T2 order were accepted")
	}
}
