package auth

import (
	"testing"
	"time"
)

// TP-01-01 — spec 109 SCOPE-01 / F-109-004. IssueToken must emit an `aud`
// claim when an Audience is supplied, the previously-unwired Audience type
// must round-trip through issuance and VerifyAndParse, and a token minted
// WITHOUT an audience must still carry none (legacy wire shape unchanged).
func TestIssueToken_AudienceRoundTrip_TP_01_01(t *testing.T) {
	priv, _ := GenerateSigningKeypair()
	pub := publicHexFromPrivateHexT(t, priv)
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	verify := VerifyOptions{
		ActivePublicKey:    pub,
		ActiveKeyID:        "kid-mcp",
		Issuer:             "smackerel-test",
		ClockSkewTolerance: 30 * time.Second,
		Now:                clock,
	}
	mint := func(aud Audience) ParsedToken {
		t.Helper()
		issued, err := IssueToken(IssueOptions{
			UserID: "client-7", TokenID: "tok-1", SigningKey: priv, KeyID: "kid-mcp",
			TTL: time.Hour, Issuer: "smackerel-test", Now: clock,
			Scopes: []string{"mcp:context"}, Audience: aud,
		})
		if err != nil {
			t.Fatalf("IssueToken(aud=%q): %v", aud, err)
		}
		parsed, err := VerifyAndParse(issued.WireToken, verify)
		if err != nil {
			t.Fatalf("VerifyAndParse(aud=%q): %v", aud, err)
		}
		return parsed
	}

	const mcpAud Audience = "smackerel-mcp-test-audience"
	if got := mint(mcpAud).Audience; got != mcpAud {
		t.Fatalf("aud round-trip: got %q, want %q", got, mcpAud)
	}
	// The existing, previously-unwired constants must also round-trip, which
	// is what "the Audience type is wired to issuance" means.
	for _, a := range []Audience{AudienceBrowserSession, AudienceAPIBearer} {
		if got := mint(a).Audience; got != a {
			t.Errorf("Audience %q did not round-trip through issuance, got %q", a, got)
		}
	}
	// Adversarial control: no Audience option => no aud claim at all. If
	// IssueToken defaulted an audience, the legacy-bearer rejection test
	// (TP-01-02) would be vacuous.
	if got := mint("").Audience; got != "" {
		t.Fatalf("a token minted without an Audience carries aud=%q; legacy tokens must carry none", got)
	}
}
