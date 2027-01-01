-- 069_mcp_client_registry.sql
-- Spec 109 SCOPE-08 / design section 10.1 (D-08-1) - the MCP client registry.
--
-- The registry is the SOURCE OF TRUTH for what an MCP client may do: the
-- authorizer reads it on every /mcp request (gate 1b, design 10.2), keyed by the
-- verified token's sub (client id) and jti (token id). A PASETO scope claim is
-- never a grant. Three tables, same conventions as 068:
--   * NO DB-side DEFAULT - the writer supplies every value, timestamps included,
--     from an injected clock (NO-DEFAULTS / G028);
--   * closed vocabularies by CHECK;
--   * history is kept and trigger-enforced: DELETE is rejected on all three
--     tables and a revoked client can never leave `revoked` (OF-5 step 4).
--
-- Stored lifecycle is registered | credentialed | revoked. `granted` and
-- `active` are DISPLAY states derived from rows (design 10.7); storing them
-- would put a write on the read-only /mcp request path.
--
-- Toolset values are validated in Go against capability.Toolsets, not by CHECK:
-- the toolset set is a hand-maintained manifest that grows, and a CHECK would
-- force a migration per toolset. The two single-member kinds (corpus,
-- remote-inference) are part of the security model and are closed here.

CREATE TABLE IF NOT EXISTS mcp_clients (
    client_id             TEXT        PRIMARY KEY,
    display_name          TEXT        NOT NULL CHECK (display_name <> ''),
    inference_locality    TEXT        NOT NULL,
    requested_toolsets    TEXT[]      NOT NULL,
    state                 TEXT        NOT NULL,
    registered_at         TIMESTAMPTZ NOT NULL,
    registered_by         TEXT        NOT NULL,
    credential_token_id   TEXT        UNIQUE,
    credential_hash       TEXT        UNIQUE,
    credential_issued_at  TIMESTAMPTZ,
    credential_expires_at TIMESTAMPTZ,
    revoked_at            TIMESTAMPTZ,
    revoked_by            TEXT,
    revocation_reason     TEXT,
    CONSTRAINT mcp_clients_locality_closed CHECK (inference_locality IN ('local-inference', 'remote-inference')),
    CONSTRAINT mcp_clients_state_closed    CHECK (state IN ('registered', 'credentialed', 'revoked')),
    CONSTRAINT mcp_clients_state_shape CHECK (
        (state = 'registered'   AND credential_token_id IS NULL AND credential_hash IS NULL
                                AND credential_issued_at IS NULL AND credential_expires_at IS NULL AND revoked_at IS NULL)
     OR (state = 'credentialed' AND credential_token_id IS NOT NULL AND credential_hash IS NOT NULL
                                AND credential_issued_at IS NOT NULL AND credential_expires_at IS NOT NULL AND revoked_at IS NULL)
     OR (state = 'revoked'      AND revoked_at IS NOT NULL AND revoked_by IS NOT NULL AND revocation_reason IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS mcp_clients_live_name_idx
    ON mcp_clients (display_name) WHERE state <> 'revoked';

CREATE TABLE IF NOT EXISTS mcp_client_grants (
    grant_id    TEXT        PRIMARY KEY,
    client_id   TEXT        NOT NULL REFERENCES mcp_clients (client_id),
    kind        TEXT        NOT NULL,
    value       TEXT        NOT NULL CHECK (value <> ''),
    granted_at  TIMESTAMPTZ NOT NULL,
    granted_by  TEXT        NOT NULL,
    revoked_at  TIMESTAMPTZ,
    revoked_by  TEXT,
    CONSTRAINT mcp_client_grants_kind_closed CHECK (kind IN ('toolset', 'data-scope', 'egress-class')),
    CONSTRAINT mcp_client_grants_value_shape CHECK (
        kind = 'toolset'
     OR (kind = 'data-scope'   AND value = 'corpus')
     OR (kind = 'egress-class' AND value = 'remote-inference')),
    CONSTRAINT mcp_client_grants_revoke_pair CHECK ((revoked_at IS NULL) = (revoked_by IS NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS mcp_client_grants_active_idx
    ON mcp_client_grants (client_id, kind, value) WHERE revoked_at IS NULL;

-- D-08-7: the source allow-list, a NARROWING of the corpus data scope (not a
-- fourth grant kind). No active row = not source-restricted.
CREATE TABLE IF NOT EXISTS mcp_client_sources (
    client_id  TEXT        NOT NULL REFERENCES mcp_clients (client_id),
    source_id  TEXT        NOT NULL CHECK (source_id <> ''),
    added_at   TIMESTAMPTZ NOT NULL,
    added_by   TEXT        NOT NULL,
    removed_at TIMESTAMPTZ,
    removed_by TEXT,
    CONSTRAINT mcp_client_sources_remove_pair CHECK ((removed_at IS NULL) = (removed_by IS NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS mcp_client_sources_active_idx
    ON mcp_client_sources (client_id, source_id) WHERE removed_at IS NULL;

CREATE OR REPLACE FUNCTION reject_mcp_registry_delete()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION '% is history-keeping: % is forbidden', TG_TABLE_NAME, TG_OP
        USING ERRCODE = '55000';
END;
$$;

CREATE OR REPLACE FUNCTION reject_mcp_client_resurrection()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF OLD.state = 'revoked' AND NEW.state <> 'revoked' THEN
        RAISE EXCEPTION 'mcp_clients: a revoked client cannot leave the revoked state (register a new client)'
            USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS mcp_clients_reject_delete ON mcp_clients;
CREATE TRIGGER mcp_clients_reject_delete
BEFORE DELETE ON mcp_clients
FOR EACH ROW EXECUTE FUNCTION reject_mcp_registry_delete();

DROP TRIGGER IF EXISTS mcp_client_grants_reject_delete ON mcp_client_grants;
CREATE TRIGGER mcp_client_grants_reject_delete
BEFORE DELETE ON mcp_client_grants
FOR EACH ROW EXECUTE FUNCTION reject_mcp_registry_delete();

DROP TRIGGER IF EXISTS mcp_client_sources_reject_delete ON mcp_client_sources;
CREATE TRIGGER mcp_client_sources_reject_delete
BEFORE DELETE ON mcp_client_sources
FOR EACH ROW EXECUTE FUNCTION reject_mcp_registry_delete();

DROP TRIGGER IF EXISTS mcp_clients_no_resurrection ON mcp_clients;
CREATE TRIGGER mcp_clients_no_resurrection
BEFORE UPDATE ON mcp_clients
FOR EACH ROW EXECUTE FUNCTION reject_mcp_client_resurrection();
