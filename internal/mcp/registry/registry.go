package registry

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
)

// ClientIDPrefix marks a registry client id. The remainder is auth.GenerateTokenID.
const ClientIDPrefix = "mcpc_"

// Sentinel errors. The operator command maps them to exit codes.
var (
	ErrNotFound              = errors.New("mcp registry: no such client")
	ErrClientRevoked         = errors.New("mcp registry: client is revoked")
	ErrNotRegistered         = errors.New("mcp registry: client is not in the registered state (issue is allowed once, on a registered client)")
	ErrDuplicateName         = errors.New("mcp registry: a live client already has this display name")
	ErrUnknownToolset        = errors.New("mcp registry: unknown toolset")
	ErrInvalidLocality       = errors.New("mcp registry: inference locality must be local-inference or remote-inference")
	ErrInvalidGrant          = errors.New("mcp registry: invalid grant")
	ErrNoActiveGrant         = errors.New("mcp registry: no active grant to revoke")
	ErrNoActiveSource        = errors.New("mcp registry: no active source entry to remove")
	ErrConfirmationMismatch  = errors.New("mcp registry: --confirm-client-id does not equal the client id")
	errRegistryNeedsDatabase = errors.New("mcp registry: a database handle is required")
)

// ConfirmationRequiredError is returned by GrantAdd for a remote-inference
// grant that carries no confirmation. Nothing has been persisted.
type ConfirmationRequiredError struct{ Client Client }

func (e *ConfirmationRequiredError) Error() string {
	return "mcp registry: granting remote-inference requires typing the client id back (--confirm-client-id)"
}

// DB is the pgx surface the store needs. A *pgxpool.Pool satisfies it.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Store reads and writes the registry. It owns time (an injected clock) and
// writes every operator decision to the ledger in the SAME transaction.
type Store struct {
	db     DB
	now    func() time.Time
	ledger *audit.Writer
}

// NewStore requires every collaborator; there is no default clock.
func NewStore(db DB, now func() time.Time, ledger *audit.Writer) (*Store, error) {
	if db == nil {
		return nil, errRegistryNeedsDatabase
	}
	if now == nil {
		return nil, errors.New("mcp registry: a clock is required (use time.Now in production)")
	}
	if ledger == nil {
		return nil, errors.New("mcp registry: a ledger writer is required: every operator decision writes a ledger row")
	}
	return &Store{db: db, now: now, ledger: ledger}, nil
}

// Client is one mcp_clients row.
type Client struct {
	ID                string
	DisplayName       string
	Locality          capability.EgressClass
	RequestedToolsets []string
	State             State
	RegisteredAt      time.Time
	RegisteredBy      string
	CredentialTokenID string
	CredentialIssued  *time.Time
	CredentialExpires *time.Time
	RevokedAt         *time.Time
	RevokedBy         string
	RevocationReason  string
}

// Grant is one ACTIVE grant row.
type Grant struct {
	Kind      authz.GrantKind
	Value     string
	GrantedAt time.Time
	GrantedBy string
}

// View is a client with its active grants, active sources and derived state.
type View struct {
	Client  Client
	Grants  []Grant
	Sources []string
	Display Display
}

// RegisterInput registers a client (OF-1 step 1).
type RegisterInput struct {
	DisplayName       string
	Locality          capability.EgressClass
	RequestedToolsets []string
	By                string
}

func validLocality(l capability.EgressClass) bool {
	return l == capability.EgressLocal || l == capability.EgressRemote
}

func validToolset(v string) bool { return capability.ToolsetOrdinal(capability.ToolsetID(v)) >= 0 }

// Register creates a NEW client in the registered state. It grants nothing and
// writes no ledger row. A display name may be reused only after its previous
// holder is revoked; the new client has a new id and inherits no grants.
func (s *Store) Register(ctx context.Context, in RegisterInput) (Client, error) {
	name := strings.TrimSpace(in.DisplayName)
	if name == "" {
		return Client{}, errors.New("mcp registry: a display name is required")
	}
	if !validLocality(in.Locality) {
		return Client{}, ErrInvalidLocality
	}
	if strings.TrimSpace(in.By) == "" {
		return Client{}, errors.New("mcp registry: the registering operator identity is required")
	}
	for _, t := range in.RequestedToolsets {
		if !validToolset(t) {
			return Client{}, fmt.Errorf("%w %q", ErrUnknownToolset, t)
		}
	}
	raw, err := auth.GenerateTokenID()
	if err != nil {
		return Client{}, err
	}
	requested := append([]string{}, in.RequestedToolsets...)
	c := Client{
		ID: ClientIDPrefix + raw, DisplayName: name, Locality: in.Locality, RequestedToolsets: requested,
		State: StateRegistered, RegisteredAt: s.now().UTC(), RegisteredBy: in.By,
	}
	if err := s.insertClient(ctx, c); err != nil {
		return Client{}, err
	}
	return c, nil
}

const insertClientSQL = `INSERT INTO mcp_clients
 (client_id, display_name, inference_locality, requested_toolsets, state, registered_at, registered_by)
 VALUES ($1, $2, $3, $4, $5, $6, $7)`

func (s *Store) insertClient(ctx context.Context, c Client) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, insertClientSQL, c.ID, c.DisplayName, string(c.Locality), c.RequestedToolsets,
		string(c.State), c.RegisteredAt, c.RegisteredBy); err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "mcp_clients_live_name_idx" {
			return ErrDuplicateName
		}
		return fmt.Errorf("mcp registry: insert client: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mcp registry: commit: %w", err)
	}
	return nil
}

// ---- reads ----------------------------------------------------------------

const clientColumns = `client_id, display_name, inference_locality, requested_toolsets, state,
 registered_at, registered_by, credential_token_id, credential_issued_at, credential_expires_at,
 revoked_at, revoked_by, revocation_reason`

func scanClient(row pgx.Row) (Client, error) {
	var (
		c                    Client
		locality, state      string
		tokenID, revBy, revR *string
	)
	if err := row.Scan(&c.ID, &c.DisplayName, &locality, &c.RequestedToolsets, &state,
		&c.RegisteredAt, &c.RegisteredBy, &tokenID, &c.CredentialIssued, &c.CredentialExpires,
		&c.RevokedAt, &revBy, &revR); err != nil {
		return Client{}, err
	}
	c.Locality, c.State = capability.EgressClass(locality), State(state)
	if tokenID != nil {
		c.CredentialTokenID = *tokenID
	}
	if revBy != nil {
		c.RevokedBy = *revBy
	}
	if revR != nil {
		c.RevocationReason = *revR
	}
	return c, nil
}

// getClient reads one client; forUpdate locks the row for the transaction.
func getClient(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id string, forUpdate bool) (Client, error) {
	sql := `SELECT ` + clientColumns + ` FROM mcp_clients WHERE client_id = $1`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	c, err := scanClient(q.QueryRow(ctx, sql, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Client{}, ErrNotFound
	}
	if err != nil {
		return Client{}, fmt.Errorf("mcp registry: read client: %w", err)
	}
	return c, nil
}

// clientActivitySQL is the operator's per-client ledger read (derived display
// state, design section 10.7). It filters the ledger by client_id, which
// mcp_audit_ledger_client_idx (migration 070) supports.
const clientActivitySQL = `SELECT EXISTS (SELECT 1 FROM mcp_audit_ledger l
 WHERE l.client_id = $1 AND l.outcome = 'authorized' AND (l.tool IS NULL OR l.tool NOT LIKE 'operator.%'))`

// ClientActivityStatement returns the per-client ledger read so an integration
// test can run EXPLAIN on exactly the statement the operator surface executes
// (TP-08-12). Read-only text.
func ClientActivityStatement() string { return clientActivitySQL }

// Get returns one client with its active grants, active sources and derived state.
func (s *Store) Get(ctx context.Context, id string) (View, error) {
	c, err := getClient(ctx, s.db, id, false)
	if err != nil {
		return View{}, err
	}
	v := View{Client: c}
	rows, err := s.db.Query(ctx, `SELECT kind, value, granted_at, granted_by FROM mcp_client_grants
 WHERE client_id = $1 AND revoked_at IS NULL ORDER BY kind, value`, id)
	if err != nil {
		return View{}, fmt.Errorf("mcp registry: read grants: %w", err)
	}
	for rows.Next() {
		var g Grant
		var kind string
		if err := rows.Scan(&kind, &g.Value, &g.GrantedAt, &g.GrantedBy); err != nil {
			rows.Close()
			return View{}, fmt.Errorf("mcp registry: scan grant: %w", err)
		}
		g.Kind = authz.GrantKind(kind)
		v.Grants = append(v.Grants, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return View{}, fmt.Errorf("mcp registry: read grants: %w", err)
	}
	srows, err := s.db.Query(ctx, `SELECT source_id FROM mcp_client_sources
 WHERE client_id = $1 AND removed_at IS NULL ORDER BY source_id`, id)
	if err != nil {
		return View{}, fmt.Errorf("mcp registry: read sources: %w", err)
	}
	for srows.Next() {
		var src string
		if err := srows.Scan(&src); err != nil {
			srows.Close()
			return View{}, fmt.Errorf("mcp registry: scan source: %w", err)
		}
		v.Sources = append(v.Sources, src)
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return View{}, fmt.Errorf("mcp registry: read sources: %w", err)
	}
	var active bool
	if err := s.db.QueryRow(ctx, clientActivitySQL, id).Scan(&active); err != nil {
		return View{}, fmt.Errorf("mcp registry: read activity: %w", err)
	}
	v.Display = Derive(c.State, len(v.Grants) > 0, active)
	return v, nil
}

// List returns every client, newest first, with derived state.
func (s *Store) List(ctx context.Context) ([]View, error) {
	rows, err := s.db.Query(ctx, `SELECT client_id FROM mcp_clients ORDER BY registered_at DESC, client_id`)
	if err != nil {
		return nil, fmt.Errorf("mcp registry: list clients: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("mcp registry: scan client id: %w", err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("mcp registry: list clients: %w", err)
	}
	out := make([]View, 0, len(ids))
	for _, id := range ids {
		v, err := s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// resolveSQL reads the client row and its ACTIVE grants and sources in ONE
// statement, so one request sees one snapshot (design section 10.2).
const resolveSQL = `SELECT c.client_id, c.inference_locality, c.state, c.credential_token_id,
 COALESCE((SELECT array_agg(g.kind || '|' || g.value ORDER BY g.kind, g.value)
           FROM mcp_client_grants g WHERE g.client_id = c.client_id AND g.revoked_at IS NULL), '{}'::text[]),
 COALESCE((SELECT array_agg(s.source_id ORDER BY s.source_id)
           FROM mcp_client_sources s WHERE s.client_id = c.client_id AND s.removed_at IS NULL), '{}'::text[])
 FROM mcp_clients c WHERE c.client_id = $1`

type resolvedRow struct {
	authz.ResolvedClient
	state   State
	tokenID string
}

func (s *Store) resolveRow(ctx context.Context, clientID string) (resolvedRow, error) {
	var (
		r               resolvedRow
		locality, state string
		tokenID         *string
		grants, sources []string
	)
	err := s.db.QueryRow(ctx, resolveSQL, clientID).Scan(&r.ClientID, &locality, &state, &tokenID, &grants, &sources)
	if errors.Is(err, pgx.ErrNoRows) {
		return resolvedRow{}, authz.ErrClientNotActive
	}
	if err != nil {
		return resolvedRow{}, fmt.Errorf("mcp registry: resolve client: %w", err)
	}
	r.Locality, r.state = capability.EgressClass(locality), State(state)
	if tokenID != nil {
		r.tokenID = *tokenID
	}
	for _, g := range grants {
		kind, value, ok := strings.Cut(g, "|")
		if !ok {
			return resolvedRow{}, fmt.Errorf("mcp registry: malformed grant row %q", g)
		}
		switch authz.GrantKind(kind) {
		case authz.GrantToolset:
			r.Toolsets = append(r.Toolsets, capability.ToolsetID(value))
		case authz.GrantDataScope:
			r.DataScopes = append(r.DataScopes, capability.DataScope(value))
		case authz.GrantEgressClass:
			if capability.EgressClass(value) == capability.EgressRemote {
				r.RemoteGranted = true
			}
		}
	}
	r.AllowedSources = sources
	return r, nil
}

// Resolve implements authz.ClientResolver: the request path. A client that is
// not credentialed, or whose registered credential is not this jti, is
// ErrClientNotActive; a failed lookup is any other error.
func (s *Store) Resolve(ctx context.Context, clientID, tokenID string) (authz.ResolvedClient, error) {
	r, err := s.resolveRow(ctx, clientID)
	if err != nil {
		return authz.ResolvedClient{}, err
	}
	if r.state != StateCredentialed || tokenID == "" || r.tokenID != tokenID {
		return authz.ResolvedClient{}, authz.ErrClientNotActive
	}
	return r.ResolvedClient, nil
}

// ResolveForView is the operator's effective-view read. It runs the SAME
// statement and the SAME row mapping as Resolve, but accepts a client that has
// no credential yet so an operator can see what a registered client WILL be
// able to do. A revoked client resolves to nothing.
func (s *Store) ResolveForView(ctx context.Context, clientID string) (authz.ResolvedClient, string, error) {
	r, err := s.resolveRow(ctx, clientID)
	if err != nil {
		return authz.ResolvedClient{}, "", err
	}
	if r.state == StateRevoked {
		return authz.ResolvedClient{}, "", authz.ErrClientNotActive
	}
	return r.ResolvedClient, r.tokenID, nil
}

// ---- credential issuance ---------------------------------------------------

// CredentialRecord is what the registry keeps of an issued credential: the jti
// and a keyed hash. The wire token is never passed here.
type CredentialRecord struct {
	TokenID   string
	Hash      string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// Credentialize moves registered -> credentialed and binds the credential. It
// writes no ledger row (it grants nothing, design section 10.4). The caller
// prints the wire token only AFTER this returns nil.
func (s *Store) Credentialize(ctx context.Context, clientID string, rec CredentialRecord) error {
	if rec.TokenID == "" || rec.Hash == "" || rec.IssuedAt.IsZero() || rec.ExpiresAt.IsZero() {
		return errors.New("mcp registry: a credential record needs token id, hash, issued-at and expires-at")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, clientID, true)
	if err != nil {
		return err
	}
	if c.State == StateRevoked {
		return ErrClientRevoked
	}
	if err := CanTransition(c.State, StateCredentialed); err != nil {
		return ErrNotRegistered
	}
	if _, err := tx.Exec(ctx, `UPDATE mcp_clients SET state = 'credentialed', credential_token_id = $2,
 credential_hash = $3, credential_issued_at = $4, credential_expires_at = $5 WHERE client_id = $1`,
		clientID, rec.TokenID, rec.Hash, rec.IssuedAt.UTC(), rec.ExpiresAt.UTC()); err != nil {
		return fmt.Errorf("mcp registry: bind credential: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mcp registry: commit: %w", err)
	}
	return nil
}

// ---- operator decisions (each writes its ledger row in the same tx) ---------

// RevokeClient moves a client to revoked. It returns changed=false, and writes
// no second ledger row, when the client is already revoked.
func (s *Store) RevokeClient(ctx context.Context, clientID, by, reason string) (bool, error) {
	if strings.TrimSpace(reason) == "" || strings.TrimSpace(by) == "" {
		return false, errors.New("mcp registry: a revocation needs an operator identity and a reason")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, clientID, true)
	if err != nil {
		return false, err
	}
	if c.State == StateRevoked {
		return false, nil
	}
	if err := CanTransition(c.State, StateRevoked); err != nil {
		return false, err
	}
	at := s.now().UTC()
	if _, err := tx.Exec(ctx, `UPDATE mcp_clients SET state = 'revoked', revoked_at = $2, revoked_by = $3,
 revocation_reason = $4 WHERE client_id = $1`, clientID, at, by, reason); err != nil {
		return false, fmt.Errorf("mcp registry: revoke client: %w", err)
	}
	if err := s.ledger.RecordOperator(ctx, tx, audit.OperatorEntry{
		ClientID: clientID, Tool: audit.OperatorToolPrefix + "revoke-client", EgressClass: c.Locality,
	}); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("mcp registry: commit: %w", err)
	}
	return true, nil
}

// GrantInput adds one grant.
type GrantInput struct {
	ClientID string
	Kind     authz.GrantKind
	Value    string
	By       string
	// ConfirmClientID is the typed-back client id that a remote-inference grant
	// requires (D-08-5). It is honoured for no other grant.
	ConfirmClientID string
}

// ValidateGrant checks the kind and value vocabulary. Toolset values are
// checked against capability.ToolsetOrdinals here, not by a database CHECK.
func ValidateGrant(kind authz.GrantKind, value string) error {
	switch kind {
	case authz.GrantToolset:
		if !validToolset(value) {
			return fmt.Errorf("%w %q", ErrUnknownToolset, value)
		}
	case authz.GrantDataScope:
		if capability.DataScope(value) != capability.DataScopeCorpus {
			return fmt.Errorf("%w: data-scope must be %q", ErrInvalidGrant, capability.DataScopeCorpus)
		}
	case authz.GrantEgressClass:
		if capability.EgressClass(value) != capability.EgressRemote {
			return fmt.Errorf("%w: egress-class must be %q", ErrInvalidGrant, capability.EgressRemote)
		}
	default:
		return fmt.Errorf("%w: kind %q is not one of toolset, data-scope, egress-class", ErrInvalidGrant, kind)
	}
	return nil
}

func grantTool(verb string, kind authz.GrantKind, value string) string {
	return fmt.Sprintf("%s%s:%s:%s", audit.OperatorToolPrefix, verb, kind, value)
}

func grantLedger(c Client, kind authz.GrantKind, value, tool string) audit.OperatorEntry {
	e := audit.OperatorEntry{ClientID: c.ID, Tool: tool, EgressClass: c.Locality}
	switch kind {
	case authz.GrantToolset:
		e.Toolset = value
	case authz.GrantEgressClass:
		e.EgressClass = capability.EgressRemote
	}
	return e
}

// GrantAdd creates an active grant. changed=false (and no ledger row) when the
// same grant is already active. A remote-inference grant is refused unless
// ConfirmClientID equals ClientID byte for byte; without it nothing is
// persisted and the typed error carries the client for the consequence text.
func (s *Store) GrantAdd(ctx context.Context, in GrantInput) (bool, error) {
	if err := ValidateGrant(in.Kind, in.Value); err != nil {
		return false, err
	}
	if strings.TrimSpace(in.By) == "" {
		return false, errors.New("mcp registry: the granting operator identity is required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, in.ClientID, true)
	if err != nil {
		return false, err
	}
	if c.State == StateRevoked {
		return false, ErrClientRevoked
	}
	if in.Kind == authz.GrantEgressClass {
		switch {
		case in.ConfirmClientID == "":
			return false, &ConfirmationRequiredError{Client: c}
		case in.ConfirmClientID != in.ClientID:
			return false, ErrConfirmationMismatch
		}
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM mcp_client_grants
 WHERE client_id = $1 AND kind = $2 AND value = $3 AND revoked_at IS NULL)`,
		in.ClientID, string(in.Kind), in.Value).Scan(&exists); err != nil {
		return false, fmt.Errorf("mcp registry: read grant: %w", err)
	}
	if exists {
		return false, nil
	}
	gid, err := auth.GenerateTokenID()
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO mcp_client_grants (grant_id, client_id, kind, value, granted_at, granted_by)
 VALUES ($1, $2, $3, $4, $5, $6)`, gid, in.ClientID, string(in.Kind), in.Value, s.now().UTC(), in.By); err != nil {
		return false, fmt.Errorf("mcp registry: insert grant: %w", err)
	}
	if err := s.ledger.RecordOperator(ctx, tx, grantLedger(c, in.Kind, in.Value, grantTool("grant", in.Kind, in.Value))); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("mcp registry: commit: %w", err)
	}
	return true, nil
}

// GrantRevoke withdraws an active grant, effective on the client's next
// request. It needs no confirmation (it moves toward safety). ErrNoActiveGrant
// writes nothing.
func (s *Store) GrantRevoke(ctx context.Context, clientID string, kind authz.GrantKind, value, by string) error {
	if err := ValidateGrant(kind, value); err != nil {
		return err
	}
	if strings.TrimSpace(by) == "" {
		return errors.New("mcp registry: the revoking operator identity is required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, clientID, true)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE mcp_client_grants SET revoked_at = $4, revoked_by = $5
 WHERE client_id = $1 AND kind = $2 AND value = $3 AND revoked_at IS NULL`,
		clientID, string(kind), value, s.now().UTC(), by)
	if err != nil {
		return fmt.Errorf("mcp registry: revoke grant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNoActiveGrant
	}
	if err := s.ledger.RecordOperator(ctx, tx, grantLedger(c, kind, value, grantTool("revoke", kind, value))); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mcp registry: commit: %w", err)
	}
	return nil
}

// SourceAdd adds a source to the client's allow-list (D-08-7). changed=false,
// and no ledger row, when it is already active.
func (s *Store) SourceAdd(ctx context.Context, clientID, sourceID, by string) (bool, error) {
	if strings.TrimSpace(sourceID) == "" || strings.TrimSpace(by) == "" {
		return false, errors.New("mcp registry: a source id and an operator identity are required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, clientID, true)
	if err != nil {
		return false, err
	}
	if c.State == StateRevoked {
		return false, ErrClientRevoked
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM mcp_client_sources
 WHERE client_id = $1 AND source_id = $2 AND removed_at IS NULL)`, clientID, sourceID).Scan(&exists); err != nil {
		return false, fmt.Errorf("mcp registry: read source: %w", err)
	}
	if exists {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `INSERT INTO mcp_client_sources (client_id, source_id, added_at, added_by)
 VALUES ($1, $2, $3, $4)`, clientID, sourceID, s.now().UTC(), by); err != nil {
		return false, fmt.Errorf("mcp registry: insert source: %w", err)
	}
	if err := s.ledger.RecordOperator(ctx, tx, audit.OperatorEntry{
		ClientID: clientID, Tool: audit.OperatorToolPrefix + "source-add:" + sourceID, EgressClass: c.Locality,
	}); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("mcp registry: commit: %w", err)
	}
	return true, nil
}

// SourceRemove withdraws a source from the allow-list. ErrNoActiveSource
// writes nothing.
func (s *Store) SourceRemove(ctx context.Context, clientID, sourceID, by string) error {
	if strings.TrimSpace(sourceID) == "" || strings.TrimSpace(by) == "" {
		return errors.New("mcp registry: a source id and an operator identity are required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mcp registry: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	c, err := getClient(ctx, tx, clientID, true)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE mcp_client_sources SET removed_at = $3, removed_by = $4
 WHERE client_id = $1 AND source_id = $2 AND removed_at IS NULL`, clientID, sourceID, s.now().UTC(), by)
	if err != nil {
		return fmt.Errorf("mcp registry: remove source: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNoActiveSource
	}
	if err := s.ledger.RecordOperator(ctx, tx, audit.OperatorEntry{
		ClientID: clientID, Tool: audit.OperatorToolPrefix + "source-remove:" + sourceID, EgressClass: c.Locality,
	}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mcp registry: commit: %w", err)
	}
	return nil
}
