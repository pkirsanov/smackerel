package opcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/mcptest"
	"github.com/smackerel/smackerel/internal/mcp/mcptest/memreg"
	"github.com/smackerel/smackerel/internal/mcp/registry"
)

const testAud auth.Audience = "smackerel-mcp-opcli-test"

// fakeStore is the unit-lane Store. The real transactional behaviour (ledger
// row in the same tx, idempotence, confirmation) is proved against Postgres in
// the integration lane; this fake drives the command layer's output, exit codes
// and credential handling.
type fakeStore struct {
	views     map[string]registry.View
	credRec   *registry.CredentialRecord
	grantErr  error
	grantCall registry.GrantInput
}

func (f *fakeStore) Register(_ context.Context, in registry.RegisterInput) (registry.Client, error) {
	c := registry.Client{ID: "mcpc_test", DisplayName: in.DisplayName, Locality: in.Locality, RequestedToolsets: in.RequestedToolsets,
		State: registry.StateRegistered, RegisteredAt: time.Unix(0, 0), RegisteredBy: in.By}
	f.views = map[string]registry.View{c.ID: {Client: c, Display: registry.DisplayRegistered}}
	return c, nil
}
func (f *fakeStore) Credentialize(_ context.Context, _ string, rec registry.CredentialRecord) error {
	f.credRec = &rec
	return nil
}
func (f *fakeStore) RevokeClient(context.Context, string, string, string) (bool, error) {
	return true, nil
}
func (f *fakeStore) Get(_ context.Context, id string) (registry.View, error) {
	v, ok := f.views[id]
	if !ok {
		return registry.View{}, registry.ErrNotFound
	}
	return v, nil
}
func (f *fakeStore) List(context.Context) ([]registry.View, error) { return nil, nil }
func (f *fakeStore) ResolveForView(context.Context, string) (authz.ResolvedClient, string, error) {
	return authz.ResolvedClient{}, "", errors.New("unused")
}
func (f *fakeStore) GrantAdd(_ context.Context, in registry.GrantInput) (bool, error) {
	f.grantCall = in
	return f.grantErr == nil, f.grantErr
}
func (f *fakeStore) GrantRevoke(context.Context, string, authz.GrantKind, string, string) error {
	return nil
}
func (f *fakeStore) SourceAdd(context.Context, string, string, string) (bool, error) {
	return true, nil
}
func (f *fakeStore) SourceRemove(context.Context, string, string, string) error { return nil }

func testMint(t *testing.T) (MintInput, mcptest.Fixture) {
	t.Helper()
	fx := mcptest.NewFixture(t, testAud)
	return MintInput{Audience: testAud, TTL: 8760 * time.Hour, SigningKey: fx.Priv, KeyID: fx.KeyID, Issuer: fx.Issuer,
		HashKey: "unit-test-hash-key", Now: time.Now}, fx
}

func testEnv(t *testing.T, s Store) (Env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	in, _ := testMint(t)
	var out, errb bytes.Buffer
	return Env{Store: s, Operator: "smackerel-cli@test", Mint: in, Stdout: &out, Stderr: &errb, Launcher: "./smackerel.sh mcp"}, &out, &errb
}

// TP-08-02: the issuance path sets aud to the resolved MCP audience, binds
// sub/jti to the stored credential record, carries NO scope claim, takes its
// lifetime from the input, and refuses an empty audience or lifetime. A legacy
// token minted the `auth enroll` way (no audience) still dies at gate 1.
func TestMint_AudienceJtiNoScopeTTL_AndLegacyTokenRejected_TP_08_02(t *testing.T) {
	in, fx := testMint(t)
	in.ClientID = "mcpc_abc"
	m, err := Mint(in)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := auth.VerifyAndParse(m.WireToken, fx.VerifyOptions())
	if err != nil {
		t.Fatalf("minted token must verify under the signing key: %v", err)
	}
	if parsed.Audience != testAud {
		t.Errorf("aud = %q, want the resolved MCP audience %q", parsed.Audience, testAud)
	}
	if parsed.UserID != "mcpc_abc" || parsed.TokenID != m.TokenID || m.TokenID == "" {
		t.Errorf("sub/jti = %q/%q, want client id / returned token id %q", parsed.UserID, parsed.TokenID, m.TokenID)
	}
	if len(parsed.Scopes) != 0 {
		t.Errorf("minted token carries scope claims %v: a scope is never a grant", parsed.Scopes)
	}
	if got := m.ExpiresAt.Sub(m.IssuedAt); got != in.TTL {
		t.Errorf("lifetime = %v, want the input TTL %v", got, in.TTL)
	}
	if m.Hash == "" || strings.Contains(m.Hash, m.WireToken) {
		t.Errorf("hash %q must be a keyed digest, not the token", m.Hash)
	}
	if want, _ := auth.HashToken(m.WireToken, in.HashKey); want != m.Hash {
		t.Error("the stored hash is not HashToken(token, at-rest key)")
	}

	for name, mut := range map[string]func(*MintInput){
		"empty audience": func(i *MintInput) { i.Audience = "" },
		"zero ttl":       func(i *MintInput) { i.TTL = 0 },
		"no client":      func(i *MintInput) { i.ClientID = "" },
		"no signing key": func(i *MintInput) { i.SigningKey = "" },
		"no hash key":    func(i *MintInput) { i.HashKey = "" },
		"no clock":       func(i *MintInput) { i.Now = nil },
	} {
		bad := in
		mut(&bad)
		if _, err := Mint(bad); err == nil {
			t.Errorf("%s: Mint accepted a default-shaped input", name)
		}
	}

	// The legacy path: auth.IssueToken with no Audience, exactly what
	// `auth enroll|rotate` mint. Gate 1 rejects it (positive audience equality).
	reg := memreg.New()
	v, err := authz.NewVerifier(fx.VerifyOptions(), testAud, reg)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := auth.IssueToken(auth.IssueOptions{UserID: "mcpc_abc", TokenID: "jti-legacy", SigningKey: fx.Priv, KeyID: fx.KeyID,
		TTL: time.Hour, Issuer: fx.Issuer, Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+legacy.WireToken)
	if _, err := v.Verify(r); !errors.Is(err, authz.ErrWrongAudience) {
		t.Fatalf("legacy (auth enroll shaped) token at gate 1: err=%v, want ErrWrongAudience", err)
	}
}

// TP-08-10 (unit half): the wire token is on stdout exactly once, never on
// stderr, never in slog output, never in the record handed to the registry, and
// never in show/list output.
func TestIssue_ShowOnce_TokenNeverElsewhere_TP_08_10(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	fs := &fakeStore{}
	env, out, errb := testEnv(t, fs)
	if code := Run(context.Background(), env, []string{"client", "register", "--name", "n", "--locality", "local-inference", "--toolset", "context"}); code != ExitOK {
		t.Fatalf("register = %d: %s", code, errb.String())
	}
	out.Reset()
	if code := Run(context.Background(), env, []string{"client", "issue", "mcpc_test", "--json"}); code != ExitOK {
		t.Fatalf("issue = %d: %s", code, errb.String())
	}
	var issued struct {
		Credential string `json:"credential"`
		TokenID    string `json:"token_id"`
	}
	if err := json.Unmarshal(out.Bytes(), &issued); err != nil || issued.Credential == "" {
		t.Fatalf("issue output: %v %q", err, out.String())
	}
	tok := issued.Credential
	if n := strings.Count(out.String(), tok); n != 1 {
		t.Errorf("token appears %d times on stdout, want exactly 1", n)
	}
	for name, s := range map[string]string{"stderr": errb.String(), "slog": logs.String()} {
		if strings.Contains(s, tok) {
			t.Errorf("token leaked to %s", name)
		}
	}
	if fs.credRec == nil || fs.credRec.TokenID != issued.TokenID || strings.Contains(fs.credRec.Hash, tok) || fs.credRec.Hash == tok {
		t.Fatalf("registry record = %+v; want only the jti and a keyed hash", fs.credRec)
	}

	// show / list never print it, and a registered->credentialed fake refuses a second issue.
	v := fs.views["mcpc_test"]
	v.Client.State, v.Display = registry.StateCredentialed, registry.DisplayCredentialed
	fs.views["mcpc_test"] = v
	for _, args := range [][]string{{"client", "show", "mcpc_test"}, {"client", "show", "mcpc_test", "--json"}} {
		out.Reset()
		Run(context.Background(), env, args)
		if strings.Contains(out.String(), tok) || strings.Contains(out.String(), fs.credRec.Hash) {
			t.Errorf("%v printed the credential or its hash", args)
		}
	}
	out.Reset()
	errb.Reset()
	if code := Run(context.Background(), env, []string{"client", "issue", "mcpc_test"}); code != ExitFailure {
		t.Fatalf("second issue = %d, want exit 1", code)
	}
	if strings.Contains(out.String(), "ey") && strings.Contains(out.String(), "v4.public") {
		t.Errorf("a refused issue printed a token: %q", out.String())
	}
}

// D-08-5: the command layer maps the typed confirmation outcomes to exit 3
// (consequence printed, nothing changed) and exit 2 (mismatch).
func TestGrantAdd_ConfirmationExitCodes_TP_08_05(t *testing.T) {
	client := registry.Client{ID: "mcpc_r", DisplayName: "Remote Agent", Locality: capability.EgressRemote, State: registry.StateCredentialed}
	fs := &fakeStore{grantErr: &registry.ConfirmationRequiredError{Client: client}}
	env, out, errb := testEnv(t, fs)
	code := Run(context.Background(), env, []string{"grant", "add", "mcpc_r", "egress-class", "remote-inference"})
	if code != ExitConfirmation {
		t.Fatalf("no confirmation = %d, want 3; stderr=%s", code, errb.String())
	}
	for _, want := range []string{"Remote Agent", "remote-inference", "cannot verify", "forward-only", "Nothing was changed", "--confirm-client-id mcpc_r"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("consequence text lacks %q:\n%s", want, out.String())
		}
	}

	fs.grantErr = registry.ErrConfirmationMismatch
	errb.Reset()
	if code := Run(context.Background(), env, []string{"grant", "add", "mcpc_r", "egress-class", "remote-inference", "--confirm-client-id", "mcpc_other"}); code != ExitUsage {
		t.Fatalf("mismatched confirmation = %d, want 2", code)
	}
	if fs.grantCall.ConfirmClientID != "mcpc_other" {
		t.Errorf("flag after positionals not parsed: %+v", fs.grantCall)
	}
	// The flag is honoured for no other grant.
	if code := Run(context.Background(), env, []string{"grant", "add", "mcpc_r", "toolset", "context", "--confirm-client-id", "mcpc_r"}); code != ExitUsage {
		t.Fatalf("--confirm-client-id on a toolset grant = %d, want 2", code)
	}
	for _, bad := range [][]string{
		{"grant", "add", "mcpc_r", "egress-class", "remote-inference", "--yes"},
		{"grant", "add", "mcpc_r", "egress-class", "remote-inference", "--force"},
	} {
		if code := Run(context.Background(), env, bad); code != ExitUsage {
			t.Errorf("%v = %d: there is no --yes/--force bypass", bad, code)
		}
	}
}

// D-08-6: the effective view is built from authz.NewCredential + authz.Effective,
// says so on its first line, and reports inert grants with the fix.
func TestBuildEffective_InertGrantsAndFixes_TP_08_04(t *testing.T) {
	cm, err := capability.ContextManifest(capability.ContextDeps{ActiveTopicsLimit: 3, ToolTimeout: time.Second, ServerName: "smackerel", ServerVersion: "t"})
	if err != nil {
		t.Fatal(err)
	}
	mm, err := capability.MemoryManifest(capability.MemoryDeps{RecallLimit: 3, QueryMaxChars: 64, ToolTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := capability.Manifest(cm, mm)
	if err != nil {
		t.Fatal(err)
	}
	rc := authz.ResolvedClient{ClientID: "mcpc_e", Locality: capability.EgressLocal,
		Toolsets: []capability.ToolsetID{capability.ToolsetContext, capability.ToolsetMemoryRead, capability.ToolsetHospitalityRead}}
	ev := BuildEffective(manifest, rc, "jti", "./smackerel.sh mcp")
	if ev.Note != EffectiveNote || !strings.HasPrefix(ev.Note, "EFFECTIVE") || !strings.Contains(ev.Note, "gate 3") {
		t.Fatalf("first line %q must state that gate 3 is not evaluated", ev.Note)
	}
	byToolset := map[string]inertJSON{}
	for _, in := range ev.Inert {
		byToolset[in.Toolset] = in
	}
	if in := byToolset["memory-read"]; in.Reason != "corpus data scope not granted" || !strings.Contains(in.Fix, "grant add mcpc_e data-scope corpus") {
		t.Errorf("memory-read inert row = %+v", in)
	}
	if in := byToolset["hospitality-read"]; in.Reason != "exports no tools in this build" {
		t.Errorf("hospitality-read inert row = %+v", in)
	}
	for _, tl := range ev.Tools {
		if tl.Toolset == "memory-read" {
			t.Errorf("an inert toolset's tool %s is listed as effective", tl.Tool)
		}
	}

	// Granting the corpus scope makes memory-read effective and un-inerts it.
	rc.DataScopes = []capability.DataScope{capability.DataScopeCorpus}
	ev = BuildEffective(manifest, rc, "jti", "./smackerel.sh mcp")
	for _, in := range ev.Inert {
		if in.Toolset == "memory-read" {
			t.Errorf("memory-read still inert after the corpus grant: %+v", in)
		}
	}
	// A remote-declared client without the grant: listed but refused, with the fix.
	rc.Locality = capability.EgressRemote
	ev = BuildEffective(manifest, rc, "jti", "./smackerel.sh mcp")
	var sawRefused bool
	for _, tl := range ev.Tools {
		if strings.HasPrefix(tl.Invocation, "refused: unauthorized-egress-class") {
			sawRefused = true
			if !strings.Contains(tl.Fix, "--confirm-client-id mcpc_e") {
				t.Errorf("refused row lacks the confirmation fix: %+v", tl)
			}
		}
	}
	if !sawRefused {
		t.Fatal("a remote client without the grant shows no refused tool")
	}
}

func TestParseFlags_AnywhereAndEqualsForm(t *testing.T) {
	f := newFlags()
	confirm := f.str("confirm-client-id")
	js := f.bool("json")
	reps := f.repeat("toolset")
	pos, err := f.parse([]string{"a", "--toolset=x", "b", "--json", "--confirm-client-id", "a", "--toolset", "y", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(pos, ",") != "a,b,c" || *confirm != "a" || !*js || strings.Join(*reps, ",") != "x,y" {
		t.Fatalf("pos=%v confirm=%q json=%v toolsets=%v", pos, *confirm, *js, *reps)
	}
	for _, bad := range [][]string{{"--nope"}, {"--confirm-client-id"}, {"--json=true"}} {
		if _, err := newFlagsWithAll().parse(bad); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func newFlagsWithAll() *flagSpec {
	f := newFlags()
	f.str("confirm-client-id")
	f.bool("json")
	return f
}
