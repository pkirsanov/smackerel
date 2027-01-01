//go:build integration

// Spec 109 SCOPE-08 — the registry-backed MCP fixtures of the integration lane.
// Grants live in the REAL mcp_clients / mcp_client_grants / mcp_client_sources
// tables of the ephemeral test stack (never a mock of the database); a token is
// identity only.
package integration

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/pgreg"
	"github.com/smackerel/smackerel/internal/mcp/registry"
)

// mcpFixtureHashKey is the at-rest hashing key of the integration fixtures. The
// registry stores only HashToken(token, key); gate 1b binds by jti, not hash.
const mcpFixtureHashKey = "integration-mcp-at-rest-hashing-key"

// mcpProvisioner seeds registry rows for a test client.
func mcpProvisioner(pool *pgxpool.Pool) pgreg.Provisioner {
	return pgreg.Provisioner{DB: pool, HashKey: mcpFixtureHashKey}
}

// mcpRegistryStore is the production gate-1b resolver over the test pool.
func mcpRegistryStore(t *testing.T, pool *pgxpool.Pool) *registry.Store {
	t.Helper()
	w, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	s, err := registry.NewStore(pool, time.Now, w)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
