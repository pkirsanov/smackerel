package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/registry"
	"github.com/smackerel/smackerel/internal/mcp/transport"
	"github.com/smackerel/smackerel/internal/mcpdomain"
)

// mcpContextSources are the production domain services behind the `context`
// toolset (spec 109 SCOPE-02); the adapters live in internal/mcpdomain so the
// integration lane exercises the same code cmd/core wires.
type mcpContextSources = mcpdomain.Sources

// newMCPContextSources adapts the booted synthesis and topic-lifecycle
// services. A nil service yields a nil source, which registers its tool as
// not-ready rather than serving a fabricated answer.
var newMCPContextSources = mcpdomain.NewSources

// Generated-env keys for the MCP knowledge server (spec 109 §15). Declared as
// mcp.knowledge_server / mcp.audience / mcp.max_request_bytes in
// config/smackerel.yaml and emitted by scripts/commands/config.sh with the
// fail-loud ${VAR:?...} form.
const (
	mcpKnowledgeServerEnvVar = "SMACKEREL_MCP_KNOWLEDGE_SERVER"
	mcpAudienceEnvVar        = "SMACKEREL_MCP_AUDIENCE"
	mcpMaxRequestBytesEnvVar = "SMACKEREL_MCP_MAX_REQUEST_BYTES"
	// Spec 109 SCOPE-02: the per-tool timeout and the active-topics bound of the
	// `context` toolset. Neither has a code default.
	mcpToolTimeoutEnvVar       = "SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS"
	mcpActiveTopicsLimitEnvVar = "SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT"
	mcpRecallLimitEnvVar       = "SMACKEREL_MCP_RECALL_LIMIT"
	mcpGraphLimitEnvVar        = "SMACKEREL_MCP_GRAPH_LIMIT"
	// Spec 109 SCOPE-08: lifetime of an operator-issued MCP client credential.
	mcpCredentialTTLEnvVar = "SMACKEREL_MCP_CREDENTIAL_TTL_HOURS"
	// Spec 109 audit round (design.md section 11): the recall query length
	// bound, the per-client request budget and the browser-origin allow-list.
	// None has a code default; absent or malformed is a boot refusal.
	mcpRecallQueryMaxCharsEnvVar = "SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS"
	mcpRateLimitPerClientEnvVar  = "SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE"
	mcpAllowedOriginsJSONEnvVar  = "SMACKEREL_MCP_ALLOWED_ORIGINS_JSON"

	// mcpMountPath is the /mcp mount on the EXISTING smackerel-core listener:
	// no new port, no new service, no new container.
	mcpMountPath = "/mcp"
)

// mcpSettings is the resolved, validated MCP configuration.
type mcpSettings struct {
	Enabled         bool
	Audience        auth.Audience
	MaxRequestBytes int64
	// ToolTimeout is the per-tool dispatch deadline (mcp.tool_timeout_seconds).
	ToolTimeout time.Duration
	// ActiveTopicsLimit bounds smackerel_active_topics (mcp.active_topics_limit).
	ActiveTopicsLimit int
	// RecallLimit bounds smackerel_recall (mcp.recall_limit).
	RecallLimit int
	// GraphLimit bounds the neighbours of smackerel_graph_neighbors and the
	// linked artifacts of smackerel_graph_topic (mcp.graph_limit).
	GraphLimit int
	// CredentialTTL is the lifetime of a credential minted by `mcp client issue`
	// (mcp.credential_ttl_hours). No code default.
	CredentialTTL time.Duration
	// RecallQueryMaxChars bounds the smackerel_recall query in characters
	// (mcp.recall_query_max_chars). No code default.
	RecallQueryMaxChars int
	// RateLimitPerClientPerMinute is the per-client /mcp request budget
	// (mcp.rate_limit_per_client_per_minute). No code default.
	RateLimitPerClientPerMinute int
	// AllowedOrigins is the browser-origin allow-list (mcp.allowed_origins). An
	// explicit empty list allows none. No code default.
	AllowedOrigins []string
}

// mcpEnv snapshots the three keys with os.LookupEnv (not os.Getenv) so an
// absent key stays distinguishable from an empty one.
func mcpEnv() map[string]string {
	env := map[string]string{}
	for _, k := range []string{mcpKnowledgeServerEnvVar, mcpAudienceEnvVar, mcpMaxRequestBytesEnvVar, mcpToolTimeoutEnvVar, mcpActiveTopicsLimitEnvVar, mcpRecallLimitEnvVar, mcpGraphLimitEnvVar, mcpCredentialTTLEnvVar, mcpRecallQueryMaxCharsEnvVar, mcpRateLimitPerClientEnvVar, mcpAllowedOriginsJSONEnvVar} {
		if v, present := os.LookupEnv(k); present {
			env[k] = v
		}
	}
	return env
}

// resolveMCPSettings has NO default for any key. Absent, empty or malformed is
// a boot refusal naming the key: silently selecting "off" from a missing flag
// would make a deleted SST key look like a deliberate configuration, and a
// defaulted audience would admit the legacy tokens it exists to reject. The
// returned settings are meaningless when err is non-nil.
func resolveMCPSettings(env map[string]string) (mcpSettings, error) {
	var s mcpSettings

	flag, present := env[mcpKnowledgeServerEnvVar]
	if !present || flag == "" {
		return s, fmt.Errorf("%s is absent or empty — refusing to start (spec 109: the mcpKnowledgeServer flag has no fallback default). Set mcp.knowledge_server in config/smackerel.yaml and run ./smackerel.sh config generate", mcpKnowledgeServerEnvVar)
	}
	switch flag {
	case "true":
		s.Enabled = true
	case "false":
		s.Enabled = false
	default:
		return s, fmt.Errorf("%s has value %q, which is neither \"true\" nor \"false\" — refusing to start (spec 109: a malformed flag selects neither state)", mcpKnowledgeServerEnvVar, flag)
	}

	aud, present := env[mcpAudienceEnvVar]
	if !present || aud == "" {
		return s, fmt.Errorf("%s is absent or empty — refusing to start (spec 109 D3: an empty MCP audience would admit every legacy first-party token). Set mcp.audience in config/smackerel.yaml and run ./smackerel.sh config generate", mcpAudienceEnvVar)
	}
	s.Audience = auth.Audience(aud)

	raw, present := env[mcpMaxRequestBytesEnvVar]
	if !present || raw == "" {
		return s, fmt.Errorf("%s is absent or empty — refusing to start (spec 109: the /mcp request bound has no default). Set mcp.max_request_bytes in config/smackerel.yaml and run ./smackerel.sh config generate", mcpMaxRequestBytesEnvVar)
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return s, fmt.Errorf("%s has value %q, which is not a positive integer — refusing to start", mcpMaxRequestBytesEnvVar, raw)
	}
	s.MaxRequestBytes = n

	secs, err := requiredPositiveInt(env, mcpToolTimeoutEnvVar, "mcp.tool_timeout_seconds", "the per-tool timeout has no default")
	if err != nil {
		return s, err
	}
	s.ToolTimeout = time.Duration(secs) * time.Second

	lim, err := requiredPositiveInt(env, mcpActiveTopicsLimitEnvVar, "mcp.active_topics_limit", "the active-topics bound has no default")
	if err != nil {
		return s, err
	}
	s.ActiveTopicsLimit = int(lim)

	rl, err := requiredPositiveInt(env, mcpRecallLimitEnvVar, "mcp.recall_limit", "the recall bound has no default")
	if err != nil {
		return s, err
	}
	s.RecallLimit = int(rl)

	gl, err := requiredPositiveInt(env, mcpGraphLimitEnvVar, "mcp.graph_limit", "the graph traversal bound has no default")
	if err != nil {
		return s, err
	}
	s.GraphLimit = int(gl)

	ttl, err := requiredPositiveInt(env, mcpCredentialTTLEnvVar, "mcp.credential_ttl_hours", "the MCP credential lifetime has no default")
	if err != nil {
		return s, err
	}
	s.CredentialTTL = time.Duration(ttl) * time.Hour

	qc, err := requiredPositiveInt(env, mcpRecallQueryMaxCharsEnvVar, "mcp.recall_query_max_chars", "the recall query length bound has no default")
	if err != nil {
		return s, err
	}
	s.RecallQueryMaxChars = int(qc)

	rpm, err := requiredPositiveInt(env, mcpRateLimitPerClientEnvVar, "mcp.rate_limit_per_client_per_minute", "the per-client rate limit has no default")
	if err != nil {
		return s, err
	}
	s.RateLimitPerClientPerMinute = int(rpm)

	origins, err := requiredStringList(env, mcpAllowedOriginsJSONEnvVar, "mcp.allowed_origins", "the browser-origin allow-list has no default; an explicit empty list is required to allow none")
	if err != nil {
		return s, err
	}
	s.AllowedOrigins = origins
	return s, nil
}

// requiredStringList reads one MCP JSON string-array key with no fallback:
// absent, empty, not a JSON array of non-empty strings, or a JSON null is a
// refusal naming the key. "[]" is a valid, explicit "none".
func requiredStringList(env map[string]string, envVar, yamlKey, why string) ([]string, error) {
	raw, present := env[envVar]
	if !present || strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("%s is absent or empty — refusing to start (spec 109: %s). Set %s in config/smackerel.yaml and run ./smackerel.sh config generate", envVar, why, yamlKey)
	}
	var list []string
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&list); err != nil || dec.More() || list == nil {
		return nil, fmt.Errorf("%s has value %q, which is not a JSON array of strings — refusing to start", envVar, raw)
	}
	for _, o := range list {
		if strings.TrimSpace(o) == "" {
			return nil, fmt.Errorf("%s contains an empty origin — refusing to start", envVar)
		}
	}
	return list, nil
}

// requiredPositiveInt reads one MCP integer key with no fallback: absent,
// empty, non-numeric or non-positive is a refusal naming the key.
func requiredPositiveInt(env map[string]string, envVar, yamlKey, why string) (int64, error) {
	raw, present := env[envVar]
	if !present || raw == "" {
		return 0, fmt.Errorf("%s is absent or empty — refusing to start (spec 109: %s). Set %s in config/smackerel.yaml and run ./smackerel.sh config generate", envVar, why, yamlKey)
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s has value %q, which is not a positive integer — refusing to start", envVar, raw)
	}
	return n, nil
}

// mcpVerifyOptions builds the gate-1 verifier inputs from the auth signing
// material. It deliberately does NOT depend on cfg.Auth.Enabled: the MCP
// authorizer is independent of the first-party bearer middleware (D3).
func mcpVerifyOptions(cfg *config.Config) (auth.VerifyOptions, error) {
	if cfg.Auth.SigningActivePrivateKey == "" || cfg.Auth.SigningActiveKeyID == "" {
		return auth.VerifyOptions{}, errors.New("mcp.knowledge_server is true but auth.signing.active_private_key / active_key_id are unset — no MCP credential could ever verify; refusing to mount /mcp")
	}
	pub, err := auth.PublicHexFromSecretHex(cfg.Auth.SigningActivePrivateKey)
	if err != nil {
		return auth.VerifyOptions{}, fmt.Errorf("mcp: derive verification key: %w", err)
	}
	return auth.VerifyOptions{
		ActivePublicKey:    pub,
		ActiveKeyID:        cfg.Auth.SigningActiveKeyID,
		PriorPublicKey:     cfg.Auth.SigningPriorPublicKey,
		PriorKeyID:         cfg.Auth.SigningPriorKeyID,
		Issuer:             "smackerel",
		ClockSkewTolerance: time.Duration(cfg.Auth.ClockSkewToleranceSeconds) * time.Second,
		Now:                time.Now,
	}, nil
}

// buildMCPManifest assembles the exported capability manifest. The server
// (mountMCP) and the operator's effective view (`smackerel-core mcp client
// effective`) both call it, so the two describe the same catalog. The operator
// command passes empty sources: descriptors then exist with their toolset, data
// scope and egress class but report not-ready, and the effective view never
// evaluates readiness (design section 10.8).
func buildMCPManifest(settings mcpSettings, ctxSources mcpContextSources, serverName, serverVersion string) ([]capability.Descriptor, error) {
	ctxManifest, err := capability.ContextManifest(capability.ContextDeps{
		Briefs:            ctxSources.Briefs,
		Topics:            ctxSources.Topics,
		ActiveTopicsLimit: settings.ActiveTopicsLimit,
		ToolTimeout:       settings.ToolTimeout,
		ServerName:        serverName,
		ServerVersion:     serverVersion,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: export manifest is invalid: %w", err)
	}
	memManifest, err := capability.MemoryManifest(capability.MemoryDeps{
		Memory: ctxSources.Memory, RecallLimit: settings.RecallLimit, QueryMaxChars: settings.RecallQueryMaxChars, ToolTimeout: settings.ToolTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: memory-read manifest is invalid: %w", err)
	}
	personManifest, err := capability.PersonManifest(capability.PersonDeps{
		People: ctxSources.People, CandidateLimit: settings.GraphLimit, ToolTimeout: settings.ToolTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: person-context manifest is invalid: %w", err)
	}
	graphManifest, err := capability.GraphManifest(capability.GraphDeps{
		Graph: ctxSources.Graph, GraphLimit: settings.GraphLimit, ToolTimeout: settings.ToolTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: graph-read manifest is invalid: %w", err)
	}
	manifest, err := capability.Manifest(ctxManifest, memManifest, personManifest, graphManifest)
	if err != nil {
		return nil, fmt.Errorf("mcp: export manifest is invalid: %w", err)
	}
	return manifest, nil
}

// mcpDB is the database surface /mcp needs: the audit ledger's INSERT and the
// registry's reads. A *pgxpool.Pool satisfies it.
type mcpDB interface {
	audit.Execer
	registry.DB
}

// mountMCP mounts the stateless /mcp endpoint on the existing chi router. It
// registers nothing on internal/api's bearer-authenticated groups and is NOT
// an assistant TransportAdapter. A disabled flag mounts nothing at all: the
// path does not exist on the listener.
func mountMCP(router http.Handler, settings mcpSettings, cfg *config.Config, db mcpDB, serverVersion string, ctxSources mcpContextSources) error {
	if !settings.Enabled {
		slog.Info("mcp knowledge server not mounted", "env_var", mcpKnowledgeServerEnvVar, "enabled", false)
		return nil
	}
	mux, ok := router.(*chi.Mux)
	if !ok {
		return fmt.Errorf("mcp: api.NewRouter must return *chi.Mux for /mcp mounting; got %T", router)
	}
	if db == nil {
		return errors.New("mcp: a database handle is required for the audit ledger")
	}
	const serverName = "smackerel"
	manifest, err := buildMCPManifest(settings, ctxSources, serverName, serverVersion)
	if err != nil {
		return err
	}
	opts, err := mcpVerifyOptions(cfg)
	if err != nil {
		return err
	}
	ledger, err := audit.NewWriter(db, time.Now)
	if err != nil {
		return err
	}
	// Gate 1b: grants, revocation and sources are read from the client registry
	// on every request (design section 10.2). There is no cache.
	clients, err := registry.NewStore(db, time.Now, ledger)
	if err != nil {
		return err
	}
	verifier, err := authz.NewVerifier(opts, settings.Audience, clients)
	if err != nil {
		return err
	}
	srv, err := transport.New(transport.Config{
		Verifier:        verifier,
		Manifest:        func() []capability.Descriptor { return append([]capability.Descriptor(nil), manifest...) },
		Audit:           ledger,
		ServerName:      serverName,
		ServerVersion:   serverVersion,
		MaxRequestBytes: settings.MaxRequestBytes,
		// Audit-round bounds (design.md section 11): both come from the SST and
		// have no code default.
		RateLimitPerClientPerMinute: settings.RateLimitPerClientPerMinute,
		AllowedOrigins:              append([]string(nil), settings.AllowedOrigins...),
	})
	if err != nil {
		return err
	}
	mux.Handle(mcpMountPath, srv)
	slog.Info("mcp knowledge server mounted",
		"path", mcpMountPath, "tools_exported", len(manifest))
	return nil
}
