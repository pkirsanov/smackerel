package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeRegistryDB is the unit-lane stand-in for the database behind /mcp: it
// answers the registry's single per-request resolve statement for ONE credentialed
// client and accepts ledger INSERTs. The integration and e2e lanes use the real
// Postgres, never this.
type fakeRegistryDB struct {
	clientID, tokenID string
	toolsets          []string
	execs             int
}

var errFakeRegistry = errors.New("fakeRegistryDB: only the resolve statement and INSERT are supported")

func (f *fakeRegistryDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	f.execs++
	return pgconn.CommandTag{}, nil
}

func (f *fakeRegistryDB) Begin(context.Context) (pgx.Tx, error) { return nil, errFakeRegistry }

func (f *fakeRegistryDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errFakeRegistry
}

func (f *fakeRegistryDB) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	return fakeRow{f: f, asked: fmt.Sprint(args[0])}
}

type fakeRow struct {
	f     *fakeRegistryDB
	asked string
}

// Scan mirrors registry.resolveSQL's column order: client_id, inference_locality,
// state, credential_token_id, grants ("kind|value"), sources.
func (r fakeRow) Scan(dest ...any) error {
	if r.asked != r.f.clientID {
		return pgx.ErrNoRows
	}
	if len(dest) != 6 {
		return fmt.Errorf("fakeRow: resolve scans 6 columns, got %d", len(dest))
	}
	grants := make([]string, 0, len(r.f.toolsets))
	for _, t := range r.f.toolsets {
		grants = append(grants, "toolset|"+t)
	}
	tok := r.f.tokenID
	*(dest[0].(*string)) = r.f.clientID
	*(dest[1].(*string)) = "local-inference"
	*(dest[2].(*string)) = "credentialed"
	*(dest[3].(**string)) = &tok
	*(dest[4].(*[]string)) = grants
	*(dest[5].(*[]string)) = nil
	return nil
}

func bearerRequest(token string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}
