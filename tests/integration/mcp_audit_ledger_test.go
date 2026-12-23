//go:build integration

// Spec 109 SCOPE-01 — TP-01-06. The MCP audit ledger against the ephemeral
// test stack's real Postgres: migration 068 applied by db.Migrate, rows
// written by the production audit.Writer, assertions made with SQL on the
// stored rows (not on the writer's return values).
package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/db"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

func TestMCPAuditLedger_AppendOnlyClosedVocabulary_TP_01_06(t *testing.T) {
	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	// Columns are closed at EIGHT, in the spec §11 set.
	rows, err := pool.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_name = 'mcp_audit_ledger'`)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for rows.Next() {
		var c string
		_ = rows.Scan(&c)
		have[c] = true
	}
	rows.Close()
	want := []string{"ts", "client_id", "toolset", "tool", "outcome", "egress_class", "denial_reason", "trace_token"}
	if len(have) != len(want) {
		t.Fatalf("ledger has %d columns %v, want exactly the closed %d", len(have), have, len(want))
	}
	for _, c := range want {
		if !have[c] {
			t.Errorf("ledger column %q missing", c)
		}
	}

	client := "tp0106-" + time.Now().UTC().Format("150405.000000000")
	var n0 int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM agent_traces`).Scan(&n0); err != nil {
		t.Fatalf("agent_traces must exist and be readable: %v", err)
	}

	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	// One row for every disposition token, the egress class a SEPARATE column.
	for _, tk := range refusal.Tokens {
		e := audit.Entry{ClientID: client, Toolset: "context", Tool: "smackerel_daily_brief", Outcome: tk, EgressClass: capability.EgressLocal}
		if tk != refusal.Authorized && tk != refusal.DegradedFallback {
			e.DenialReason = tk
		}
		if err := w.Record(ctx, e); err != nil {
			t.Fatalf("Record(%s): %v", tk, err)
		}
	}
	if err := w.Record(ctx, audit.Entry{ClientID: client, Toolset: "memory-read", Tool: "smackerel_recall", Outcome: refusal.Authorized, EgressClass: capability.EgressRemote, TraceToken: "strategy_selected"}); err != nil {
		t.Fatal(err)
	}

	var total, remote int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE egress_class = 'remote-inference') FROM mcp_audit_ledger WHERE client_id = $1`, client).Scan(&total, &remote); err != nil {
		t.Fatal(err)
	}
	if total != len(refusal.Tokens)+1 || remote != 1 {
		t.Fatalf("rows=%d remote=%d, want %d and 1: exactly one row per invocation, egress_class never folded into outcome", total, remote, len(refusal.Tokens)+1)
	}
	// Every stored outcome / denial_reason is one of the closed seven.
	var offenders int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1 AND (outcome NOT IN ('authorized','unauthorized-toolset','unauthorized-egress-class','capability-unavailable','degraded-fallback','refused','execution-failed') OR outcome IN ('local-inference','remote-inference'))`, client).Scan(&offenders); err != nil || offenders != 0 {
		t.Fatalf("offending outcome rows=%d err=%v", offenders, err)
	}

	// DB-level enforcement, independent of the Go writer: a synonym and a
	// folded egress class are refused by the CHECK constraints.
	for name, sqlText := range map[string]string{
		"synonym outcome":   `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'denied', 'local-inference')`,
		"egress in outcome": `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'remote-inference', 'local-inference')`,
		"bad denial_reason": `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class, denial_reason) VALUES (now(), 'x', 'refused', 'local-inference', 'forbidden')`,
		"bad egress_class":  `INSERT INTO mcp_audit_ledger (ts, client_id, outcome, egress_class) VALUES (now(), 'x', 'authorized', 'remote')`,
	} {
		if _, err := pool.Exec(ctx, sqlText); err == nil {
			t.Errorf("%s: the ledger accepted an out-of-vocabulary row", name)
		}
	}

	// Append-only: UPDATE, DELETE and TRUNCATE are refused by trigger.
	for name, sqlText := range map[string]string{
		"update":   `UPDATE mcp_audit_ledger SET outcome = 'refused' WHERE client_id = '` + client + `'`,
		"delete":   `DELETE FROM mcp_audit_ledger WHERE client_id = '` + client + `'`,
		"truncate": `TRUNCATE mcp_audit_ledger`,
	} {
		_, err := pool.Exec(ctx, sqlText)
		if err == nil {
			t.Errorf("%s succeeded: the ledger is not append-only", name)
		} else if !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s refused for the wrong reason: %v", name, err)
		}
	}
	var after int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM mcp_audit_ledger WHERE client_id = $1`, client).Scan(&after)
	if after != total {
		t.Fatalf("rows changed after mutation attempts: %d -> %d", total, after)
	}

	// agent_traces is untouched by MCP traffic (R-109-UX23 / design §9.1).
	var n1 int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM agent_traces`).Scan(&n1); err != nil {
		t.Fatal(err)
	}
	if n1 != n0 {
		t.Fatalf("agent_traces row count moved %d -> %d during MCP ledger writes", n0, n1)
	}
}
