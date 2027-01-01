package authz

import (
	"context"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
)

// testRegistry is the in-package authz.ClientResolver. authz's own tests cannot
// import mcptest/memreg (it imports authz), so this holds the same shape: what
// registry.Store.Resolve would return for a credentialed client.
type testRegistry struct {
	clients map[string]*testClient
	down    error
}

type testClient struct {
	tokenID string
	spec    mcptest.ClientSpec
	revoked bool
}

func newTestRegistry() *testRegistry { return &testRegistry{clients: map[string]*testClient{}} }

func (r *testRegistry) Register(t testing.TB, label string, spec mcptest.ClientSpec) string {
	if _, dup := r.clients[label]; dup {
		t.Fatalf("client %q already registered", label)
	}
	r.clients[label] = &testClient{spec: spec}
	return label
}

func (r *testRegistry) Bind(t testing.TB, clientID, tokenID, _ string, spec mcptest.ClientSpec) {
	c, ok := r.clients[clientID]
	if !ok {
		t.Fatalf("bind for unknown client %q", clientID)
	}
	c.tokenID, c.spec = tokenID, spec
}

func (r *testRegistry) Resolve(_ context.Context, clientID, tokenID string) (ResolvedClient, error) {
	if r.down != nil {
		return ResolvedClient{}, r.down
	}
	c, ok := r.clients[clientID]
	if !ok || c.revoked || c.tokenID == "" || c.tokenID != tokenID {
		return ResolvedClient{}, ErrClientNotActive
	}
	return resolvedFromSpec(clientID, c.spec), nil
}

func resolvedFromSpec(clientID string, s mcptest.ClientSpec) ResolvedClient {
	rc := ResolvedClient{
		ClientID: clientID, Locality: s.DeclaredLocality(), Toolsets: append([]capability.ToolsetID(nil), s.Toolsets...),
		RemoteGranted: s.RemoteGranted, AllowedSources: append([]string(nil), s.Sources...),
	}
	if s.Corpus {
		rc.DataScopes = []capability.DataScope{capability.DataScopeCorpus}
	}
	return rc
}
