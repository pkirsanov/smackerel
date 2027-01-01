// Spec 044 Scope 03 — PWA per-user session foundation.
//
// POST /v1/web/login is the entry-point handler that converts a per-user
// PASETO bearer token (or, in dev/test, the shared SMACKEREL_AUTH_TOKEN)
// into an `auth_token` HTTP-only cookie suitable for the PWA. After
// login, subsequent same-origin requests carry the cookie automatically;
// bearerAuthMiddleware accepts the cookie as a fallback for the
// Authorization header so the PWA does not have to attach `Authorization:
// Bearer ...` to every fetch.
//
// Discharges design.md §10.4 (cookie session model: HttpOnly + Secure +
// SameSite=Lax + Path=/) and unblocks the PWA discharge for spec 044
// FINALIZE-PREREQ-044-V7-001.
//
// Design intent:
//   - Production (AuthConfig.Enabled = true): client POSTs {token: "<paseto>"}
//     and the handler runs auth.VerifyAndParse + revocation.Cache lookup,
//     then sets the cookie to the wire token. Subsequent requests carry
//     the cookie.
//   - Dev/test (AuthConfig.Enabled = false): client POSTs {token: "<shared>"}
//     and the handler does a constant-time compare against
//     d.AuthToken, then sets the cookie. This preserves the existing
//     dev workflow (one shared token).
//   - Empty AuthToken in dev (no auth at all): the handler refuses
//     (400 unsupported_no_auth_token) — dev-mode bypass already lets all
//     traffic through, so a login flow is meaningless.
//
// SCN-AUTH-002 [PWA path] evidence: tests/e2e/auth/pwa_per_user_test.go
// exercises the full cookie roundtrip against a production-mode router
// + real PostgreSQL + real PASETO mint.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/smackerel/smackerel/internal/auth"
)

// webLoginRequest is the POST body shape accepted by /v1/web/login.
//
// In production the `token` field MUST be a PASETO v4.public wire token
// produced by the auth.IssueToken bootstrap or rotation path.
// In dev/test the `token` field MUST equal d.AuthToken (the shared token).
//
// The body is intentionally minimal: user_id is NEVER trusted from the
// request body — in production it comes from PASETO claims; in dev/test
// it is irrelevant because there is only one synthetic user.
type webLoginRequest struct {
	Token string `json:"token"`
}

// authCookieName is the single source of truth for the session cookie name.
const authCookieName = "auth_token"

// loginPath is the canonical login page URL (used for redirects and
// login-loop detection in next-sanitisation).
const loginPath = "/login"

// assistantLandingPath is the assistant front door (spec 100 SCOPE-02) — the
// default post-login / post-registration destination (Product Principle P2:
// the assistant is the intelligent front door; P9: design for restart). It is
// the memorable, public alias that GET /assistant 302-redirects to the served
// PWA assistant page. Only the EMPTY-next case defaults here; sanitizeNext's
// reject fallback stays "/" so the spec-057 open-redirect matrix is unchanged.
const assistantLandingPath = "/assistant"

// isFormContentType reports whether the request body is
// application/x-www-form-urlencoded (ignoring parameters / case).
func isFormContentType(r *http.Request) bool {
	ct := strings.ToLower(strings.TrimSpace(
		strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0]))
	return ct == "application/x-www-form-urlencoded"
}

// authCookie builds the session cookie. When clear is true the cookie
// is shaped for logout (empty value + MaxAge=-1); otherwise it carries
// the supplied token value. design.md §10.4 attributes are preserved.
func (d *Dependencies) authCookie(value string, clear bool) *http.Cookie {
	c := &http.Cookie{
		Name:     authCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   strings.EqualFold(d.Environment, "production"),
	}
	if clear {
		c.MaxAge = -1
	}
	return c
}

// loginAuthEnabled reports whether any login flow is available — either
// per-user PASETO (AuthConfig.Enabled) or the shared dev token.
func (d *Dependencies) loginAuthEnabled() bool {
	return d.AuthConfig.Enabled || d.AuthToken != ""
}

// webLoginResponse is the JSON body returned on successful login. The
// cookie is the load-bearing artifact; the JSON body is informational.
type webLoginResponse struct {
	UserID    string `json:"user_id,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// HandleWebLogin implements POST /v1/web/login.
//
// The route is registered OUTSIDE bearerAuthMiddleware in router.go
// because the login handler is the entry point — clients hit it
// without an existing session.
func (d *Dependencies) HandleWebLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}

	// Spec 057 Scope 3 — accept application/x-www-form-urlencoded in
	// addition to JSON. The JSON wire contract for existing spec 044
	// callers remains byte-for-byte identical. Branching is driven by
	// Content-Type; form-encoded requests get a 303 + cookie response,
	// JSON requests get the existing JSON body response.
	isForm := isFormContentType(r)

	// Reject requests when no auth token is configured at all (pure
	// dev-bypass mode). The login flow has nothing to validate against
	// in that case — the bearer middleware lets every request through.
	if d.AuthToken == "" && !d.AuthConfig.Enabled {
		if isForm {
			d.renderLoginError(w, r, "/", "Login is not available on this deployment.")
			return
		}
		writeError(w, http.StatusBadRequest, "unsupported_no_auth_token",
			"web login is not available when no auth token is configured (dev-bypass mode)")
		return
	}

	var (
		token              string
		nextRaw            string
		userID             string
		expiresAt          string
		credentialVerified bool
	)

	// Spec 070 — credential-path short-circuit. When the form posts
	// username + password (regardless of whether `token` is also
	// present), verify credentials against web_user_credentials and
	// on success set the cookie to the existing shared AuthToken.
	// When username/password are both empty, fall through to the
	// existing token-form path so machine clients are unchanged.
	if isForm {
		r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
		defer r.Body.Close()
		if err := r.ParseForm(); err != nil {
			d.renderLoginError(w, r, "/", "Could not read login form.")
			return
		}
		nextRaw = r.PostForm.Get("next")
		username := strings.TrimSpace(r.PostForm.Get("username"))
		password := r.PostForm.Get("password")
		if username != "" || password != "" {
			if d.WebCredentials == nil {
				d.renderLoginError(w, r, sanitizeNext(nextRaw), "Username/password login is not enabled on this deployment.")
				return
			}
			if username == "" || password == "" {
				d.renderLoginError(w, r, sanitizeNext(nextRaw), "Username and password are required.")
				return
			}
			if err := d.WebCredentials.VerifyAndTouch(r.Context(), username, password); err != nil {
				slog.Info("web credential login rejected",
					"kind", "web_login_credential_fail",
					"remote_addr", r.RemoteAddr,
					"username_len", len(username),
				)
				d.renderLoginError(w, r, sanitizeNext(nextRaw), "Invalid username or password.")
				return
			}
			// Credentials verified. Reuse the existing shared
			// AuthToken as the cookie value — same trust band as the
			// token-form path. Skip the token verify branch below.
			token = d.AuthToken
			userID = username
			credentialVerified = true
		} else {
			token = strings.TrimSpace(r.PostForm.Get("token"))
			if token == "" {
				d.renderLoginError(w, r, sanitizeNext(nextRaw), "Token is required.")
				return
			}
		}
	} else {
		// Limit body size — the request payload is a single short token.
		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		defer r.Body.Close()

		var req webLoginRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_json",
				"request body must be a JSON object with a single \"token\" field")
			return
		}
		req.Token = strings.TrimSpace(req.Token)
		if req.Token == "" {
			writeError(w, http.StatusBadRequest, "missing_token",
				"\"token\" field is required")
			return
		}
		token = req.Token
	}

	// Token-verify branch. When credentials were already verified above
	// the cookie value is the shared AuthToken and expiresAt stays empty
	// (the cookie itself has no Max-Age per existing semantics).
	if !credentialVerified {
		if d.AuthConfig.Enabled {
			// Production / per-user PASETO path.
			parsed, err := auth.VerifyAndParse(token, d.AuthVerifyOptions)
			if err == nil && !auth.FirstPartyAudienceAllowed(parsed.Audience) {
				// F-109-D3-REVERSE: an MCP-audience credential never opens a
				// first-party session; same generic failure as a bad token.
				err = auth.ErrFirstPartyAudience
			}
			if err != nil {
				if isForm {
					d.renderLoginError(w, r, sanitizeNext(nextRaw), "Invalid or expired token.")
					return
				}
				writeError(w, http.StatusUnauthorized, "invalid_token",
					"token failed validation")
				return
			}
			if d.RevocationCache != nil && d.RevocationCache.IsRevoked(parsed.TokenID) {
				if isForm {
					d.renderLoginError(w, r, sanitizeNext(nextRaw), "Invalid or expired token.")
					return
				}
				writeError(w, http.StatusUnauthorized, "revoked_token",
					"token has been revoked")
				return
			}
			userID = parsed.UserID
			expiresAt = parsed.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z")
		} else {
			// Dev/test shared-token path (constant-time compare).
			if subtle.ConstantTimeCompare([]byte(token), []byte(d.AuthToken)) != 1 {
				if isForm {
					d.renderLoginError(w, r, sanitizeNext(nextRaw), "Invalid or expired token.")
					return
				}
				writeError(w, http.StatusUnauthorized, "invalid_token",
					"token does not match shared dev token")
				return
			}
		}
	}

	// Set the auth_token cookie. design.md §10.4 cookie attributes:
	// HttpOnly (no JS access), SameSite=Lax (cross-site form posts
	// blocked, top-level GETs allowed), Path=/ (covers all API + UI).
	// Secure is set in production deployments (TLS) and dropped in
	// dev/test where the test stack runs over plain HTTP on
	// 127.0.0.1.
	http.SetCookie(w, d.authCookie(token, false))

	if isForm {
		// Spec 057 Scope 3 — server-side re-sanitisation of the hidden
		// `next` field. Client-supplied value is untrusted; defence in
		// depth on top of the GET-time sanitisation.
		dest := sanitizeNext(nextRaw)
		http.Redirect(w, r, dest, http.StatusSeeOther)
		return
	}

	writeJSON(w, http.StatusOK, webLoginResponse{
		UserID:    userID,
		ExpiresAt: expiresAt,
	})
}

// HandleWebLogout implements POST /v1/web/logout. It clears the
// auth_token cookie so the PWA can drop its session without keeping
// the token around. Logout is best-effort and idempotent — it always
// returns 200 to avoid leaking information about session presence.
func (d *Dependencies) HandleWebLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	http.SetCookie(w, d.authCookie("", true))
	// Spec 057 Scope 3 — form POSTs from the logout button redirect to
	// /login so the user lands on a usable page. JSON callers (spec 044
	// PWA contract) keep the existing JSON body response.
	if isFormContentType(r) {
		http.Redirect(w, r, loginPath, http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "logged_out"})
}

// renderLoginError re-renders the /login page with a non-revealing
// error banner and the supplied (already-sanitised) next value. Used
// by the form POST failure paths so the user can correct their token
// without losing the requested destination. The error message must
// NEVER include the offending token value (privacy / log-injection).
func (d *Dependencies) renderLoginError(w http.ResponseWriter, _ *http.Request, next, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusUnauthorized)
	data := loginPageData{
		AuthEnabled: d.loginAuthEnabled(),
		Next:        next,
		Error:       msg,
	}
	_ = loginTemplate.Execute(w, data)
}
