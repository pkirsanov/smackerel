// Package pgreg is the Postgres-backed mcptest.Provisioner of the integration
// and e2e lanes: clients and their grants are rows in the REAL registry tables
// of the ephemeral test stack (never a mock of the database). Fixtures seed the
// registry state directly, the way the other MCP fixtures seed graph and person
// rows, and write no ledger row; the operator path itself (registry.Store and
// the mcp command) is exercised by its own tests.
package pgreg

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
)

// Execer is the pgxpool surface the fixture needs.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Provisioner seeds registry rows through DB.
type Provisioner struct {
	DB Execer
	// HashKey is the at-rest hashing key the credential hash is computed under.
	HashKey string
}

func (p Provisioner) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 15*time.Second)
}

// Register implements mcptest.Provisioner. The display name is made unique per
// client so concurrent tests never collide on the live-name index.
func (p Provisioner) Register(t testing.TB, label string, spec mcptest.ClientSpec) string {
	t.Helper()
	raw, err := auth.GenerateTokenID()
	if err != nil {
		t.Fatalf("pgreg: GenerateTokenID: %v", err)
	}
	id := "mcpc_" + raw
	ctx, cancel := p.ctx()
	defer cancel()
	requested := make([]string, 0, len(spec.Toolsets))
	for _, ts := range spec.Toolsets {
		requested = append(requested, string(ts))
	}
	if _, err := p.DB.Exec(ctx, `INSERT INTO mcp_clients (client_id, display_name, inference_locality, requested_toolsets, state, registered_at, registered_by)
 VALUES ($1, $2, $3, $4, 'registered', $5, 'pgreg-fixture')`,
		id, label+"-"+raw[:8], string(spec.DeclaredLocality()), requested, time.Now().UTC()); err != nil {
		t.Fatalf("pgreg: register %s: %v", label, err)
	}
	return id
}

// Bind implements mcptest.Provisioner: it credentials the client (jti + keyed
// hash) and applies the spec's grants and sources.
func (p Provisioner) Bind(t testing.TB, clientID, tokenID, wireToken string, spec mcptest.ClientSpec) {
	t.Helper()
	hash, err := auth.HashToken(wireToken, p.HashKey)
	if err != nil {
		t.Fatalf("pgreg: HashToken: %v", err)
	}
	ctx, cancel := p.ctx()
	defer cancel()
	now := time.Now().UTC()
	if _, err := p.DB.Exec(ctx, `UPDATE mcp_clients SET state = 'credentialed', credential_token_id = $2, credential_hash = $3,
 credential_issued_at = $4, credential_expires_at = $5 WHERE client_id = $1 AND state = 'registered'`,
		clientID, tokenID, hash, now, now.Add(time.Hour)); err != nil {
		t.Fatalf("pgreg: credential %s: %v", clientID, err)
	}
	grant := func(kind, value string) {
		gid, gerr := auth.GenerateTokenID()
		if gerr != nil {
			t.Fatalf("pgreg: GenerateTokenID: %v", gerr)
		}
		if _, err := p.DB.Exec(ctx, `INSERT INTO mcp_client_grants (grant_id, client_id, kind, value, granted_at, granted_by)
 VALUES ($1, $2, $3, $4, $5, 'pgreg-fixture')`, gid, clientID, kind, value, now); err != nil {
			t.Fatalf("pgreg: grant %s %s to %s: %v", kind, value, clientID, err)
		}
	}
	for _, ts := range spec.Toolsets {
		grant("toolset", string(ts))
	}
	if spec.Corpus {
		grant("data-scope", string(capability.DataScopeCorpus))
	}
	if spec.RemoteGranted {
		grant("egress-class", string(capability.EgressRemote))
	}
	for _, s := range spec.Sources {
		if _, err := p.DB.Exec(ctx, `INSERT INTO mcp_client_sources (client_id, source_id, added_at, added_by) VALUES ($1, $2, $3, 'pgreg-fixture')`,
			clientID, s, now); err != nil {
			t.Fatalf("pgreg: source %s for %s: %v", s, clientID, err)
		}
	}
}
