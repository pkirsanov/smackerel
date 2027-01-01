// Package opcli is the engine behind `smackerel-core mcp ...` (spec 109 design
// section 10.4, D-08-4): the operator surface that registers MCP clients,
// issues and revokes their credentials, and grants or revokes toolsets, the
// corpus data scope, remote-inference and source restrictions.
//
// It lives beside the registry, not in cmd/core, so the integration lane can
// drive the SAME code against the real Postgres stack. cmd/core/cmd_mcp.go is
// the thin wrapper that loads configuration and builds Env.
//
// Exit codes follow cmd/core/cmd_auth.go: 0 success (an already-applied change
// is a success with a note), 1 command failure, 2 invocation error, 3
// confirmation required (state unchanged).
package opcli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/registry"
)

// Exit codes.
const (
	ExitOK           = 0
	ExitFailure      = 1
	ExitUsage        = 2
	ExitConfirmation = 3
)

// Store is the registry surface the commands need. *registry.Store satisfies it.
type Store interface {
	Register(ctx context.Context, in registry.RegisterInput) (registry.Client, error)
	Credentialize(ctx context.Context, clientID string, rec registry.CredentialRecord) error
	RevokeClient(ctx context.Context, clientID, by, reason string) (bool, error)
	Get(ctx context.Context, id string) (registry.View, error)
	List(ctx context.Context) ([]registry.View, error)
	ResolveForView(ctx context.Context, clientID string) (authz.ResolvedClient, string, error)
	GrantAdd(ctx context.Context, in registry.GrantInput) (bool, error)
	GrantRevoke(ctx context.Context, clientID string, kind authz.GrantKind, value, by string) error
	SourceAdd(ctx context.Context, clientID, sourceID, by string) (bool, error)
	SourceRemove(ctx context.Context, clientID, sourceID, by string) error
}

// Env carries every collaborator; nothing has a default.
type Env struct {
	Store    Store
	Manifest []capability.Descriptor
	// Operator is the identity recorded as registered_by, granted_by, ... for
	// example "smackerel-cli@<host>".
	Operator string
	Mint     MintInput // ClientID is filled per command
	Stdout   io.Writer
	Stderr   io.Writer
	// Launcher is the command an operator types, used only in printed fix-it
	// text (for example "./smackerel.sh mcp").
	Launcher string
}

// Run executes one `mcp` invocation. args excludes the leading "mcp".
func Run(ctx context.Context, env Env, args []string) int {
	if env.Store == nil || env.Stdout == nil || env.Stderr == nil || env.Operator == "" || env.Launcher == "" {
		fmt.Fprintln(errOut(env), "smackerel mcp: internal error: the operator environment is incomplete")
		return ExitFailure
	}
	if len(args) == 0 {
		usage(env.Stderr)
		return ExitUsage
	}
	switch args[0] {
	case "client":
		return runClient(ctx, env, args[1:])
	case "grant":
		return runGrant(ctx, env, args[1:])
	case "source":
		return runSource(ctx, env, args[1:])
	default:
		fmt.Fprintf(env.Stderr, "smackerel mcp: unknown command %q\n", args[0])
		usage(env.Stderr)
		return ExitUsage
	}
}

func errOut(env Env) io.Writer {
	if env.Stderr != nil {
		return env.Stderr
	}
	return io.Discard
}

func usage(w io.Writer) {
	fmt.Fprint(w, `usage: smackerel mcp <command> [args] [--json]

  client register --name NAME --locality {local-inference|remote-inference} [--toolset T]...
  client issue <client-id>
  client revoke <client-id> --reason REASON
  client list
  client show <client-id>
  client effective <client-id>
  grant add <client-id> <toolset|data-scope|egress-class> <value> [--confirm-client-id ID]
  grant revoke <client-id> <toolset|data-scope|egress-class> <value>
  source add <client-id> <source-id>
  source remove <client-id> <source-id>

exit codes: 0 success, 1 failure, 2 invocation error, 3 confirmation required (nothing changed)
`)
}

// ---- argument parsing (flags may follow positionals) -----------------------

type flagSpec struct {
	bools   map[string]*bool
	strings map[string]*string
	repeats map[string]*[]string
}

func newFlags() *flagSpec {
	return &flagSpec{bools: map[string]*bool{}, strings: map[string]*string{}, repeats: map[string]*[]string{}}
}

func (f *flagSpec) bool(name string) *bool  { v := new(bool); f.bools[name] = v; return v }
func (f *flagSpec) str(name string) *string { v := new(string); f.strings[name] = v; return v }
func (f *flagSpec) repeat(name string) *[]string {
	v := new([]string)
	f.repeats[name] = v
	return v
}

// parse separates positionals from flags, accepting flags anywhere and both
// "--name value" and "--name=value".
func (f *flagSpec) parse(args []string) ([]string, error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") || a == "--" {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if b, ok := f.bools[name]; ok {
			if hasVal {
				return nil, fmt.Errorf("flag --%s takes no value", name)
			}
			*b = true
			continue
		}
		var dst *string
		var rep *[]string
		if s, ok := f.strings[name]; ok {
			dst = s
		} else if r, ok := f.repeats[name]; ok {
			rep = r
		} else {
			return nil, fmt.Errorf("unknown flag --%s", name)
		}
		if !hasVal {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("flag --%s needs a value", name)
			}
			i++
			val = args[i]
		}
		if dst != nil {
			*dst = val
		} else {
			*rep = append(*rep, val)
		}
	}
	return pos, nil
}

// ---- output ------------------------------------------------------------------

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

type grantJSON struct {
	Kind      string `json:"kind"`
	Value     string `json:"value"`
	GrantedAt string `json:"granted_at"`
	GrantedBy string `json:"granted_by"`
}

// clientJSON is the operator view of a client. It has NO field that could carry
// the wire credential or its hash.
type clientJSON struct {
	ClientID          string      `json:"client_id"`
	DisplayName       string      `json:"display_name"`
	InferenceLocality string      `json:"inference_locality"`
	RequestedToolsets []string    `json:"requested_toolsets"`
	StoredState       string      `json:"stored_state"`
	State             string      `json:"state"`
	RegisteredAt      string      `json:"registered_at"`
	RegisteredBy      string      `json:"registered_by"`
	CredentialTokenID string      `json:"credential_token_id,omitempty"`
	CredentialExpires string      `json:"credential_expires_at,omitempty"`
	RevokedAt         string      `json:"revoked_at,omitempty"`
	RevokedBy         string      `json:"revoked_by,omitempty"`
	RevocationReason  string      `json:"revocation_reason,omitempty"`
	Grants            []grantJSON `json:"grants"`
	Sources           []string    `json:"sources"`
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func viewJSON(v registry.View) clientJSON {
	c := v.Client
	out := clientJSON{
		ClientID: c.ID, DisplayName: c.DisplayName, InferenceLocality: string(c.Locality),
		RequestedToolsets: append([]string{}, c.RequestedToolsets...), StoredState: string(c.State), State: string(v.Display),
		RegisteredAt: ts(c.RegisteredAt), RegisteredBy: c.RegisteredBy, CredentialTokenID: c.CredentialTokenID,
		RevokedBy: c.RevokedBy, RevocationReason: c.RevocationReason,
		Grants: []grantJSON{}, Sources: append([]string{}, v.Sources...),
	}
	if c.CredentialExpires != nil {
		out.CredentialExpires = ts(*c.CredentialExpires)
	}
	if c.RevokedAt != nil {
		out.RevokedAt = ts(*c.RevokedAt)
	}
	for _, g := range v.Grants {
		out.Grants = append(out.Grants, grantJSON{Kind: string(g.Kind), Value: g.Value, GrantedAt: ts(g.GrantedAt), GrantedBy: g.GrantedBy})
	}
	return out
}

func printView(w io.Writer, v registry.View) {
	c := viewJSON(v)
	fmt.Fprintf(w, "client:      %s\n", c.ClientID)
	fmt.Fprintf(w, "name:        %s\n", c.DisplayName)
	fmt.Fprintf(w, "state:       %s (stored: %s)\n", c.State, c.StoredState)
	fmt.Fprintf(w, "locality:    %s (declared by the operator; not verified)\n", c.InferenceLocality)
	fmt.Fprintf(w, "requested:   %s\n", joinOrNone(c.RequestedToolsets))
	fmt.Fprintf(w, "registered:  %s by %s\n", c.RegisteredAt, c.RegisteredBy)
	if c.CredentialTokenID != "" {
		fmt.Fprintf(w, "credential:  token id %s, expires %s\n", c.CredentialTokenID, c.CredentialExpires)
	}
	if c.RevokedAt != "" {
		fmt.Fprintf(w, "revoked:     %s by %s: %s\n", c.RevokedAt, c.RevokedBy, c.RevocationReason)
	}
	if len(c.Grants) == 0 {
		fmt.Fprintln(w, "grants:      none")
	}
	for i, g := range c.Grants {
		label := "            "
		if i == 0 {
			label = "grants:     "
		}
		fmt.Fprintf(w, "%s %s %s (by %s at %s)\n", label, g.Kind, g.Value, g.GrantedBy, g.GrantedAt)
	}
	fmt.Fprintf(w, "sources:     %s\n", joinOrNone(c.Sources))
}

func joinOrNone(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}

// fail prints a command failure and returns the matching exit code.
func fail(env Env, cmd string, err error) int {
	fmt.Fprintf(env.Stderr, "smackerel mcp %s: %v\n", cmd, err)
	switch {
	case errors.Is(err, registry.ErrUnknownToolset), errors.Is(err, registry.ErrInvalidLocality),
		errors.Is(err, registry.ErrInvalidGrant), errors.Is(err, registry.ErrConfirmationMismatch):
		return ExitUsage
	default:
		return ExitFailure
	}
}

func usageErr(env Env, cmd, msg string) int {
	fmt.Fprintf(env.Stderr, "smackerel mcp %s: %s\n", cmd, msg)
	return ExitUsage
}

// ---- client ------------------------------------------------------------------

func runClient(ctx context.Context, env Env, args []string) int {
	if len(args) == 0 {
		usage(env.Stderr)
		return ExitUsage
	}
	switch args[0] {
	case "register":
		return clientRegister(ctx, env, args[1:])
	case "issue":
		return clientIssue(ctx, env, args[1:])
	case "revoke":
		return clientRevoke(ctx, env, args[1:])
	case "list":
		return clientList(ctx, env, args[1:])
	case "show":
		return clientShow(ctx, env, args[1:])
	case "effective":
		return clientEffective(ctx, env, args[1:])
	default:
		fmt.Fprintf(env.Stderr, "smackerel mcp client: unknown subcommand %q\n", args[0])
		return ExitUsage
	}
}

func clientRegister(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	name, locality := f.str("name"), f.str("locality")
	toolsets := f.repeat("toolset")
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil {
		return usageErr(env, "client register", err.Error())
	}
	if len(pos) != 0 {
		return usageErr(env, "client register", "takes no positional arguments")
	}
	if *name == "" || *locality == "" {
		return usageErr(env, "client register", "--name and --locality are required (the declared inference locality has no default)")
	}
	c, err := env.Store.Register(ctx, registry.RegisterInput{
		DisplayName: *name, Locality: capability.EgressClass(*locality), RequestedToolsets: *toolsets, By: env.Operator,
	})
	if err != nil {
		return fail(env, "client register", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, map[string]any{"client_id": c.ID, "display_name": c.DisplayName, "inference_locality": string(c.Locality),
			"requested_toolsets": c.RequestedToolsets, "state": string(c.State)})
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "client registered: %s\n", c.ID)
	fmt.Fprintf(env.Stdout, "name: %s\nlocality: %s (declared; not verified)\nstate: registered (no credential, no grants)\n", c.DisplayName, c.Locality)
	fmt.Fprintf(env.Stdout, "next: %s client issue %s\n", env.Launcher, c.ID)
	return ExitOK
}

// clientIssue mints the credential, commits its binding, and ONLY THEN prints
// the wire token. The token is written to stdout alone: it is never passed to a
// logger, never stored in clear and never reproducible (D-08-3).
func clientIssue(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 1 {
		return usageErr(env, "client issue", "usage: client issue <client-id> [--json]")
	}
	id := pos[0]
	view, err := env.Store.Get(ctx, id)
	if err != nil {
		return fail(env, "client issue", err)
	}
	if view.Client.State != registry.StateRegistered {
		// Refused before minting, so no token is ever produced for a client that
		// cannot take one.
		if view.Client.State == registry.StateRevoked {
			return fail(env, "client issue", registry.ErrClientRevoked)
		}
		return fail(env, "client issue", registry.ErrNotRegistered)
	}
	in := env.Mint
	in.ClientID = id
	m, err := Mint(in)
	if err != nil {
		return fail(env, "client issue", err)
	}
	if err := env.Store.Credentialize(ctx, id, registry.CredentialRecord{
		TokenID: m.TokenID, Hash: m.Hash, IssuedAt: m.IssuedAt, ExpiresAt: m.ExpiresAt,
	}); err != nil {
		return fail(env, "client issue", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, map[string]any{"client_id": id, "token_id": m.TokenID, "expires_at": ts(m.ExpiresAt), "credential": m.WireToken})
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "client credentialed: %s\n", id)
	fmt.Fprintf(env.Stdout, "token id: %s\nexpires: %s\n", m.TokenID, ts(m.ExpiresAt))
	fmt.Fprintf(env.Stdout, "credential (capture now - never displayed again):\n  %s\n", m.WireToken)
	return ExitOK
}

func clientRevoke(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	reason := f.str("reason")
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 1 {
		return usageErr(env, "client revoke", "usage: client revoke <client-id> --reason REASON [--json]")
	}
	if strings.TrimSpace(*reason) == "" {
		return usageErr(env, "client revoke", "--reason is required: the revocation is recorded in the ledger")
	}
	changed, err := env.Store.RevokeClient(ctx, pos[0], env.Operator, *reason)
	if err != nil {
		return fail(env, "client revoke", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, map[string]any{"client_id": pos[0], "revoked": true, "changed": changed})
		return ExitOK
	}
	if !changed {
		fmt.Fprintf(env.Stdout, "client %s was already revoked: no change, no second ledger row\n", pos[0])
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "client revoked: %s\neffective on the client's next request; re-registering creates a NEW client id that inherits no grants\n", pos[0])
	return ExitOK
}

func clientList(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 0 {
		return usageErr(env, "client list", "usage: client list [--json]")
	}
	views, err := env.Store.List(ctx)
	if err != nil {
		return fail(env, "client list", err)
	}
	if *asJSON {
		out := make([]clientJSON, 0, len(views))
		for _, v := range views {
			out = append(out, viewJSON(v))
		}
		writeJSON(env.Stdout, out)
		return ExitOK
	}
	tw := tabwriter.NewWriter(env.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(tw, "CLIENT\tNAME\tSTATE\tLOCALITY\tGRANTS")
	for _, v := range views {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\n", v.Client.ID, v.Client.DisplayName, v.Display, v.Client.Locality, len(v.Grants))
	}
	_ = tw.Flush()
	return ExitOK
}

func clientShow(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 1 {
		return usageErr(env, "client show", "usage: client show <client-id> [--json]")
	}
	v, err := env.Store.Get(ctx, pos[0])
	if err != nil {
		return fail(env, "client show", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, viewJSON(v))
		return ExitOK
	}
	printView(env.Stdout, v)
	return ExitOK
}

// ---- effective view ----------------------------------------------------------

// EffectiveNote is the first line of the effective view. Gate 3 (readiness) is
// server state and the CLI process holds no wired services, so any readiness it
// computed would be fiction (design section 10.8).
const EffectiveNote = "EFFECTIVE (gates 2 and 4; gate 3 readiness is server state and is not evaluated here)"

type effectiveToolJSON struct {
	Tool       string `json:"tool"`
	Toolset    string `json:"toolset"`
	Listed     bool   `json:"listed"`
	Invocation string `json:"invocation"`
	Reason     string `json:"operator_reason,omitempty"`
	Fix        string `json:"fix,omitempty"`
}

type inertJSON struct {
	Toolset string `json:"toolset"`
	Reason  string `json:"reason"`
	Fix     string `json:"fix,omitempty"`
}

// EffectiveView is what `client effective` reports.
type EffectiveView struct {
	Note    string              `json:"note"`
	Client  string              `json:"client_id"`
	Tools   []effectiveToolJSON `json:"tools"`
	Inert   []inertJSON         `json:"inert_grants"`
	Revoked bool                `json:"revoked,omitempty"`
}

// BuildEffective builds the view from the SAME authz.NewCredential and
// authz.Effective the request path uses. It contains no set logic of its own.
func BuildEffective(manifest []capability.Descriptor, rc authz.ResolvedClient, tokenID, launcher string) EffectiveView {
	cred := authz.NewCredential(rc, tokenID)
	v := EffectiveView{Note: EffectiveNote, Client: rc.ClientID, Tools: []effectiveToolJSON{}, Inert: []inertJSON{}}
	effective := authz.Effective(manifest, cred)
	fixFor := func(reason string) string {
		switch reason {
		case "corpus data scope not granted":
			return fmt.Sprintf("%s grant add %s data-scope corpus", launcher, rc.ClientID)
		case "remote-inference not granted to this client":
			return fmt.Sprintf("%s grant add %s egress-class remote-inference --confirm-client-id %s", launcher, rc.ClientID, rc.ClientID)
		}
		return ""
	}
	byToolset := map[capability.ToolsetID][]authz.EffectiveTool{}
	for _, e := range effective {
		byToolset[e.Toolset] = append(byToolset[e.Toolset], e)
		if !e.Listed {
			continue // an unlisted tool is not part of what the client sees
		}
		row := effectiveToolJSON{Tool: string(e.ID), Toolset: string(e.Toolset), Listed: true}
		if e.Invocation == authz.Allow {
			row.Invocation = "allowed"
		} else {
			row.Invocation = "refused: " + string(e.Token)
			row.Reason = e.Operator
			row.Fix = fixFor(e.Operator)
		}
		v.Tools = append(v.Tools, row)
	}
	granted := append([]capability.ToolsetID(nil), rc.Toolsets...)
	sort.Slice(granted, func(i, j int) bool {
		return capability.ToolsetOrdinal(granted[i]) < capability.ToolsetOrdinal(granted[j])
	})
	for _, t := range granted {
		tools := byToolset[t]
		if len(tools) == 0 {
			// Scope 06 owns the BUG-019-003 reason text; this scope must not invent it.
			v.Inert = append(v.Inert, inertJSON{Toolset: string(t), Reason: "exports no tools in this build"})
			continue
		}
		listed := false
		for _, e := range tools {
			listed = listed || e.Listed
		}
		if !listed {
			reason := tools[0].Operator
			v.Inert = append(v.Inert, inertJSON{Toolset: string(t), Reason: reason, Fix: fixFor(reason)})
		}
	}
	return v
}

func clientEffective(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 1 {
		return usageErr(env, "client effective", "usage: client effective <client-id> [--json]")
	}
	id := pos[0]
	view, err := env.Store.Get(ctx, id)
	if err != nil {
		return fail(env, "client effective", err)
	}
	var ev EffectiveView
	if view.Client.State == registry.StateRevoked {
		ev = EffectiveView{Note: EffectiveNote, Client: id, Tools: []effectiveToolJSON{}, Inert: []inertJSON{}, Revoked: true}
	} else {
		rc, tokenID, rerr := env.Store.ResolveForView(ctx, id)
		if rerr != nil {
			return fail(env, "client effective", rerr)
		}
		ev = BuildEffective(env.Manifest, rc, tokenID, env.Launcher)
	}
	if *asJSON {
		writeJSON(env.Stdout, ev)
		return ExitOK
	}
	fmt.Fprintln(env.Stdout, ev.Note)
	if ev.Revoked {
		fmt.Fprintf(env.Stdout, "  client %s is revoked: nothing is effective\n", id)
		return ExitOK
	}
	tw := tabwriter.NewWriter(env.Stdout, 0, 8, 2, ' ', 0)
	fmt.Fprintln(tw, "  tool\tlisted\tinvocation")
	for _, t := range ev.Tools {
		line := fmt.Sprintf("  %s\tyes\t%s", t.Tool, t.Invocation)
		if t.Fix != "" {
			line += "  (fix: " + t.Fix + ")"
		}
		fmt.Fprintln(tw, line)
	}
	_ = tw.Flush()
	fmt.Fprintln(env.Stdout, "INERT GRANTS (granted, but the client sees nothing from them)")
	if len(ev.Inert) == 0 {
		fmt.Fprintln(env.Stdout, "  none")
	}
	for _, in := range ev.Inert {
		line := fmt.Sprintf("  toolset %s  %s", in.Toolset, in.Reason)
		if in.Fix != "" {
			line += "  (fix: " + in.Fix + ")"
		}
		fmt.Fprintln(env.Stdout, line)
	}
	return ExitOK
}

// ---- grant -------------------------------------------------------------------

func runGrant(ctx context.Context, env Env, args []string) int {
	if len(args) == 0 {
		usage(env.Stderr)
		return ExitUsage
	}
	switch args[0] {
	case "add":
		return grantAdd(ctx, env, args[1:])
	case "revoke":
		return grantRevoke(ctx, env, args[1:])
	default:
		fmt.Fprintf(env.Stderr, "smackerel mcp grant: unknown subcommand %q\n", args[0])
		return ExitUsage
	}
}

func remoteConsequence(c registry.Client, launcher string) string {
	return fmt.Sprintf(`remote-inference requires explicit confirmation for this client.
  client:   %s (%s), declared locality: %s

Granting it means projections of your knowledge returned to this client WILL be sent to a hosted model.
Smackerel cannot verify the client's declared locality: the declaration is administrative and auditable, not cryptographic.
Revocation is forward-only: it stops future requests and cannot recall projections already sent.

Nothing was changed. To proceed, type the client id back:
  %s grant add %s egress-class remote-inference --confirm-client-id %s
`, c.ID, c.DisplayName, c.Locality, launcher, c.ID, c.ID)
}

func grantAdd(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	confirm := f.str("confirm-client-id")
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 3 {
		return usageErr(env, "grant add", "usage: grant add <client-id> <toolset|data-scope|egress-class> <value> [--confirm-client-id ID] [--json]")
	}
	id, kind, value := pos[0], authz.GrantKind(pos[1]), pos[2]
	if *confirm != "" && kind != authz.GrantEgressClass {
		return usageErr(env, "grant add", "--confirm-client-id applies only to an egress-class remote-inference grant")
	}
	changed, err := env.Store.GrantAdd(ctx, registry.GrantInput{ClientID: id, Kind: kind, Value: value, By: env.Operator, ConfirmClientID: *confirm})
	var need *registry.ConfirmationRequiredError
	if errors.As(err, &need) {
		if *asJSON {
			writeJSON(env.Stdout, map[string]any{"confirmation_required": true, "client_id": need.Client.ID, "display_name": need.Client.DisplayName,
				"inference_locality": string(need.Client.Locality), "grant": "egress-class:remote-inference",
				"rerun": fmt.Sprintf("%s grant add %s egress-class remote-inference --confirm-client-id %s", env.Launcher, need.Client.ID, need.Client.ID)})
		} else {
			fmt.Fprint(env.Stdout, remoteConsequence(need.Client, env.Launcher))
		}
		return ExitConfirmation
	}
	if err != nil {
		return fail(env, "grant add", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, map[string]any{"client_id": id, "kind": string(kind), "value": value, "granted": true, "changed": changed})
		return ExitOK
	}
	if !changed {
		fmt.Fprintf(env.Stdout, "grant %s %s is already active for %s: no change, no second ledger row\n", kind, value, id)
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "granted %s %s to %s (effective on the client's next request; one ledger row written)\n", kind, value, id)
	if kind == authz.GrantToolset && value == string(capability.ToolsetMemoryRead) {
		fmt.Fprintf(env.Stdout, "note: memory-read is inert without the corpus data scope: %s grant add %s data-scope corpus\n", env.Launcher, id)
	}
	return ExitOK
}

func grantRevoke(ctx context.Context, env Env, args []string) int {
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args)
	if err != nil || len(pos) != 3 {
		return usageErr(env, "grant revoke", "usage: grant revoke <client-id> <toolset|data-scope|egress-class> <value> [--json]")
	}
	id, kind, value := pos[0], authz.GrantKind(pos[1]), pos[2]
	if err := env.Store.GrantRevoke(ctx, id, kind, value, env.Operator); err != nil {
		return fail(env, "grant revoke", err)
	}
	if *asJSON {
		writeJSON(env.Stdout, map[string]any{"client_id": id, "kind": string(kind), "value": value, "revoked": true})
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "revoked %s %s from %s (effective on the client's next request; one ledger row written)\n", kind, value, id)
	return ExitOK
}

// ---- source ------------------------------------------------------------------

func runSource(ctx context.Context, env Env, args []string) int {
	if len(args) == 0 {
		usage(env.Stderr)
		return ExitUsage
	}
	f := newFlags()
	asJSON := f.bool("json")
	pos, err := f.parse(args[1:])
	if err != nil || len(pos) != 2 {
		return usageErr(env, "source", "usage: source add|remove <client-id> <source-id> [--json]")
	}
	id, src := pos[0], pos[1]
	switch args[0] {
	case "add":
		changed, err := env.Store.SourceAdd(ctx, id, src, env.Operator)
		if err != nil {
			return fail(env, "source add", err)
		}
		if *asJSON {
			writeJSON(env.Stdout, map[string]any{"client_id": id, "source_id": src, "added": true, "changed": changed})
			return ExitOK
		}
		if !changed {
			fmt.Fprintf(env.Stdout, "source %s is already on the allow-list of %s: no change\n", src, id)
			return ExitOK
		}
		fmt.Fprintf(env.Stdout, "source %s added to the allow-list of %s (the client now reads ONLY its allow-listed sources)\n", src, id)
		return ExitOK
	case "remove":
		if err := env.Store.SourceRemove(ctx, id, src, env.Operator); err != nil {
			return fail(env, "source remove", err)
		}
		if *asJSON {
			writeJSON(env.Stdout, map[string]any{"client_id": id, "source_id": src, "removed": true})
			return ExitOK
		}
		fmt.Fprintf(env.Stdout, "source %s removed from the allow-list of %s\n", src, id)
		return ExitOK
	default:
		fmt.Fprintf(env.Stderr, "smackerel mcp source: unknown subcommand %q\n", args[0])
		return ExitUsage
	}
}
