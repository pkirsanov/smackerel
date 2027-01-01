package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
)

const mcpAudienceUnderTest auth.Audience = "smackerel-mcp-under-test"

func issueWithAudience(t *testing.T, priv, kid, user string, aud auth.Audience) string {
	t.Helper()
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: user, TokenID: "tok-" + user, SigningKey: priv, KeyID: kid, TTL: time.Hour,
		Issuer: "smackerel", Now: time.Now, Audience: aud,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	return res.WireToken
}

// TP-08-08 (router half): a credential issued for the MCP audience is rejected
// at a first-party route with the existing generic 401 body, while a legacy
// no-aud token and both first-party audiences are still accepted.
func TestBearerAuth_RejectsMCPAudienceAcceptsFirstParty_TP_08_08(t *testing.T) {
	deps, priv, _ := newProductionAuthDeps(t)
	kid := deps.AuthConfig.SigningActiveKeyID
	reached := 0
	mw := deps.bearerAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached++
		w.WriteHeader(http.StatusOK)
	}))
	call := func(tok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/v1/auth/users", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		return rec
	}

	bad := call("v4.public.not-a-token")
	for name, aud := range map[string]auth.Audience{"mcp audience": mcpAudienceUnderTest, "unknown future audience": "smackerel-future-audience"} {
		rec := call(issueWithAudience(t, priv, kid, "mcp-"+strings.ReplaceAll(name, " ", "-"), aud))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, rec.Code)
		}
		if rec.Body.String() != bad.Body.String() {
			t.Errorf("%s: body %q differs from the generic bad-token body %q", name, rec.Body.String(), bad.Body.String())
		}
	}
	if reached != 0 {
		t.Fatalf("a non-first-party audience reached the handler %d time(s)", reached)
	}

	for name, aud := range map[string]auth.Audience{"legacy no aud": "", "api bearer": auth.AudienceAPIBearer, "browser session": auth.AudienceBrowserSession} {
		if rec := call(issueWithAudience(t, priv, kid, "fp-"+strings.ReplaceAll(name, " ", "-"), aud)); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", name, rec.Code)
		}
	}
	if reached != 3 {
		t.Fatalf("handler reached %d times, want 3 first-party tokens", reached)
	}
}

// TP-08-08 (web-login half): an MCP-audience credential never opens a browser
// session; a legacy token still does.
func TestWebLogin_RejectsMCPAudienceAcceptsLegacy_TP_08_08(t *testing.T) {
	deps, legacyToken, _ := newWebLoginDeps_Production(t)
	priv, kid := deps.AuthConfig.SigningActivePrivateKey, deps.AuthConfig.SigningActiveKeyID

	mcpTok := issueWithAudience(t, priv, kid, "mcp-client", mcpAudienceUnderTest)
	body, _ := json.Marshal(map[string]string{"token": mcpTok})
	rec := postWebLogin(t, deps, body)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "invalid_token") {
		t.Fatalf("mcp audience at web login: %d %s, want the existing 401 invalid_token", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "auth_token" {
			t.Fatalf("a session cookie was set for an MCP-audience credential: %v", c)
		}
	}

	ok := postWebLogin(t, deps, mustJSON(t, map[string]string{"token": legacyToken}))
	if ok.Code != http.StatusOK {
		t.Fatalf("legacy token at web login: %d %s", ok.Code, ok.Body.String())
	}
	bearer := issueWithAudience(t, priv, kid, "bearer-user", auth.AudienceAPIBearer)
	if r := postWebLogin(t, deps, mustJSON(t, map[string]string{"token": bearer})); r.Code != http.StatusOK {
		t.Fatalf("api-bearer audience at web login: %d", r.Code)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
