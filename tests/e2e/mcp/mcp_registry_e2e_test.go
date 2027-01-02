//go:build e2e

// Spec 109 SCOPE-08 — registry-backed credentials for the live e2e lane.
//
// A credential is identity only; grants live in the REAL registry tables of the
// disposable stack (never a mock). The legacy scope vocabulary the older e2e
// tests were written in is translated here into registry rows, so the
// assertions of Scopes 01-05 stay byte-for-byte unchanged while the fixture
// moves to the model the core now enforces.
package mcp_e2e

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/pgreg"
)

// e2eHashKey is the at-rest hashing key of the fixture rows; gate 1b binds by
// jti, so it never has to match the stack's key.
const e2eHashKey = "e2e-mcp-fixture-hashing-key"

var (
	clientIDsMu sync.Mutex
	clientIDs   = map[string]string{}
)

// clientIDFor resolves a test label to the registry client id minted for it.
// An unknown label is returned unchanged.
func clientIDFor(label string) string {
	clientIDsMu.Lock()
	defer clientIDsMu.Unlock()
	if id, ok := clientIDs[label]; ok {
		return id
	}
	return label
}

// specFromLegacy maps the retired scope claims onto a registry grant set.
func specFromLegacy(scopes []string) mcptest.ClientSpec {
	var spec mcptest.ClientSpec
	for _, s := range scopes {
		switch s {
		case "mcp:data-corpus":
			spec = spec.WithCorpus()
		case "mcp:locality-remote-inference":
			spec = spec.Remote()
		case "mcp:egress-remote-inference":
			spec = spec.Granted()
		case "mcp:context":
			spec.Toolsets = append(spec.Toolsets, capability.ToolsetContext)
		case "mcp:memory-read":
			spec.Toolsets = append(spec.Toolsets, capability.ToolsetMemoryRead)
		case "mcp:person-context":
			spec.Toolsets = append(spec.Toolsets, capability.ToolsetPersonContext)
		case "mcp:graph-read":
			spec.Toolsets = append(spec.Toolsets, capability.ToolsetGraphRead)
		case "mcp:hospitality-read":
			spec.Toolsets = append(spec.Toolsets, capability.ToolsetHospitalityRead)
		default:
			// "mcp:source:<id>" narrows the client to a source allow-list row.
			if id, ok := strings.CutPrefix(s, "mcp:source:"); ok && id != "" {
				spec = spec.OnlySources(append(append([]string(nil), spec.Sources...), id)...)
			}
		}
	}
	return spec
}

// mint registers a client for label in the live stack's registry and returns a
// real identity-only credential bound to it. aud lets a test present the wrong
// audience; the registry row is the same.
func (l live) mint(t *testing.T, label string, aud auth.Audience, scopes ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, env(t, "DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect registry: %v", err)
	}
	defer pool.Close()
	spec := specFromLegacy(scopes)
	p := pgreg.Provisioner{DB: pool, HashKey: e2eHashKey}
	id := p.Register(t, label, spec)
	tokenID, err := auth.GenerateTokenID()
	if err != nil {
		t.Fatal(err)
	}
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: id, TokenID: tokenID, SigningKey: l.priv, KeyID: l.kid, TTL: time.Hour,
		Issuer: "smackerel", Now: time.Now, Audience: aud,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	p.Bind(t, id, tokenID, res.WireToken, spec)
	clientIDsMu.Lock()
	clientIDs[label] = id
	clientIDsMu.Unlock()
	return res.WireToken
}
