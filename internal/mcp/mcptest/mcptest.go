// Package mcptest holds fixtures shared by the spec 109 MCP tests. It is
// imported only from _test.go files and from the e2e/integration lanes; no
// production package depends on it.
package mcptest

import (
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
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

// Mint issues a REAL token through auth.IssueToken. aud=="" reproduces the
// legacy first-party issuance path exactly (no aud claim).
func (f Fixture) Mint(t testing.TB, clientID string, aud auth.Audience, scopes ...string) string {
	t.Helper()
	id, err := auth.GenerateTokenID()
	if err != nil {
		t.Fatalf("GenerateTokenID: %v", err)
	}
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: clientID, TokenID: id, SigningKey: f.Priv, KeyID: f.KeyID,
		TTL: time.Hour, Issuer: f.Issuer, Now: f.Now, Scopes: scopes, Audience: aud,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	return res.WireToken
}
