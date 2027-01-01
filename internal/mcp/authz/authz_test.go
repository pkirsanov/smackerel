package authz

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/refusal"
)

const testAudience auth.Audience = "smackerel-mcp-unit-audience"

func reqWithBearer(tok string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	return r
}

// TP-01-02 (T1) — a token from the REAL IssueToken path, which sets no aud, is
// rejected at /mcp by positive audience equality (SCN-109-002).
func TestVerify_LegacyNoAudBearerRejected_TP_01_02(t *testing.T) {
	fx := mcptest.NewFixture(t, testAudience)
	reg := newTestRegistry()
	v, err := NewVerifier(fx.VerifyOptions(), testAudience, reg)
	if err != nil {
		t.Fatal(err)
	}
	legacy := fx.MintWithScopes(t, "first-party-user", "", "corpus:read")

	// Adversarial relevance proof: the fixture really carries NO aud, so it
	// satisfies a negative-form filter. If this assertion ever stops holding,
	// the rejection below no longer discriminates positive from negative form.
	parsed, perr := auth.VerifyAndParse(legacy, fx.VerifyOptions())
	if perr != nil {
		t.Fatalf("fixture token must itself be a valid first-party token: %v", perr)
	}
	if parsed.Audience != "" {
		t.Fatalf("fixture aud=%q; a legacy token must carry none", parsed.Audience)
	}
	if !(parsed.Audience != "legacy") {
		t.Fatal("unreachable: a negative-form `aud != legacy` check must admit the no-aud token")
	}

	_, err = v.Verify(reqWithBearer(legacy))
	if !errors.Is(err, ErrWrongAudience) {
		t.Fatalf("legacy bearer: err=%v, want ErrWrongAudience (positive equality must reject a no-aud token)", err)
	}
	if got := Challenge(err); !strings.HasPrefix(got, "Bearer ") || !strings.Contains(got, `error="invalid_token"`) {
		t.Fatalf("challenge %q must be a Bearer invalid_token challenge", got)
	}

	// A token bound to ANOTHER audience (the first-party API bearer) is also
	// rejected: positive equality, not "any aud".
	for _, other := range []auth.Audience{auth.AudienceAPIBearer, auth.AudienceBrowserSession, "smackerel-mcp-other"} {
		if _, err := v.Verify(reqWithBearer(fx.Mint(t, "c", other))); !errors.Is(err, ErrWrongAudience) {
			t.Errorf("aud=%q: err=%v, want ErrWrongAudience", other, err)
		}
	}

	// Control: a correctly audience-bound token is admitted, so the rejections
	// above are not an artefact of a verifier that rejects everything.
	id, tok := fx.MintClient(t, reg, "client-7", mcptest.Local(capability.ToolsetContext).WithCorpus())
	cred, err := v.Verify(reqWithBearer(tok))
	if err != nil {
		t.Fatalf("MCP-audience token rejected: %v", err)
	}
	if cred.ClientID != id || !cred.HasToolset("context") || !cred.HasData("corpus") {
		t.Fatalf("credential not built from the registry: %+v", cred)
	}
}

func TestNewVerifier_RefusesEmptyAudience(t *testing.T) {
	fx := mcptest.NewFixture(t, testAudience)
	if _, err := NewVerifier(fx.VerifyOptions(), "", newTestRegistry()); err == nil {
		t.Fatal("an empty required audience would admit every legacy token and must be refused")
	}
	if _, err := NewVerifier(fx.VerifyOptions(), testAudience, nil); err == nil {
		t.Fatal("a verifier with no registry has no grant source and must be refused")
	}
}

func TestVerify_MissingAndMalformedAndForeignKey(t *testing.T) {
	fx := mcptest.NewFixture(t, testAudience)
	v, _ := NewVerifier(fx.VerifyOptions(), testAudience, newTestRegistry())
	for name, r := range map[string]*http.Request{
		"no header":    reqWithBearer(""),
		"basic scheme": func() *http.Request { r := reqWithBearer(""); r.Header.Set("Authorization", "Basic abc"); return r }(),
		"empty bearer": func() *http.Request { r := reqWithBearer(""); r.Header.Set("Authorization", "Bearer   "); return r }(),
	} {
		if _, err := v.Verify(r); !errors.Is(err, ErrMissingCredential) {
			t.Errorf("%s: err=%v, want ErrMissingCredential", name, err)
		}
	}
	if _, err := v.Verify(reqWithBearer("v4.public.not-a-token")); !errors.Is(err, ErrInvalidCredential) {
		t.Errorf("garbage token: want ErrInvalidCredential")
	}
	// Correct audience, but signed by a key the server does not trust.
	other := mcptest.NewFixture(t, testAudience)
	if _, err := v.Verify(reqWithBearer(other.Mint(t, "x", testAudience))); !errors.Is(err, ErrInvalidCredential) {
		t.Errorf("foreign-key token with the right aud must not verify: %v", err)
	}
	// The cookie and query string are never credential carriers.
	r := reqWithBearer("")
	r.AddCookie(&http.Cookie{Name: "session", Value: fx.Mint(t, "x", testAudience)})
	if _, err := v.Verify(r); !errors.Is(err, ErrMissingCredential) {
		t.Errorf("a cookie must not authenticate an /mcp request: %v", err)
	}
}

// TP-01-03 (static half) — authz and transport hold no session, connection or
// cookie machinery that could be consulted for authorization.
func TestNoSessionStateInAuthPath_TP_01_03(t *testing.T) {
	for _, f := range []string{"authz.go", "../transport/transport.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		for _, banned := range []string{"Session", "session", "Cookie(", ".Cookies(", "sync.Map", "RemoteAddr", "Mcp-Session-Id"} {
			// "Mcp-Session-Id" may appear only in a comment explaining its absence.
			for _, line := range strings.Split(src, "\n") {
				if strings.Contains(line, banned) && !strings.HasPrefix(strings.TrimSpace(line), "//") {
					t.Errorf("%s: non-comment line uses %q: %s", f, banned, strings.TrimSpace(line))
				}
			}
		}
	}
}

func desc(id capability.ToolID, ts capability.ToolsetID, data []capability.DataScope, egress capability.EgressClass, ready bool) capability.Descriptor {
	return capability.Descriptor{
		ID: id, Toolset: ts, RequiredData: data, Egress: egress,
		Readiness: func(context.Context) capability.Readiness {
			return capability.Readiness{Available: ready, Reason: map[bool]string{true: "", false: "blocked finding"}[ready]}
		},
	}
}

// Gate order is itself a security property (design §5).
func TestAuthorize_GateOrder(t *testing.T) {
	manifest := []capability.Descriptor{
		desc("smackerel_daily_brief", capability.ToolsetContext, nil, capability.EgressLocal, true),
		desc("smackerel_recall", capability.ToolsetMemoryRead, []capability.DataScope{capability.DataScopeCorpus}, capability.EgressLocal, true),
		desc("smackerel_guesthost_context", capability.ToolsetHospitalityRead, nil, capability.EgressLocal, false),
	}
	ctx := context.Background()

	// Gate 2: no memory-read toolset => MethodNotFound / unauthorized-toolset.
	c := Credential{ClientID: "c1", Toolsets: []capability.ToolsetID{"context"}, Locality: capability.EgressLocal}
	if d := Authorize(ctx, manifest, c, "smackerel_recall"); d.Disposition != MethodNotFound || d.Token != refusal.UnauthorizedToolset {
		t.Fatalf("gate 2: %+v", d)
	}
	// Gate 2 (data scope): toolset granted, corpus data scope missing.
	c.Toolsets = append(c.Toolsets, "memory-read")
	if d := Authorize(ctx, manifest, c, "smackerel_recall"); d.Disposition != MethodNotFound || d.Token != refusal.UnauthorizedToolset {
		t.Fatalf("data-scope gate must read as Case A: %+v", d)
	}
	c.DataScopes = []capability.DataScope{capability.DataScopeCorpus}
	if d := Authorize(ctx, manifest, c, "smackerel_recall"); d.Disposition != Allow {
		t.Fatalf("fully granted: %+v", d)
	}
	// Gate 3: granted but unavailable => MethodNotFound / capability-unavailable.
	c.Toolsets = append(c.Toolsets, "hospitality-read")
	if d := Authorize(ctx, manifest, c, "smackerel_guesthost_context"); d.Disposition != MethodNotFound || d.Token != refusal.CapabilityUnavailable {
		t.Fatalf("gate 3: %+v", d)
	}
	// Gate 4: remote-declared client, no grant => EgressDenied, ONLY for a tool
	// that passed gates 2 and 3.
	c.Locality = capability.EgressRemote
	if d := Authorize(ctx, manifest, c, "smackerel_recall"); d.Disposition != EgressDenied || d.Token != refusal.UnauthorizedEgressClass {
		t.Fatalf("gate 4: %+v", d)
	}
	// Order: a remote client WITHOUT the toolset must still see gate 2's Case A,
	// never an egress envelope that would reveal the tool exists.
	bare := Credential{ClientID: "c2", Locality: capability.EgressRemote}
	if d := Authorize(ctx, manifest, bare, "smackerel_recall"); d.Disposition != MethodNotFound {
		t.Fatalf("egress envelope leaked the existence of an ungranted tool: %+v", d)
	}
	c.RemoteGranted = true
	if d := Authorize(ctx, manifest, c, "smackerel_recall"); d.Disposition != Allow {
		t.Fatalf("granted remote: %+v", d)
	}
	// A name in no manifest is protocol method-not-found.
	if d := Authorize(ctx, manifest, c, "totally.nonexistent"); d.Disposition != MethodNotFound {
		t.Fatalf("nonexistent: %+v", d)
	}
}

func TestList_PureAndOrderPreserving(t *testing.T) {
	m := []capability.Descriptor{
		desc("smackerel_active_topics", capability.ToolsetContext, nil, capability.EgressLocal, true),
		desc("smackerel_daily_brief", capability.ToolsetContext, nil, capability.EgressLocal, true),
		desc("smackerel_recall", capability.ToolsetMemoryRead, []capability.DataScope{capability.DataScopeCorpus}, capability.EgressLocal, true),
	}
	c := Credential{Toolsets: []capability.ToolsetID{"context"}}
	got := List(context.Background(), m, c)
	if len(got) != 2 || got[0].ID != "smackerel_active_topics" || got[1].ID != "smackerel_daily_brief" {
		t.Fatalf("List = %+v", got)
	}
	got2 := List(context.Background(), m, c)
	if len(got2) != len(got) || got2[0].ID != got[0].ID {
		t.Fatal("List is not a pure function of its inputs")
	}
}

func TestEgressEnvelope_ScopeMinimizedAndValid(t *testing.T) {
	env, err := EgressEnvelope("cli-7", "smackerel_recall")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(env, "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "observed:") || !strings.HasPrefix(lines[3], "reference:") {
		t.Fatalf("envelope shape: %q", env)
	}
	for _, leak := range []string{"graph-read", "person-context", "hospitality", "memory-read"} {
		if strings.Contains(env, leak) {
			t.Errorf("envelope publishes catalog entry %q", leak)
		}
	}
}

// bigContextManifest is a manifest large enough that Go's randomized map
// iteration reorders it with certainty (n! orderings, n=200).
func bigContextManifest(n int) []capability.Descriptor {
	ds := make([]capability.Descriptor, 0, n)
	for i := 0; i < n; i++ {
		ds = append(ds, capability.Descriptor{
			ID:        capability.ToolID("smackerel_t" + string(rune('a'+i/26)) + string(rune('a'+i%26))),
			Toolset:   capability.ToolsetContext,
			Readiness: func(context.Context) capability.Readiness { return capability.Readiness{Available: true} },
		})
	}
	return ds
}

func ids(ds []capability.Descriptor) string {
	var b strings.Builder
	for _, d := range ds {
		b.WriteString(string(d.ID))
		b.WriteByte(',')
	}
	return b.String()
}

// TP-02-02 (T2) — repeated List calls with the same credential, each as if from
// a distinct connection (no state is shared between calls), are identical and
// equal to manifest order. The adversarial arm proves the fixture is large
// enough to catch a range-over-map implementation: that implementation, run
// against the same manifest, yields several different orders.
func TestList_ByteIdenticalAcrossCalls_AdversarialAgainstMapIteration_TP_02_02(t *testing.T) {
	m := bigContextManifest(200)
	cred := Credential{ClientID: "client-a", Toolsets: []capability.ToolsetID{capability.ToolsetContext}}
	want := ids(m)
	for i := 0; i < 100; i++ {
		if got := ids(List(context.Background(), m, cred)); got != want {
			t.Fatalf("call %d: List order differs from the manifest order", i)
		}
	}

	listViaMap := func() string {
		byName := map[capability.ToolID]capability.Descriptor{}
		for _, d := range m {
			byName[d.ID] = d
		}
		out := make([]capability.Descriptor, 0, len(m))
		for _, d := range byName { // the natural, WRONG implementation
			out = append(out, d)
		}
		return ids(out)
	}
	distinct := map[string]bool{}
	for i := 0; i < 20; i++ {
		distinct[listViaMap()] = true
	}
	if len(distinct) < 2 {
		t.Fatal("fixture is not adversarial: a range-over-map listing produced one order in 20 tries")
	}
}

// DoD "List consults only the per-request credential": the discovery-path
// functions reference nothing but their arguments — no session, connection,
// cache, clock, environment or sync primitive — verified on the AST.
func TestDiscoveryPath_ReadsOnlyThePerRequestCredential(t *testing.T) {
	af, err := parser.ParseFile(token.NewFileSet(), "authz.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	bannedPkgs := map[string]bool{"sync": true, "os": true, "http": true, "time": true, "atomic": true}
	bannedWords := []string{"session", "conn", "cache", "snapshot", "global"}
	checked := map[string]bool{}
	for _, decl := range af.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || (fd.Name.Name != "List" && fd.Name.Name != "visible" && fd.Name.Name != "GrantedStatuses") {
			continue
		}
		checked[fd.Name.Name] = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && bannedPkgs[id.Name] {
					t.Errorf("%s uses %s.%s", fd.Name.Name, id.Name, x.Sel.Name)
				}
			case *ast.MapType:
				t.Errorf("%s declares a map: iteration order is not deterministic", fd.Name.Name)
			case *ast.Ident:
				low := strings.ToLower(x.Name)
				for _, w := range bannedWords {
					if strings.Contains(low, w) {
						t.Errorf("%s references %q", fd.Name.Name, x.Name)
					}
				}
			}
			return true
		})
	}
	for _, n := range []string{"List", "visible", "GrantedStatuses"} {
		if !checked[n] {
			t.Errorf("did not find %s to verify", n)
		}
	}
}

func TestGrantedStatuses_OnlyGrantedToolsAreReported(t *testing.T) {
	m := []capability.Descriptor{
		{ID: "smackerel_daily_brief", Toolset: capability.ToolsetContext,
			Readiness: func(context.Context) capability.Readiness { return capability.Readiness{Available: true} }},
		{ID: "smackerel_recall", Toolset: capability.ToolsetMemoryRead, RequiredData: []capability.DataScope{capability.DataScopeCorpus},
			Readiness: func(context.Context) capability.Readiness { return capability.Readiness{Available: true} }},
		{ID: "smackerel_guesthost_context", Toolset: capability.ToolsetHospitalityRead,
			Readiness: func(context.Context) capability.Readiness { return capability.Readiness{Reason: "blocked"} }},
	}
	// memory-read granted WITHOUT the corpus data scope, hospitality not granted.
	c := Credential{Toolsets: []capability.ToolsetID{capability.ToolsetContext, capability.ToolsetMemoryRead}}
	got := GrantedStatuses(context.Background(), m, c)
	if len(got) != 1 || got[0].ID != "smackerel_daily_brief" || !got[0].Available {
		t.Fatalf("statuses = %+v; ungranted / data-scope-denied tools must be absent (no existence oracle)", got)
	}
	c.DataScopes = []capability.DataScope{capability.DataScopeCorpus}
	c.Toolsets = append(c.Toolsets, capability.ToolsetHospitalityRead)
	got = GrantedStatuses(context.Background(), m, c)
	if len(got) != 3 || got[2].Available {
		t.Fatalf("statuses = %+v; a granted-but-unready tool must be reported as unavailable", got)
	}
}
