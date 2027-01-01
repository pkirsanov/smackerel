// Package mcptest holds fixtures shared by the spec 109 MCP tests. It is
// imported only from _test.go files and from the e2e/integration lanes; no
// production package depends on it.
//
// Grants are NOT token claims (design section 10.2): a credential is identity
// only and every grant lives in the client registry. So the fixture has two
// halves. Fixture mints identity tokens through the REAL auth.IssueToken, and a
// Provisioner puts the matching client and grants in a registry: a memreg.Registry
// (an in-memory authz.ClientResolver, unit lanes) or a Postgres-backed one in
// the integration/e2e lanes (never a mock of the database). MemRegistry lives in
// the memreg sub-package because it implements authz.ClientResolver, and authz's
// own tests import this package (an import cycle otherwise).
package mcptest

import (
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/capability"
)

// Fixture is a disposable signing identity plus a minting helper.
type Fixture struct {
	Priv, Pub string
	KeyID     string
	Issuer    string
	Audience  auth.Audience
	Now       func() time.Time
}

// NewFixture generates a throwaway Ed25519 keypair. The audience is supplied
// by the caller: no test fixture invents a production audience.
func NewFixture(t testing.TB, audience auth.Audience) Fixture {
	t.Helper()
	priv, pub := auth.GenerateSigningKeypair()
	return Fixture{Priv: priv, Pub: pub, KeyID: "mcp-test-kid", Issuer: "smackerel", Audience: audience, Now: time.Now}
}

// VerifyOptions is what the production verifier would be built from.
func (f Fixture) VerifyOptions() auth.VerifyOptions {
	return auth.VerifyOptions{
		ActivePublicKey: f.Pub, ActiveKeyID: f.KeyID, Issuer: f.Issuer,
		ClockSkewTolerance: 30 * time.Second, Now: f.Now,
	}
}

func (f Fixture) mint(t testing.TB, subject, tokenID string, aud auth.Audience, scopes []string) string {
	t.Helper()
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: subject, TokenID: tokenID, SigningKey: f.Priv, KeyID: f.KeyID,
		TTL: time.Hour, Issuer: f.Issuer, Now: f.Now, Scopes: scopes, Audience: aud,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	return res.WireToken
}

func newTokenID(t testing.TB) string {
	t.Helper()
	id, err := auth.GenerateTokenID()
	if err != nil {
		t.Fatalf("GenerateTokenID: %v", err)
	}
	return id
}

// Mint issues an IDENTITY-ONLY token through auth.IssueToken: subject, a fresh
// jti, the given audience and no scope claim. aud=="" reproduces the legacy
// first-party issuance path exactly (no aud claim). It carries no grant, and
// nothing in a token can: use MintClient for a client that has grants.
func (f Fixture) Mint(t testing.TB, subject string, aud auth.Audience) string {
	t.Helper()
	return f.mint(t, subject, newTokenID(t), aud, nil)
}

// MintWithScopes issues an identity token that ALSO carries scope claims. It
// exists for the tests that prove scope claims are inert (TP-08-03: a token
// carrying mcp:* claims but no registry grant sees nothing that needs a grant).
// A test must never use it to grant anything.
func (f Fixture) MintWithScopes(t testing.TB, subject string, aud auth.Audience, scopes ...string) string {
	t.Helper()
	return f.mint(t, subject, newTokenID(t), aud, scopes)
}

// MintBound issues an identity token for a given subject and jti with the
// fixture's MCP audience, for registries that bind a credential to a jti.
func (f Fixture) MintBound(t testing.TB, subject, tokenID string) string {
	t.Helper()
	return f.mint(t, subject, tokenID, f.Audience, nil)
}

// ClientSpec describes what a test client has been granted in the registry.
type ClientSpec struct {
	// Locality is the operator-declared inference locality. Zero means local.
	Locality capability.EgressClass
	Toolsets []capability.ToolsetID
	// Corpus is the corpus data-scope grant.
	Corpus bool
	// RemoteGranted is the per-client remote-inference grant.
	RemoteGranted bool
	// Sources is the source allow-list (empty = not restricted).
	Sources []string
}

// DeclaredLocality returns the declared locality, defaulting to local.
func (s ClientSpec) DeclaredLocality() capability.EgressClass { return s.locality() }

// Local returns a spec with the given toolsets, declared local.
func Local(toolsets ...capability.ToolsetID) ClientSpec { return ClientSpec{Toolsets: toolsets} }

// WithCorpus returns a copy with the corpus data scope granted.
func (s ClientSpec) WithCorpus() ClientSpec { s.Corpus = true; return s }

// Remote returns a copy declared remote-inference.
func (s ClientSpec) Remote() ClientSpec { s.Locality = capability.EgressRemote; return s }

// Granted returns a copy that also holds the remote-inference grant.
func (s ClientSpec) Granted() ClientSpec { s.RemoteGranted = true; return s }

// OnlySources returns a copy restricted to the named sources.
func (s ClientSpec) OnlySources(ids ...string) ClientSpec { s.Sources = ids; return s }

func (s ClientSpec) locality() capability.EgressClass {
	if s.Locality == "" {
		return capability.EgressLocal
	}
	return s.Locality
}

// MintClientWithScopes is MintClient plus scope claims on the token. It exists
// ONLY so a test can prove the claims are inert: a scope claim is never a grant.
func (f Fixture) MintClientWithScopes(t testing.TB, p Provisioner, label string, spec ClientSpec, scopes ...string) (clientID, token string) {
	t.Helper()
	clientID = p.Register(t, label, spec)
	tokenID := newTokenID(t)
	token = f.mint(t, clientID, tokenID, f.Audience, scopes)
	p.Bind(t, clientID, tokenID, token, spec)
	return clientID, token
}

// Provisioner places a client and its grants in a registry. Register returns
// the client id the registry assigns; Bind credentials it (binding the jti) and
// applies the grants.
type Provisioner interface {
	Register(t testing.TB, label string, spec ClientSpec) (clientID string)
	Bind(t testing.TB, clientID, tokenID, wireToken string, spec ClientSpec)
}

// MintClient registers a client with the spec's grants and returns its id and a
// real MCP-audience credential bound to it.
func (f Fixture) MintClient(t testing.TB, p Provisioner, label string, spec ClientSpec) (clientID, token string) {
	t.Helper()
	clientID = p.Register(t, label, spec)
	tokenID := newTokenID(t)
	token = f.mint(t, clientID, tokenID, f.Audience, nil)
	p.Bind(t, clientID, tokenID, token, spec)
	return clientID, token
}
