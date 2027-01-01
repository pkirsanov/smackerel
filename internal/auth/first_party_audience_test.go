package auth

import "testing"

// TP-08-08 (allow-list half): a CLOSED POSITIVE set. The adversarial cases are
// the two wrong shapes an implementer reaches for: a negative filter that
// admits an unknown audience, and a set that drops "" and so locks out every
// legacy token.
func TestFirstPartyAudienceAllowed_ClosedPositiveSet_TP_08_08(t *testing.T) {
	for _, a := range []Audience{"", AudienceAPIBearer, AudienceBrowserSession} {
		if !FirstPartyAudienceAllowed(a) {
			t.Errorf("first-party audience %q refused: every existing session would be locked out", a)
		}
	}
	for _, a := range []Audience{"smackerel-mcp", "smackerel-mcp-other", "smackerel-future-audience", "SMACKEREL-API-BEARER", " ", "*", "smackerel-api-bearer "} {
		if FirstPartyAudienceAllowed(a) {
			t.Errorf("audience %q admitted at a first-party route", a)
		}
	}
	// A negative-form filter for the one MCP audience passes the MCP case and
	// the legacy case but admits an unknown audience; this proves the fixture
	// set discriminates the two forms.
	negative := func(a Audience) bool { return a != "smackerel-mcp" }
	if !negative("smackerel-future-audience") || FirstPartyAudienceAllowed("smackerel-future-audience") {
		t.Fatal("fixture does not discriminate a negative filter from the closed positive set")
	}
}
