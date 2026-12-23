package audit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/metrics"
)

type recExec struct {
	args []any
	n    int
	err  error
}

func (r *recExec) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	r.n++
	r.args = args
	return pgconn.CommandTag{}, r.err
}

func TestRecord_ClosedVocabularyAndNulls(t *testing.T) {
	fixed := time.Date(2026, 12, 16, 1, 2, 3, 0, time.UTC)
	ex := &recExec{}
	w, err := NewWriter(ex, func() time.Time { return fixed })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// Rejections write nothing.
	for name, e := range map[string]Entry{
		"synonym outcome":   {ClientID: "c", Outcome: "denied", EgressClass: capability.EgressLocal},
		"case variant":      {ClientID: "c", Outcome: "Authorized", EgressClass: capability.EgressLocal},
		"bad denial":        {ClientID: "c", Outcome: refusal.Refused, DenialReason: "forbidden", EgressClass: capability.EgressLocal},
		"bad egress":        {ClientID: "c", Outcome: refusal.Authorized, EgressClass: "remote"},
		"no client":         {Outcome: refusal.Authorized, EgressClass: capability.EgressLocal},
		"egress as outcome": {ClientID: "c", Outcome: "remote-inference", EgressClass: capability.EgressLocal},
	} {
		if err := w.Record(ctx, e); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if ex.n != 0 {
		t.Fatalf("%d rows written for rejected entries", ex.n)
	}

	before := testutil.ToFloat64(metrics.MCPToolDenied.WithLabelValues("unregistered", "unregistered", "unauthorized-toolset"))
	if err := w.Record(ctx, Entry{ClientID: "c", Outcome: refusal.UnauthorizedToolset, DenialReason: refusal.UnauthorizedToolset, EgressClass: capability.EgressLocal}); err != nil {
		t.Fatal(err)
	}
	if ex.n != 1 || len(ex.args) != 8 {
		t.Fatalf("n=%d args=%d, want one INSERT of exactly 8 columns", ex.n, len(ex.args))
	}
	if ts, _ := ex.args[0].(time.Time); !ts.Equal(fixed) {
		t.Errorf("ts = %v; the ledger must own time from its injected clock", ex.args[0])
	}
	if ex.args[2] != nil || ex.args[3] != nil || ex.args[7] != nil {
		t.Errorf("empty toolset/tool/trace_token must be NULL, got %v %v %v", ex.args[2], ex.args[3], ex.args[7])
	}
	if got := testutil.ToFloat64(metrics.MCPToolDenied.WithLabelValues("unregistered", "unregistered", "unauthorized-toolset")); got != before+1 {
		t.Errorf("denied counter %v -> %v", before, got)
	}

	// A failed INSERT returns an error and must NOT move any metric.
	ex.err = errors.New("db down")
	inv := metrics.MCPToolInvocations.WithLabelValues("context", "smackerel_daily_brief", "authorized")
	b := testutil.ToFloat64(inv)
	if err := w.Record(ctx, Entry{ClientID: "c", Toolset: "context", Tool: "smackerel_daily_brief", Outcome: refusal.Authorized, EgressClass: capability.EgressLocal}); err == nil {
		t.Fatal("insert error swallowed")
	}
	if testutil.ToFloat64(inv) != b {
		t.Fatal("a metric ran ahead of the ledger")
	}
}

func TestRecord_RemoteEgressCounterTracksServedRemoteRows(t *testing.T) {
	ex := &recExec{}
	w, _ := NewWriter(ex, time.Now)
	c := metrics.MCPRemoteEgress.WithLabelValues("cli-x", "context")
	b := testutil.ToFloat64(c)
	ctx := context.Background()
	_ = w.Record(ctx, Entry{ClientID: "cli-x", Toolset: "context", Tool: "smackerel_daily_brief", Outcome: refusal.Authorized, EgressClass: capability.EgressRemote})
	// A denied remote call did not egress anything: no remote-egress increment.
	_ = w.Record(ctx, Entry{ClientID: "cli-x", Toolset: "context", Tool: "smackerel_daily_brief", Outcome: refusal.UnauthorizedEgressClass, EgressClass: capability.EgressRemote, DenialReason: refusal.UnauthorizedEgressClass})
	if got := testutil.ToFloat64(c); got != b+1 {
		t.Fatalf("remote egress counter %v -> %v, want exactly +1", b, got)
	}
}

func TestNewWriter_RequiresCollaborators(t *testing.T) {
	if _, err := NewWriter(nil, time.Now); err == nil {
		t.Error("nil db accepted")
	}
	if _, err := NewWriter(&recExec{}, nil); err == nil {
		t.Error("nil clock accepted")
	}
}
