-- 070_mcp_audit_round_hardening.sql
-- Spec 109 audit round (design.md sections 11.3 and 11.4): index support for the
-- narrowed recall predicate (F-109-AUD-07) and the cheap, same-mechanism
-- hardening of the append-only registry and ledger (F-109-AUD-10).
--
-- 1. Recall index support. smackerel_recall matches only on columns the closed
--    projection discloses (title, summary; design 11.1). title already has
--    idx_artifacts_title_trgm (001). This adds the summary trigram index and a
--    GIN index on EXACTLY the tsvector expression the query uses. The
--    expression text below MUST stay textually identical to the one in
--    internal/mcpdomain/corpus.go (recallIDsSQL), or the planner will not use
--    the index; a unit test compares the two.
--    Deploy note: index creation takes a write lock on artifacts inside the
--    migration transaction (as 001's own indexes do); on a large corpus run it
--    in a maintenance window.
CREATE INDEX IF NOT EXISTS idx_artifacts_summary_trgm
    ON artifacts USING gin (summary gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_artifacts_recall_tsv
    ON artifacts USING gin (to_tsvector('simple', title || ' ' || COALESCE(summary, '')));

-- 2. The operator query (`mcp audit`, OF-4) filters the ledger by client.
CREATE INDEX IF NOT EXISTS mcp_audit_ledger_client_idx
    ON mcp_audit_ledger (client_id, ts DESC);

-- 3. TRUNCATE is rejected on the three registry tables (the ledger already
--    rejects it, 068). reject_mcp_registry_delete (069) names the operation.
DROP TRIGGER IF EXISTS mcp_clients_reject_truncate ON mcp_clients;
CREATE TRIGGER mcp_clients_reject_truncate
BEFORE TRUNCATE ON mcp_clients
FOR EACH STATEMENT EXECUTE FUNCTION reject_mcp_registry_delete();

DROP TRIGGER IF EXISTS mcp_client_grants_reject_truncate ON mcp_client_grants;
CREATE TRIGGER mcp_client_grants_reject_truncate
BEFORE TRUNCATE ON mcp_client_grants
FOR EACH STATEMENT EXECUTE FUNCTION reject_mcp_registry_delete();

DROP TRIGGER IF EXISTS mcp_client_sources_reject_truncate ON mcp_client_sources;
CREATE TRIGGER mcp_client_sources_reject_truncate
BEFORE TRUNCATE ON mcp_client_sources
FOR EACH STATEMENT EXECUTE FUNCTION reject_mcp_registry_delete();

-- 4. Revocation of a grant is terminal: revoked_at cannot go from non-NULL back
--    to NULL. A re-grant is a NEW row (history-keeping, design 10.1). The
--    legitimate revoke (NULL to non-NULL) is unaffected.
CREATE OR REPLACE FUNCTION reject_mcp_grant_unrevoke()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF OLD.revoked_at IS NOT NULL AND NEW.revoked_at IS NULL THEN
        RAISE EXCEPTION 'mcp_client_grants: a revoked grant cannot be un-revoked (add a new grant row)'
            USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS mcp_client_grants_no_unrevoke ON mcp_client_grants;
CREATE TRIGGER mcp_client_grants_no_unrevoke
BEFORE UPDATE ON mcp_client_grants
FOR EACH ROW EXECUTE FUNCTION reject_mcp_grant_unrevoke();
