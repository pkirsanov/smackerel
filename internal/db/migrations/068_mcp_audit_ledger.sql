-- 068_mcp_audit_ledger.sql
-- Spec 109 SCOPE-01 / design §9.1 — the MCP invocation ledger.
--
-- Its OWN append-only table, deliberately NOT agent_traces: that table
-- represents band/scenario/LLM invocations with a different outcome enum, and
-- reusing it would turn OF-4's one-filter question ("did my corpus ever go to a
-- third-party model?") into a cross-semantic join. Rows here are homogeneous,
-- so the answer is a row set filtered on egress_class.
--
-- Exactly EIGHT columns (R-109-UX10 / spec §11). `outcome` and `denial_reason`
-- draw only from the closed seven-token vocabulary of spec §9A.1, enforced by
-- CHECK so no call site can coin a synonym. `egress_class` is its own column
-- and is never folded into `outcome`.
--
-- NO DB-side DEFAULTs (NO-DEFAULTS / G028): the writer supplies every value,
-- including `ts` — the ledger owns time, from an injected clock. toolset,
-- tool, denial_reason and trace_token are nullable because the NULL carries
-- meaning: a call to a name that is not in the D5 inventory has no toolset and
-- no recordable tool name; a non-denial has no denial_reason; a non-retrieval
-- call has no routing trace.

CREATE TABLE IF NOT EXISTS mcp_audit_ledger (
    ts            TIMESTAMPTZ NOT NULL,
    client_id     TEXT        NOT NULL,
    toolset       TEXT,
    tool          TEXT,
    outcome       TEXT        NOT NULL,
    egress_class  TEXT        NOT NULL,
    denial_reason TEXT,
    trace_token   TEXT,
    CONSTRAINT mcp_audit_ledger_outcome_closed CHECK (outcome IN (
        'authorized', 'unauthorized-toolset', 'unauthorized-egress-class',
        'capability-unavailable', 'degraded-fallback', 'refused', 'execution-failed')),
    CONSTRAINT mcp_audit_ledger_denial_reason_closed CHECK (denial_reason IS NULL OR denial_reason IN (
        'authorized', 'unauthorized-toolset', 'unauthorized-egress-class',
        'capability-unavailable', 'degraded-fallback', 'refused', 'execution-failed')),
    CONSTRAINT mcp_audit_ledger_egress_closed CHECK (egress_class IN ('local-inference', 'remote-inference'))
);

CREATE INDEX IF NOT EXISTS mcp_audit_ledger_ts_idx ON mcp_audit_ledger (ts DESC);
CREATE INDEX IF NOT EXISTS mcp_audit_ledger_egress_idx ON mcp_audit_ledger (egress_class, ts DESC);

CREATE OR REPLACE FUNCTION reject_mcp_audit_ledger_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'mcp_audit_ledger is append-only: % is forbidden', TG_OP
        USING ERRCODE = '55000';
END;
$$;

DROP TRIGGER IF EXISTS mcp_audit_ledger_reject_mutation ON mcp_audit_ledger;
CREATE TRIGGER mcp_audit_ledger_reject_mutation
BEFORE UPDATE OR DELETE ON mcp_audit_ledger
FOR EACH ROW EXECUTE FUNCTION reject_mcp_audit_ledger_mutation();

DROP TRIGGER IF EXISTS mcp_audit_ledger_reject_truncate ON mcp_audit_ledger;
CREATE TRIGGER mcp_audit_ledger_reject_truncate
BEFORE TRUNCATE ON mcp_audit_ledger
FOR EACH STATEMENT EXECUTE FUNCTION reject_mcp_audit_ledger_mutation();
