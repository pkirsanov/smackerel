// Package memreg is the in-memory authz.ClientResolver of the unit lanes. It is
// a fixture, not a second registry implementation: it holds exactly what
// registry.Store.Resolve returns, and the integration lane proves the real
// store against Postgres.
package memreg

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
)

// Registry is the in-memory registry.
type Registry struct {
	mu      sync.Mutex
	clients map[string]*memClient
	seq     int
	down    error
}

type memClient struct {
	tokenID string
	spec    mcptest.ClientSpec
	revoked bool
}

// New returns an empty registry.
func New() *Registry { return &Registry{clients: map[string]*memClient{}} }

// Register implements Provisioner.
func (m *Registry) Register(t testing.TB, label string, spec mcptest.ClientSpec) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := label
	if id == "" {
		id = "mem-client"
	}
	if _, taken := m.clients[id]; taken {
		t.Fatalf("mcptest: client %q is already registered", id)
	}
	m.clients[id] = &memClient{spec: spec}
	return id
}

// Bind implements Provisioner.
func (m *Registry) Bind(t testing.TB, clientID, tokenID, _ string, spec mcptest.ClientSpec) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.clients[clientID]
	if !ok {
		t.Fatalf("mcptest: bind for unknown client %q", clientID)
	}
	c.tokenID, c.spec = tokenID, spec
}

// Update mutates a client's grants, effective on its next request.
func (m *Registry) Update(clientID string, mutate func(*mcptest.ClientSpec)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.clients[clientID]; ok {
		mutate(&c.spec)
	}
}

// Revoke marks a client revoked, effective on its next request.
func (m *Registry) Revoke(clientID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.clients[clientID]; ok {
		c.revoked = true
	}
}

// SetUnavailable makes every Resolve fail with err (nil restores service).
func (m *Registry) SetUnavailable(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.down = err
}

// Resolve implements authz.ClientResolver.
func (m *Registry) Resolve(_ context.Context, clientID, tokenID string) (authz.ResolvedClient, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.down != nil {
		return authz.ResolvedClient{}, m.down
	}
	c, ok := m.clients[clientID]
	if !ok || c.revoked || c.tokenID == "" || c.tokenID != tokenID {
		return authz.ResolvedClient{}, authz.ErrClientNotActive
	}
	return ResolvedFromSpec(clientID, c.spec), nil
}

// ResolvedFromSpec maps a spec to the authorizer's registry snapshot.
func ResolvedFromSpec(clientID string, s mcptest.ClientSpec) authz.ResolvedClient {
	rc := authz.ResolvedClient{
		ClientID: clientID, Locality: s.DeclaredLocality(), Toolsets: append([]capability.ToolsetID(nil), s.Toolsets...),
		RemoteGranted: s.RemoteGranted, AllowedSources: append([]string(nil), s.Sources...),
	}
	if s.Corpus {
		rc.DataScopes = []capability.DataScope{capability.DataScopeCorpus}
	}
	return rc
}

// ErrDown is a ready-made registry outage for SetUnavailable.
var ErrDown = errors.New("mcptest: registry down")
