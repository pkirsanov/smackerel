package mcpdomain

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
// (TP-03-13 below closes the matching channel as well: the predicate and the
// ordering are held to the same column rule.)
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

// sqlConstants parses every non-test file of this package WITHOUT comments and
// returns each string constant whose name ends in SQL, so the guard discovers
// new statements instead of naming them.
func sqlConstants(t *testing.T) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.CONST {
					continue
				}
				for _, sp := range gd.Specs {
					vs := sp.(*ast.ValueSpec)
					for i, n := range vs.Names {
						if !strings.HasSuffix(n.Name, "SQL") || i >= len(vs.Values) {
							continue
						}
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
							v, err := strconv.Unquote(lit.Value)
							if err != nil {
								t.Fatal(err)
							}
							out[n.Name] = v
						}
					}
				}
			}
		}
	}
	return out
}

var (
	sqlLineComment  = regexp.MustCompile(`--[^\n]*`)
	sqlBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// undisclosedColumns are columns the closed projection never discloses in full.
// A match predicate or an ordering key over any of them is a boolean oracle over
// data that never leaves (design.md section 11.1, permitted-predicate rule).
var undisclosedColumns = []string{"content_raw", "embedding", "source_ref", "participants", "source_url"}

// violatesPermittedPredicate returns the undisclosed column a statement
// references once SQL comments are removed ("" when it references none).
func violatesPermittedPredicate(stmt string) string {
	stmt = sqlBlockComment.ReplaceAllString(sqlLineComment.ReplaceAllString(stmt, ""), "")
	low := strings.ToLower(stmt)
	for _, c := range undisclosedColumns {
		if strings.Contains(low, c) {
			return c
		}
	}
	return ""
}

// TP-03-13 — static guard. Rewritten from the previous select-list-only
// assertion (which let content_raw sit in the match predicate and the ORDER BY);
// not relaxed. Every SQL constant of the recall, records, graph and person paths
// is discovered from the source and held to the permitted-predicate rule.
func TestTP_03_13_NoUndisclosedColumnInAnyStatement(t *testing.T) {
	consts := sqlConstants(t)
	for _, want := range []string{"recallIDsSQL", "recordsSQL", "nodeSQL", "neighborsSQL", "topicSQL", "topicArtifactsSQL", "personSQL"} {
		if _, ok := consts[want]; !ok {
			t.Fatalf("static guard did not discover %s (found %d constants): the guard would pass vacuously", want, len(consts))
		}
	}
	for name, stmt := range consts {
		if col := violatesPermittedPredicate(stmt); col != "" {
			t.Errorf("%s references undisclosed column %q after comment stripping", name, col)
		}
	}
}

// Adversarial self-check: the guard must FAIL for the shipped-before shape and
// must not fail on a comment that only says the column is excluded.
func TestTP_03_13_GuardRejectsReAddedColumnAndIgnoresComments(t *testing.T) {
	mutated := recallIDsSQL + "\nOR content_raw ILIKE '%' || $2 || '%'"
	if violatesPermittedPredicate(mutated) != "content_raw" {
		t.Fatal("re-adding OR content_raw ILIKE ... was not caught")
	}
	orderMutated := strings.Replace(recallIDsSQL, "ELSE 0", "WHEN content_raw ILIKE '%' || $2 || '%' THEN 1 ELSE 0", 1)
	if violatesPermittedPredicate(orderMutated) != "content_raw" {
		t.Fatal("a content_raw ordering tier was not caught")
	}
	commented := "SELECT id FROM artifacts -- content_raw is excluded from matching\n/* embedding too */ WHERE title % $1"
	if c := violatesPermittedPredicate(commented); c != "" {
		t.Fatalf("a comment that only names %q must not fail the guard", c)
	}
}

// The recall statement's tsvector expression must be textually identical to the
// one in migration 070's expression index, or the planner will not use the
// index (design.md section 11.3). Compared after whitespace normalisation.
func TestRecallTsvectorExpressionMatchesMigration070Index(t *testing.T) {
	raw, err := os.ReadFile("../db/migrations/070_mcp_audit_round_hardening.sql")
	if err != nil {
		t.Fatal(err)
	}
	expr := regexp.MustCompile(`to_tsvector\('simple',[^;]*?COALESCE\(summary, ''\)\)`)
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	inIndex := expr.FindString(string(raw))
	inQuery := expr.FindString(recallIDsSQL)
	if inIndex == "" || inQuery == "" {
		t.Fatalf("expression not found: migration=%q query=%q", inIndex, inQuery)
	}
	if norm(inIndex) != norm(inQuery) {
		t.Fatalf("index expression %q differs from the query expression %q", norm(inIndex), norm(inQuery))
	}
	for _, idx := range []string{"idx_artifacts_summary_trgm", "idx_artifacts_recall_tsv", "mcp_audit_ledger_client_idx"} {
		if !strings.Contains(string(raw), idx) {
			t.Errorf("migration 070 does not create %s", idx)
		}
	}
}

// captureLog swaps the default slog logger for a capturing one for a test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// TP-03-16 — G048: an unparseable topics or entities value is logged (artifact
// id and failure class, never the stored value) and the artifact is still
// returned without those fields.
func TestTP_03_16_DecodeFailuresAreLoggedNotDropped(t *testing.T) {
	logs := captureLog(t)
	corrupt := "{{CANARY-corrupt-extraction-row"
	if got := parseEntities("art-ent-1", corrupt); got != nil {
		t.Fatalf("corrupt entities must yield none, got %v", got)
	}
	if got := parseTopics("art-top-1", corrupt); got != nil {
		t.Fatalf("corrupt topics must yield none, got %v", got)
	}
	out := logs.String()
	for _, want := range []string{"art-ent-1", "art-top-1", "field=entities", "field=topics", "failure=invalid-json-syntax"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q:\n%s", want, out)
		}
	}
	if strings.Count(out, "level=WARN") != 2 {
		t.Errorf("want exactly one record per failed field, got:\n%s", out)
	}
	if strings.Contains(out, "CANARY") {
		t.Errorf("the stored value leaked into the log:\n%s", out)
	}

	// Through Records: the artifact is still returned, without those fields.
	logs.Reset()
	c := &Corpus{db: rowsQuerier{rows: [][]any{{"art-rec-1", "note", "T", "S", corrupt, corrupt, "active", time.Unix(5, 0).UTC()}}}}
	recs, err := c.Records(context.Background(), []string{"art-rec-1"}, routing.SourceFilter{})
	if err != nil || len(recs) != 1 || recs[0].ArtifactID != "art-rec-1" || recs[0].Title != "T" {
		t.Fatalf("artifact with corrupt extraction output must still be returned: %v %+v", err, recs)
	}
	if len(recs[0].Entities) != 0 || len(recs[0].Topics) != 0 {
		t.Fatalf("corrupt fields must be absent: %+v", recs[0])
	}
	if strings.Count(logs.String(), "artifact_id=art-rec-1") != 2 {
		t.Fatalf("Records must log both decode failures:\n%s", logs.String())
	}
	// Adversarial control: valid JSON logs nothing.
	logs.Reset()
	if ents := parseEntities("ok-1", `{"people":["Amy"]}`); len(ents) != 1 {
		t.Fatal("valid entities lost")
	}
	if ts := parseTopics("ok-1", `[{"ID":"t1","Name":"N"}]`); len(ts) != 1 {
		t.Fatal("valid topics lost")
	}
	if logs.Len() != 0 {
		t.Fatalf("valid input must not log:\n%s", logs.String())
	}
}

// rowsQuerier returns canned rows; Scan assigns each row's values in order.
type rowsQuerier struct {
	rows [][]any
	// gotArgs records the arguments of the last query.
	gotArgs *[]any
}

func (q rowsQuerier) Query(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
	if q.gotArgs != nil {
		*q.gotArgs = args
	}
	return &cannedRows{rows: q.rows, idx: -1}, nil
}

type cannedRows struct {
	rows [][]any
	idx  int
}

func (r *cannedRows) Close()                                       {}
func (r *cannedRows) Err() error                                   { return nil }
func (r *cannedRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *cannedRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *cannedRows) Values() ([]any, error)                       { return r.rows[r.idx], nil }
func (r *cannedRows) RawValues() [][]byte                          { return nil }
func (r *cannedRows) Conn() *pgx.Conn                              { return nil }
func (r *cannedRows) Next() bool {
	r.idx++
	return r.idx < len(r.rows)
}
func (r *cannedRows) Scan(dest ...any) error {
	vals := r.rows[r.idx]
	if len(dest) != len(vals) {
		return fmt.Errorf("scan: %d dest for %d values", len(dest), len(vals))
	}
	for i, d := range dest {
		switch p := d.(type) {
		case *string:
			*p = vals[i].(string)
		case *int:
			*p = vals[i].(int)
		case *int64:
			*p = vals[i].(int64)
		case *time.Time:
			*p = vals[i].(time.Time)
		case **time.Time:
			if v, ok := vals[i].(time.Time); ok {
				*p = &v
			} else {
				*p = nil
			}
		default:
			return fmt.Errorf("scan: unsupported dest %T", d)
		}
	}
	return nil
}

func TestParseEntities_DeterministicOrder(t *testing.T) {
	got := parseEntities("a-x", `{"places":["Rome","Oslo"],"people":["Zed","Amy"]}`)
	want := []string{"people/Amy", "people/Zed", "places/Oslo", "places/Rome"}
	if len(got) != 4 {
		t.Fatalf("%v", got)
	}
	for i, e := range got {
		if e.Kind+"/"+e.Name != want[i] {
			t.Fatalf("order %v", got)
		}
	}
	if parseEntities("a-x", "not json") != nil {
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
