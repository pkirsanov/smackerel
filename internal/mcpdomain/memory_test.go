package mcpdomain

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/assistant/intent"
	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/projection"
	"github.com/smackerel/smackerel/internal/retrieval/routing"
	"github.com/smackerel/smackerel/internal/retrieval/routing/strategies/vaguerecall"
)

type spyRetriever struct {
	calls int
	gotIn intent.CompiledIntent
	gotRq routing.RetrievalRequest
	res   routing.RetrievalResult
	sel   routing.StrategySelection
	err   error
}

func (s *spyRetriever) Retrieve(_ context.Context, in intent.CompiledIntent, rq routing.RetrievalRequest) (routing.RetrievalResult, routing.StrategySelection, error) {
	s.calls++
	s.gotIn, s.gotRq = in, rq
	return s.res, s.sel, s.err
}

type fakeStore struct {
	recs    map[string]projection.Record
	gotIDs  []string
	gotSrcs routing.SourceFilter
	err     error
}

func (f *fakeStore) Records(_ context.Context, ids []string, sf routing.SourceFilter) ([]projection.Record, error) {
	f.gotIDs, f.gotSrcs = ids, sf
	if f.err != nil {
		return nil, f.err
	}
	var out []projection.Record
	for _, id := range ids {
		if r, ok := f.recs[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func registry(t *testing.T) *routing.ContractRegistry {
	t.Helper()
	cfg := config.RetrievalRoutingConfig{Enabled: true, IntentConfidenceThreshold: 0.65, VagueRecallEnabled: true,
		Contracts: map[string][]string{"note": {"vague_recall"}}}
	r, err := routing.NewContractRegistry(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func rec(id string) projection.Record {
	return projection.Record{ArtifactID: id, Kind: "note", Title: "T " + id, Summary: "S " + id,
		CreatedAt: time.Unix(1700000000, 0).UTC(), ObservedAt: time.Unix(1700000000, 0).UTC(), DeepLink: "/artifact/" + id}
}

// TP-03-01 — all SIX provenance fields are populated from the
// StrategySelection on EVERY result, fallback or not, and never omitted from
// the wire form. FromRetrieved has no overload without a selection, so an
// un-provenanced projection cannot be constructed.
func TestRecall_AllSixProvenanceFieldsOnEveryResult_TP_03_01(t *testing.T) {
	cases := map[string]routing.StrategySelection{
		"selected": {Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonDefaultVagueRecall, ContractKnown: true},
		"fellback": {Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonNoSpecializedStrategy, FellBack: true},
	}
	for name, sel := range cases {
		spy := &spyRetriever{sel: sel, res: routing.RetrievalResult{Sources: []routing.RetrievedSource{
			{Kind: routing.SourceVagueRecallSet, ArtifactID: "a1"}, {Kind: routing.SourceVagueRecallSet, ArtifactID: "a2"}}}}
		m, err := NewMemory(spy, &fakeStore{recs: map[string]projection.Record{"a1": rec("a1"), "a2": rec("a2")}}, registry(t))
		if err != nil {
			t.Fatal(err)
		}
		out, err := m.Recall(context.Background(), capability.MemoryQuery{Query: "x", Limit: 5})
		if err != nil || len(out.Artifacts) != 2 {
			t.Fatalf("%s: %v %+v", name, err, out)
		}
		for _, a := range out.Artifacts {
			if a.SourceKind != string(routing.SourceVagueRecallSet) || a.RetrievalStrategy != string(sel.Strategy) ||
				a.RetrievalReason != string(sel.Reason) || a.RetrievalFellBack != sel.FellBack ||
				a.RetrievalContractKnown != sel.ContractKnown || a.TraceToken != sel.TraceToken() {
				t.Errorf("%s: projection %+v does not carry the selection %+v", name, a, sel)
			}
			b, _ := json.Marshal(a)
			for _, k := range []string{"source_kind", "retrieval_strategy", "retrieval_reason", "retrieval_fell_back", "retrieval_contract_known", "trace_token"} {
				if !strings.Contains(string(b), `"`+k+`"`) {
					t.Errorf("%s: wire form omits %q: %s", name, k, b)
				}
			}
		}
		p := out.Provenance
		if p.RetrievalFellBack != sel.FellBack || p.TraceToken != sel.TraceToken() || p.SourceKind == "" || p.RetrievalReason == "" {
			t.Errorf("%s: call-level provenance %+v", name, p)
		}
	}
}

// The predicate and limit reach the executor request unchanged (F-109-006),
// and the same predicate is applied again when projection rows are loaded.
func TestRecall_PassesSourcePredicateAndLimitToExecutorAndStore(t *testing.T) {
	spy := &spyRetriever{sel: routing.StrategySelection{Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonDefaultVagueRecall},
		res: routing.RetrievalResult{Sources: []routing.RetrievedSource{{Kind: routing.SourceVagueRecallSet, ArtifactID: "a1"}}}}
	st := &fakeStore{recs: map[string]projection.Record{"a1": rec("a1")}}
	m, _ := NewMemory(spy, st, registry(t))
	pred := routing.SourceFilter{Restrict: true, Allowed: []string{"gmail"}}
	if _, err := m.Recall(context.Background(), capability.MemoryQuery{Query: "find it", Limit: 3, Sources: pred}); err != nil {
		t.Fatal(err)
	}
	if spy.gotRq.Limit != 3 || !spy.gotRq.Sources.Restrict || spy.gotRq.Sources.Allowed[0] != "gmail" || spy.gotRq.Query != "find it" {
		t.Fatalf("executor request = %+v", spy.gotRq)
	}
	if !st.gotSrcs.Restrict || st.gotSrcs.Allowed[0] != "gmail" {
		t.Fatalf("store did not receive the predicate: %+v", st.gotSrcs)
	}
	if spy.gotIn.ActionClass != intent.ActionRetrieve || spy.gotIn.UserGoal != "find it" {
		t.Fatalf("intent = %+v", spy.gotIn)
	}
}

// A shape hint reaches the router as the retrieval_shape slot; no hint means
// no slot (the query stays plain vague recall).
func TestCompileIntent_ShapeHintIsTheOnlyRoutingSignal(t *testing.T) {
	if _, ok := compileIntent("q", "").Slots["retrieval_shape"]; ok {
		t.Fatal("a hint-less query must carry no retrieval_shape slot")
	}
	if got := routing.DesiredShape(compileIntent("q", "dossier")); got != routing.ShapeDossier {
		t.Fatalf("DesiredShape = %s", got)
	}
	if got := routing.DesiredShape(compileIntent("q", "")); got != routing.ShapeVagueRecall {
		t.Fatalf("DesiredShape = %s", got)
	}
}

// R-109-UX20: an executor error is an error, never an empty result set.
func TestRecall_ExecutorErrorIsAnErrorNotEmpty(t *testing.T) {
	m, _ := NewMemory(&spyRetriever{err: errors.New("boom")}, &fakeStore{}, registry(t))
	out, err := m.Recall(context.Background(), capability.MemoryQuery{Query: "x", Limit: 1})
	if err == nil || len(out.Artifacts) != 0 {
		t.Fatalf("want an error, got %v %+v", err, out)
	}
	m2, _ := NewMemory(&spyRetriever{res: routing.RetrievalResult{Sources: []routing.RetrievedSource{{ArtifactID: "a1"}}}}, &fakeStore{err: errors.New("db down")}, registry(t))
	if _, err := m2.Recall(context.Background(), capability.MemoryQuery{Query: "x", Limit: 1}); err == nil {
		t.Fatal("a projection-load failure was swallowed")
	}
}

// Sources the store did not return (filtered in SQL) are simply absent: the
// result count reflects only readable artifacts, with no placeholder.
func TestRecall_UnreadableSourcesAreAbsent(t *testing.T) {
	spy := &spyRetriever{sel: routing.StrategySelection{Strategy: routing.StrategyVagueRecall, Reason: routing.ReasonDefaultVagueRecall},
		res: routing.RetrievalResult{Sources: []routing.RetrievedSource{{Kind: routing.SourceVagueRecallSet, ArtifactID: "a1"}, {Kind: routing.SourceVagueRecallSet, ArtifactID: "gone"}}}}
	m, _ := NewMemory(spy, &fakeStore{recs: map[string]projection.Record{"a1": rec("a1")}}, registry(t))
	out, _ := m.Recall(context.Background(), capability.MemoryQuery{Query: "x", Limit: 5})
	if len(out.Artifacts) != 1 || out.Artifacts[0].ArtifactID != "a1" {
		t.Fatalf("got %+v", out.Artifacts)
	}
}

func TestGetArtifact_FoundAndAbsentCarryProvenance(t *testing.T) {
	st := &fakeStore{recs: map[string]projection.Record{"a1": rec("a1")}}
	m, _ := NewMemory(&spyRetriever{}, st, registry(t))
	got, err := m.GetArtifact(context.Background(), "a1", routing.SourceFilter{})
	if err != nil || len(got.Artifacts) != 1 || got.Artifacts[0].ArtifactID != "a1" {
		t.Fatalf("%v %+v", err, got)
	}
	if got.Artifacts[0].RetrievalContractKnown != true || got.Provenance.TraceToken != "strategy_selected" {
		t.Fatalf("provenance: %+v", got)
	}
	miss, err := m.GetArtifact(context.Background(), "nope", routing.SourceFilter{})
	if err != nil || len(miss.Artifacts) != 0 || miss.Provenance.RetrievalStrategy == "" || miss.Provenance.SourceKind == "" {
		t.Fatalf("absent artifact must be an empty result WITH provenance: %v %+v", err, miss)
	}
}

func TestNewMemory_RequiresEveryCollaborator(t *testing.T) {
	if _, err := NewMemory(nil, &fakeStore{}, registry(t)); err == nil {
		t.Error("nil executor accepted")
	}
	if _, err := NewMemory(&spyRetriever{}, nil, registry(t)); err == nil {
		t.Error("nil store accepted")
	}
	if _, err := NewMemory(&spyRetriever{}, &fakeStore{}, nil); err == nil {
		t.Error("nil registry accepted")
	}
}

// The store's SQL keeps the source predicate in the WHERE clause, ahead of
// ORDER BY and LIMIT, and never names a raw-content column in a select list.
func TestCorpusSQL_PredicatePrecedesRankingAndLimit_NoRawColumnSelected(t *testing.T) {
	q := recallIDsSQL
	pred := strings.Index(q, "source_id = ANY")
	order := strings.Index(q, "ORDER BY")
	limit := strings.LastIndex(q, "LIMIT")
	if pred < 0 || !(strings.Index(q, "WHERE") < pred && pred < order && order < limit) {
		t.Fatalf("source predicate must sit in WHERE before ORDER BY and LIMIT:\n%s", q)
	}
	sel := recordsSQL[:strings.Index(recordsSQL, "FROM artifacts")]
	for _, banned := range []string{"content_raw", "embedding", "source_ref", "source_url"} {
		if strings.Contains(sel, banned) {
			t.Errorf("projection select list names %q", banned)
		}
	}
	if !strings.Contains(recordsSQL, "source_id = ANY") {
		t.Error("projection load must re-apply the source predicate")
	}
}

func TestParseEntities_DeterministicOrder(t *testing.T) {
	got := parseEntities(`{"places":["Rome","Oslo"],"people":["Zed","Amy"]}`)
	want := []string{"people/Amy", "people/Zed", "places/Oslo", "places/Rome"}
	if len(got) != 4 {
		t.Fatalf("%v", got)
	}
	for i, e := range got {
		if e.Kind+"/"+e.Name != want[i] {
			t.Fatalf("order %v", got)
		}
	}
	if parseEntities("not json") != nil {
		t.Fatal("garbage must yield no entities")
	}
}

type scopedFake struct {
	got routing.RetrievalRequest
	ids []string
	err error
}

func (s *scopedFake) VagueRecall(context.Context, string) (routing.RetrievalResult, error) {
	return routing.RetrievalResult{}, errors.New("unscoped path must not run")
}

func (s *scopedFake) VagueRecallFor(_ context.Context, rq routing.RetrievalRequest) (routing.RetrievalResult, error) {
	s.got = rq
	var res routing.RetrievalResult
	for _, id := range s.ids {
		res.Sources = append(res.Sources, routing.RetrievedSource{Kind: routing.SourceVagueRecallSet, ArtifactID: id})
	}
	return res, s.err
}

// Through the REAL router, executor and vague_recall strategy: a dossier hint
// has no specialized overlay, so the call degrades to vague_recall with
// retrieval_fell_back=true and a non-empty reason (SCN-109-007), while the
// source predicate still reaches the scoped executor.
func TestRealExecutor_FallbackIsReportedAndPredicateSurvives(t *testing.T) {
	cfg := config.RetrievalRoutingConfig{Enabled: true, IntentConfidenceThreshold: 0.65, VagueRecallEnabled: true,
		Contracts: map[string][]string{}}
	reg, err := routing.NewContractRegistry(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sf := &scopedFake{ids: []string{"a1"}}
	ex, err := routing.NewExecutor(routing.NewRouter(cfg, reg), vaguerecall.New(sf))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := NewMemory(ex, &fakeStore{recs: map[string]projection.Record{"a1": rec("a1")}}, reg)
	out, err := m.Recall(context.Background(), capability.MemoryQuery{Query: "x", Limit: 4, Shape: "dossier",
		Sources: routing.SourceFilter{Restrict: true, Allowed: []string{"keep"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Provenance.RetrievalFellBack || out.Provenance.RetrievalReason == "" || out.Provenance.TraceToken != "strategy_fallback" {
		t.Fatalf("fallback not reported: %+v", out.Provenance)
	}
	if len(out.Artifacts) != 1 || !out.Artifacts[0].RetrievalFellBack {
		t.Fatalf("artifacts: %+v", out.Artifacts)
	}
	if sf.got.Limit != 4 || !sf.got.Sources.Restrict || sf.got.Sources.Allowed[0] != "keep" {
		t.Fatalf("scoped executor request = %+v", sf.got)
	}
}
