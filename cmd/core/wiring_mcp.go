package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/smackerel/smackerel/internal/auth"
	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
	"github.com/smackerel/smackerel/internal/mcp/transport"
)

// Generated-env keys for the MCP knowledge server (spec 109 §15). Declared as
// mcp.knowledge_server / mcp.audience / mcp.max_request_bytes in
// config/smackerel.yaml and emitted by scripts/commands/config.sh with the
// fail-loud ${VAR:?...} form.
const (
	mcpKnowledgeServerEnvVar = "SMACKEREL_MCP_KNOWLEDGE_SERVER"
	mcpAudienceEnvVar        = "SMACKEREL_MCP_AUDIENCE"
	mcpMaxRequestBytesEnvVar = "SMACKEREL_MCP_MAX_REQUEST_BYTES"

	// mcpMountPath is the /mcp mount on the EXISTING smackerel-core listener:
	// no new port, no new service, no new container.
	mcpMountPath = "/mcp"
)

// mcpSettings is the resolved, validated MCP configuration.
type mcpSettings struct {
	Enabled         bool
	Audience        auth.Audience
	MaxRequestBytes int64
}

// mcpEnv snapshots the three keys with os.LookupEnv (not os.Getenv) so an
// absent key stays distinguishable from an empty one.
func mcpEnv() map[string]string {
	env := map[string]string{}
	for _, k := range []string{mcpKnowledgeServerEnvVar, mcpAudienceEnvVar, mcpMaxRequestBytesEnvVar} {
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
	return s, nil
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

// mountMCP mounts the stateless /mcp endpoint on the existing chi router. It
// registers nothing on internal/api's bearer-authenticated groups and is NOT
// an assistant TransportAdapter. A disabled flag mounts nothing at all: the
// path does not exist on the listener.
func mountMCP(router http.Handler, settings mcpSettings, cfg *config.Config, db audit.Execer, serverVersion string) error {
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
	manifest := capability.Manifest()
	if err := capability.Validate(manifest); err != nil {
		return fmt.Errorf("mcp: export manifest is invalid: %w", err)
	}
	opts, err := mcpVerifyOptions(cfg)
	if err != nil {
		return err
	}
	verifier, err := authz.NewVerifier(opts, settings.Audience)
	if err != nil {
		return err
	}
	ledger, err := audit.NewWriter(db, time.Now)
	if err != nil {
		return err
	}
	srv, err := transport.New(transport.Config{
		Verifier:        verifier,
		Manifest:        capability.Manifest,
		Audit:           ledger,
		ServerName:      "smackerel",
		ServerVersion:   serverVersion,
		MaxRequestBytes: settings.MaxRequestBytes,
	})
	if err != nil {
		return err
	}
	mux.Handle(mcpMountPath, srv)
	slog.Info("mcp knowledge server mounted",
		"path", mcpMountPath, "tools_exported", len(manifest))
	return nil
}
