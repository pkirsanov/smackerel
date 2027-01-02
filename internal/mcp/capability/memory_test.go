package capability

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
)

type fakeMemory struct {
	recallQ   MemoryQuery
	recallN   int
	getID     string
	getSrc    routing.SourceFilter
	recallRes MemoryResult
	getRes    MemoryResult
	err       error
}

func (f *fakeMemory) Recall(_ context.Context, q MemoryQuery) (MemoryResult, error) {
	f.recallN++
	f.recallQ = q
	return f.recallRes, f.err
}

func (f *fakeMemory) GetArtifact(_ context.Context, id string, s routing.SourceFilter) (MemoryResult, error) {
	f.getID, f.getSrc = id, s
	return f.getRes, f.err
}

func memDesc(t *testing.T, m MemorySource) map[ToolID]Descriptor {
	t.Helper()
	ds, err := MemoryManifest(MemoryDeps{Memory: m, RecallLimit: 5, QueryMaxChars: 64, ToolTimeout: time.Second})
	if err != nil {
		t.Fatalf("MemoryManifest: %v", err)
	}
	out := map[ToolID]Descriptor{}
	for _, d := range ds {
		out[d.ID] = d
	}
	return out
}

func art(id string, topics ...projection.Topic) projection.Artifact {
	return projection.FromRetrieved(projection.Record{ArtifactID: id, Kind: "note", Title: "t", Topics: topics},
		routing.RetrievedSource{Kind: routing.SourceVagueRecallSet},
		routing.StrategySelection{Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonDefaultVagueRecall})
}

func TestMemoryManifest_D5RowsRequireCorpusAndCarryProvenance(t *testing.T) {
	ds, err := MemoryManifest(MemoryDeps{Memory: &fakeMemory{}, RecallLimit: 5, QueryMaxChars: 64, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 2 || ds[0].ID != "smackerel_get_artifact" || ds[1].ID != "smackerel_recall" {
		t.Fatalf("D5 inventory order/names: %v", ds)
	}
	for _, d := range ds {
		if d.Toolset != ToolsetMemoryRead || len(d.RequiredData) != 1 || d.RequiredData[0] != DataScopeCorpus ||
			d.Provenance != ProvenanceRequired || !d.Annotations.ReadOnly || d.Annotations.Idempotent || d.Annotations.Destructive || d.Annotations.OpenWorld {
			t.Errorf("%s descriptor drifted from the D5 row: %+v", d.ID, d)
		}
	}
	if _, err := MemoryManifest(MemoryDeps{RecallLimit: 0, ToolTimeout: time.Second}); err == nil {
		t.Error("RecallLimit 0 accepted (no default bound)")
	}
	if _, err := MemoryManifest(MemoryDeps{RecallLimit: 1}); err == nil {
		t.Error("zero tool timeout accepted")
	}
	// nil source: registered honestly not-ready, never a fabricating handler.
	nilDs, _ := MemoryManifest(MemoryDeps{RecallLimit: 1, QueryMaxChars: 64, ToolTimeout: time.Second})
	if r := nilDs[1].Readiness(context.Background()); r.Available || r.Reason == "" {
		t.Errorf("nil source readiness = %+v", r)
	}
}

func TestManifest_MergesContextAndMemoryInD5Order(t *testing.T) {
	cm, err := ContextManifest(ContextDeps{ActiveTopicsLimit: 1, ToolTimeout: time.Second, ServerName: "s", ServerVersion: "v"})
	if err != nil {
		t.Fatal(err)
	}
	mm, _ := MemoryManifest(MemoryDeps{Memory: &fakeMemory{}, RecallLimit: 1, QueryMaxChars: 64, ToolTimeout: time.Second})
	// Passed in the WRONG order on purpose.
	all, err := Manifest(mm, cm)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, d := range all {
		names = append(names, string(d.ID))
	}
	want := "smackerel_active_topics,smackerel_daily_brief,smackerel_server_context,smackerel_get_artifact,smackerel_recall"
	if strings.Join(names, ",") != want {
		t.Fatalf("order = %v", names)
	}
}

func TestRecall_InputSchemaViolationsAreInvalidParams(t *testing.T) {
	fm := &fakeMemory{}
	h := memDesc(t, fm)[ToolRecall].Handler
	for name, args := range map[string]string{
		"empty":           ``,
		"not object":      `[]`,
		"missing query":   `{}`,
		"blank query":     `{"query":"  "}`,
		"unknown field":   `{"query":"x","content_raw":true}`,
		"limit zero":      `{"query":"x","limit":0}`,
		"limit too large": `{"query":"x","limit":6}`,
		"bad shape":       `{"query":"x","retrieval_shape":"everything"}`,
		"trailing data":   `{"query":"x"}{"query":"y"}`,
	} {
		_, err := h(context.Background(), Invocation{Arguments: []byte(args)})
		var oe *OutcomeError
		if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeInputSchemaViolation {
			t.Errorf("%s: err = %v, want input-schema-violation", name, err)
		}
	}
	if fm.recallN != 0 {
		t.Fatalf("the domain service ran %d times for invalid input", fm.recallN)
	}
}

func TestRecall_PassesValidatedQueryBoundAndPredicate(t *testing.T) {
	fm := &fakeMemory{recallRes: MemoryResult{Provenance: Provenance{SourceKind: "vague_recall_set", RetrievalStrategy: "vague_recall", RetrievalReason: "default_vague_recall", TraceToken: "strategy_selected"}}}
	h := memDesc(t, fm)[ToolRecall].Handler
	pred := routing.SourceFilter{Restrict: true, Allowed: []string{"gmail"}}
	res, err := h(context.Background(), Invocation{Arguments: []byte(`{"query":"that pricing video","limit":3,"retrieval_shape":"dossier"}`), Sources: pred})
	if err != nil {
		t.Fatal(err)
	}
	if fm.recallQ.Query != "that pricing video" || fm.recallQ.Limit != 3 || fm.recallQ.Shape != "dossier" || !fm.recallQ.Sources.Restrict {
		t.Fatalf("query = %+v", fm.recallQ)
	}
	// Absent limit takes the SST bound (5), not a code default.
	if _, err := h(context.Background(), Invocation{Arguments: []byte(`{"query":"x"}`)}); err != nil || fm.recallQ.Limit != 5 {
		t.Fatalf("absent limit -> %d %v", fm.recallQ.Limit, err)
	}
	// Zero results still carry all six provenance fields and an EMPTY array.
	b, _ := json.Marshal(res.Content)
	for _, k := range []string{`"source_kind"`, `"retrieval_strategy"`, `"retrieval_reason"`, `"retrieval_fell_back":false`, `"retrieval_contract_known":false`, `"trace_token"`, `"results":[]`} {
		if !strings.Contains(string(b), k) {
			t.Errorf("empty result omits %s: %s", k, b)
		}
	}
	if res.FellBack || res.TraceToken != "strategy_selected" {
		t.Fatalf("result flags = %+v", res)
	}
}

// R-109-UX20 — a domain error is a tool error, never an empty result.
func TestRecall_DomainErrorIsToolErrorNotEmpty(t *testing.T) {
	h := memDesc(t, &fakeMemory{err: errors.New("routing blew up")})[ToolRecall].Handler
	res, err := h(context.Background(), Invocation{Arguments: []byte(`{"query":"x"}`)})
	var oe *OutcomeError
	if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeToolError || res.Content != nil {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestRecall_FallbackIsSuccessFlaggedFellBack(t *testing.T) {
	fm := &fakeMemory{recallRes: MemoryResult{Provenance: Provenance{RetrievalFellBack: true, RetrievalReason: "no_specialized_strategy", TraceToken: "strategy_fallback"}}}
	res, err := memDesc(t, fm)[ToolRecall].Handler(context.Background(), Invocation{Arguments: []byte(`{"query":"x"}`)})
	if err != nil || !res.FellBack || res.TraceToken != "strategy_fallback" {
		t.Fatalf("%+v %v", res, err)
	}
}

// R-109-RES1/RES3 — links are built only through projection.ResourceURI and a
// PII-shaped identifier is skipped, never emitted.
func TestRecall_ResourceLinksOpaqueOnly(t *testing.T) {
	good := art("art-1", projection.Topic{ID: "top_9", Name: "Topics Are Names"})
	bad := art("alice@example.com", projection.Topic{ID: "Alice Example", Name: "Alice Example"})
	fm := &fakeMemory{recallRes: MemoryResult{Artifacts: []projection.Artifact{good, bad, good}}}
	res, err := memDesc(t, fm)[ToolRecall].Handler(context.Background(), Invocation{Arguments: []byte(`{"query":"x"}`)})
	if err != nil {
		t.Fatal(err)
	}
	var uris []string
	for _, l := range res.Links {
		uris = append(uris, l.URI)
		if !projection.MatchesTemplate(l.URI) || strings.Contains(l.URI, "@") || strings.Contains(l.URI, "Alice") {
			t.Errorf("bad link %q", l.URI)
		}
	}
	if strings.Join(uris, ",") != "smackerel://artifact/art-1,smackerel://topic/top_9" {
		t.Fatalf("links = %v (deduplicated, PII-shaped ids skipped)", uris)
	}
}

func TestGetArtifact_FoundAbsentAndSchema(t *testing.T) {
	fm := &fakeMemory{getRes: MemoryResult{Artifacts: []projection.Artifact{art("a1")}, Provenance: Provenance{TraceToken: "strategy_selected"}}}
	h := memDesc(t, fm)[ToolGetArtifact].Handler
	res, err := h(context.Background(), Invocation{Arguments: []byte(`{"artifact_id":"a1"}`), Sources: routing.SourceFilter{Restrict: true}})
	if err != nil || fm.getID != "a1" || !fm.getSrc.Restrict {
		t.Fatalf("%v %q %+v", err, fm.getID, fm.getSrc)
	}
	b, _ := json.Marshal(res.Content)
	if !strings.Contains(string(b), `"found":true`) || len(res.Links) != 1 {
		t.Fatalf("%s links=%v", b, res.Links)
	}
	fm.getRes = MemoryResult{}
	res, _ = h(context.Background(), Invocation{Arguments: []byte(`{"artifact_id":"zzz"}`)})
	b, _ = json.Marshal(res.Content)
	if !strings.Contains(string(b), `"found":false`) || !strings.Contains(string(b), `"artifact":null`) || len(res.Links) != 0 {
		t.Fatalf("absent artifact: %s", b)
	}
	for _, args := range []string{``, `{}`, `{"artifact_id":""}`, `{"artifact_id":"a","x":1}`} {
		if _, err := h(context.Background(), Invocation{Arguments: []byte(args)}); err == nil {
			t.Errorf("args %q accepted", args)
		}
	}
}

// TP-01-09 (unit half, F-109-AUD-07) — the recall query length bound: the input
// schema's maxLength is GENERATED from the SST-supplied dependency (two
// different values give two different schemas), a query over the bound is
// refused on the invalid-arguments path BEFORE the source is reached (proven by
// the counting fake), a query exactly at the bound is served, and the bound
// counts characters, not bytes.
func TestTP_01_09_RecallQueryBoundGeneratedRefusedBeforeSource(t *testing.T) {
	for _, bound := range []int{7, 64} {
		ds, err := MemoryManifest(MemoryDeps{Memory: &fakeMemory{}, RecallLimit: 5, QueryMaxChars: bound, ToolTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range ds {
			if d.ID != ToolRecall {
				continue
			}
			q := d.Input["properties"].(map[string]any)["query"].(map[string]any)
			if q["maxLength"] != bound {
				t.Fatalf("schema maxLength = %v, want the supplied bound %d (generated, not hard-coded)", q["maxLength"], bound)
			}
		}
	}

	src := &fakeMemory{}
	ds, _ := MemoryManifest(MemoryDeps{Memory: src, RecallLimit: 5, QueryMaxChars: 8, ToolTimeout: time.Second})
	var recall Descriptor
	for _, d := range ds {
		if d.ID == ToolRecall {
			recall = d
		}
	}
	call := func(q string) error {
		b, _ := json.Marshal(map[string]any{"query": q})
		_, err := recall.Handler(context.Background(), Invocation{Arguments: b})
		return err
	}
	if err := call("12345678"); err != nil || src.recallN != 1 {
		t.Fatalf("a query exactly at the bound must be served: err=%v calls=%d", err, src.recallN)
	}
	// 8 multi-byte characters = 24 bytes: the bound is in characters.
	if err := call("\u00e9\u00e8\u00ea\u00eb\u00e0\u00e2\u00ee\u00ef"); err != nil || src.recallN != 2 {
		t.Fatalf("8 characters (24 bytes) must be served: err=%v calls=%d", err, src.recallN)
	}
	for _, over := range []string{"123456789", "\u00e9\u00e8\u00ea\u00eb\u00e0\u00e2\u00ee\u00ef\u00e7", strings.Repeat("x", 100000)} {
		err := call(over)
		var oe *OutcomeError
		if !errors.As(err, &oe) || oe.Outcome != agent.OutcomeInputSchemaViolation {
			t.Fatalf("over-bound query (%d chars): err = %v, want input-schema-violation", len([]rune(over)), err)
		}
	}
	if src.recallN != 2 {
		t.Fatalf("the source was reached by an over-bound query (%d calls): the SQL layer would have run", src.recallN)
	}
	// Whitespace is trimmed before counting: padding cannot smuggle the bound.
	if err := call("  12345678  "); err != nil || src.recallN != 3 {
		t.Fatalf("trimmed query at the bound must be served: %v %d", err, src.recallN)
	}
}

func TestMemoryManifest_RequiresQueryBound(t *testing.T) {
	if _, err := MemoryManifest(MemoryDeps{RecallLimit: 1, ToolTimeout: time.Second}); err == nil || !strings.Contains(err.Error(), "mcp.recall_query_max_chars") {
		t.Fatalf("a missing bound must be refused naming the SST key: %v", err)
	}
}

// F-109-AUD2-01: the bound is checked on the trimmed query and the SAME trimmed
// value is what reaches the source (and so SQL). Whitespace padding up to the
// request-size cap must not travel to the database.
func TestAUD2_01_RecallPassesTheTrimmedBoundedQueryToTheSource(t *testing.T) {
	src := &fakeMemory{}
	ds, err := MemoryManifest(MemoryDeps{Memory: src, RecallLimit: 5, QueryMaxChars: 256, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	var recall Descriptor
	for _, d := range ds {
		if d.ID == ToolRecall {
			recall = d
		}
	}
	call := func(q string) error {
		b, _ := json.Marshal(map[string]any{"query": q})
		_, err := recall.Handler(context.Background(), Invocation{Arguments: b})
		return err
	}
	padded := strings.Repeat(" ", 900000) + "pricing" + strings.Repeat(" ", 100000)
	if err := call(padded); err != nil {
		t.Fatalf("a padded short query must be served: %v", err)
	}
	if src.recallQ.Query != "pricing" {
		t.Fatalf("the source received %d bytes, want the trimmed %q", len(src.recallQ.Query), "pricing")
	}
	// Mixed whitespace kinds are trimmed too.
	if err := call("\t\n \u00a0pricing\u2003 \r\n"); err != nil || src.recallQ.Query != "pricing" {
		t.Fatalf("mixed whitespace: err=%v received %q", err, src.recallQ.Query)
	}
	// Multibyte boundary: exactly 256 runes (512 bytes) is served, padded, and
	// arrives unpadded; 257 runes is refused whatever the padding.
	at := strings.Repeat("\u00e9", 256)
	over := strings.Repeat("\u00e9", 257)
	n := src.recallN
	if err := call("   " + at + "   "); err != nil || src.recallN != n+1 || src.recallQ.Query != at {
		t.Fatalf("256 runes padded: err=%v calls=%d received %d bytes, want %d", err, src.recallN, len(src.recallQ.Query), len(at))
	}
	var oe *OutcomeError
	if err := call("   " + over + "   "); !errors.As(err, &oe) || oe.Outcome != agent.OutcomeInputSchemaViolation || src.recallN != n+1 {
		t.Fatalf("257 runes padded must be refused before the source: err=%v calls=%d", err, src.recallN)
	}
	// A query of only whitespace is refused.
	if err := call(strings.Repeat(" ", 1000)); !errors.As(err, &oe) || src.recallN != n+1 {
		t.Fatalf("whitespace-only must be refused: %v", err)
	}
}
