// Package audit is the append-only MCP ledger writer (spec 109 §11, design
// §9.1) and the emission point of the smackerel_mcp_* metric family.
package audit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
	"github.com/smackerel/smackerel/internal/metrics"
)

// Execer is the only database capability the writer needs: INSERT. A pgxpool
// satisfies it. There is deliberately no method that could UPDATE or DELETE.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Entry is one ledger row. Its fields are exactly the eight closed columns.
type Entry struct {
	ClientID     string
	Toolset      string // "" => NULL (name not in the D5 inventory)
	Tool         string // "" => NULL
	Outcome      refusal.Token
	EgressClass  capability.EgressClass
	DenialReason refusal.Token // "" => NULL
	TraceToken   string        // "" => NULL
}

// Writer owns time: ts comes from the injected clock, never from the caller
// and never from a DB default.
type Writer struct {
	db  Execer
	now func() time.Time
}

// NewWriter requires both collaborators; there is no default clock.
func NewWriter(db Execer, now func() time.Time) (*Writer, error) {
	if db == nil {
		return nil, errors.New("mcp audit: a database handle is required")
	}
	if now == nil {
		return nil, errors.New("mcp audit: a clock is required (use time.Now in production)")
	}
	return &Writer{db: db, now: now}, nil
}

const insertSQL = `INSERT INTO mcp_audit_ledger
 (ts, client_id, toolset, tool, outcome, egress_class, denial_reason, trace_token)
 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// Record validates against the closed vocabulary, inserts exactly one row, and
// only THEN increments metrics, so a metric can never run ahead of the ledger.
func (w *Writer) Record(ctx context.Context, e Entry) error {
	if e.ClientID == "" {
		return errors.New("mcp audit: client_id is required")
	}
	if !refusal.IsToken(string(e.Outcome)) {
		return fmt.Errorf("mcp audit: outcome %q is not one of the closed seven tokens (R-109-UX1)", e.Outcome)
	}
	if e.DenialReason != "" && !refusal.IsToken(string(e.DenialReason)) {
		return fmt.Errorf("mcp audit: denial_reason %q is not one of the closed seven tokens (R-109-UX1)", e.DenialReason)
	}
	if e.EgressClass != capability.EgressLocal && e.EgressClass != capability.EgressRemote {
		return fmt.Errorf("mcp audit: egress_class %q must be local-inference or remote-inference", e.EgressClass)
	}
	if _, err := w.db.Exec(ctx, insertSQL,
		w.now().UTC(), e.ClientID, nullable(e.Toolset), nullable(e.Tool),
		string(e.Outcome), string(e.EgressClass), nullable(string(e.DenialReason)), nullable(e.TraceToken),
	); err != nil {
		return fmt.Errorf("mcp audit: append ledger row: %w", err)
	}
	emit(e)
	return nil
}

// metricTool buckets a tool name outside the D5 inventory as "unregistered" so
// a client inventing names cannot mint unbounded label values.
func metricTool(t string) string {
	for _, n := range capability.Inventory {
		if string(n) == t {
			return t
		}
	}
	return "unregistered"
}

func metricToolset(ts string) string {
	if capability.ToolsetOrdinal(capability.ToolsetID(ts)) >= 0 {
		return ts
	}
	return "unregistered"
}

func emit(e Entry) {
	toolset, tool := metricToolset(e.Toolset), metricTool(e.Tool)
	metrics.MCPToolInvocations.WithLabelValues(toolset, tool, string(e.Outcome)).Inc()
	if e.Outcome != refusal.Authorized && e.Outcome != refusal.DegradedFallback && e.Outcome != refusal.ExecutionFailed {
		metrics.MCPToolDenied.WithLabelValues(toolset, tool, string(e.Outcome)).Inc()
	}
	if e.EgressClass == capability.EgressRemote &&
		(e.Outcome == refusal.Authorized || e.Outcome == refusal.DegradedFallback || e.Outcome == refusal.ExecutionFailed) {
		metrics.MCPRemoteEgress.WithLabelValues(e.ClientID, toolset).Inc()
	}
}
