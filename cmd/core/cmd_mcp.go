package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/smackerel/smackerel/internal/config"
	"github.com/smackerel/smackerel/internal/mcp/audit"
	"github.com/smackerel/smackerel/internal/mcp/registry"
	"github.com/smackerel/smackerel/internal/mcp/registry/opcli"
)

// mcpOperatorLauncher is the command an operator types; it appears only in
// printed fix-it text.
const mcpOperatorLauncher = "./smackerel.sh mcp"

// runMCPCommand dispatches `smackerel-core mcp <client|grant|source> ...`
// (spec 109 Scope 08, design section 10.4). The engine is internal/mcp/registry/
// opcli so the integration lane drives the same code against real Postgres;
// this function only loads configuration and builds its environment.
//
// Exit codes: 0 success, 1 failure, 2 invocation error, 3 confirmation required.
func runMCPCommand(ctx context.Context, args []string) int {
	cfg, operator, err := loadAuthCLIConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "smackerel mcp: %v\n", err)
		return 1
	}
	env, closeDB, err := buildMCPOperatorEnv(ctx, cfg, operator, mcpEnv())
	if err != nil {
		fmt.Fprintf(os.Stderr, "smackerel mcp: %v\n", err)
		return 1
	}
	defer closeDB()
	return opcli.Run(ctx, env, args)
}

// mcpOperatorMintInput resolves the credential inputs from SST-derived values.
// It has no default for any of them: an absent audience, lifetime or signing
// material refuses the command (design section 10.3).
func mcpOperatorMintInput(cfg *config.Config, settings mcpSettings) (opcli.MintInput, error) {
	if cfg.Auth.SigningActivePrivateKey == "" || cfg.Auth.SigningActiveKeyID == "" {
		return opcli.MintInput{}, errors.New("auth.signing.active_private_key and active_key_id must be set to issue an MCP credential")
	}
	if cfg.Auth.AtRestHashingKey == "" {
		return opcli.MintInput{}, errors.New("auth.at_rest_hashing_key must be set to issue an MCP credential")
	}
	return opcli.MintInput{
		Audience:   settings.Audience,
		TTL:        settings.CredentialTTL,
		SigningKey: cfg.Auth.SigningActivePrivateKey,
		KeyID:      cfg.Auth.SigningActiveKeyID,
		Issuer:     "smackerel",
		HashKey:    cfg.Auth.AtRestHashingKey,
		Now:        time.Now,
	}, nil
}

// buildMCPOperatorEnv opens the database and assembles the operator environment
// from the SST-derived settings. It is a function of (cfg, env map) so a test
// can prove that an absent mcp.credential_ttl_hours refuses the command.
func buildMCPOperatorEnv(ctx context.Context, cfg *config.Config, operator string, env map[string]string) (opcli.Env, func(), error) {
	settings, err := resolveMCPSettings(env)
	if err != nil {
		return opcli.Env{}, nil, err
	}
	mint, err := mcpOperatorMintInput(cfg, settings)
	if err != nil {
		return opcli.Env{}, nil, err
	}
	manifest, err := buildMCPManifest(settings, mcpContextSources{}, "smackerel", "operator-cli")
	if err != nil {
		return opcli.Env{}, nil, err
	}
	pool, err := openReplayPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return opcli.Env{}, nil, fmt.Errorf("connect db: %w", err)
	}
	ledger, err := audit.NewWriter(pool, time.Now)
	if err != nil {
		pool.Close()
		return opcli.Env{}, nil, err
	}
	store, err := registry.NewStore(pool, time.Now, ledger)
	if err != nil {
		pool.Close()
		return opcli.Env{}, nil, err
	}
	return opcli.Env{
		Store: store, Manifest: manifest, Operator: operator, Mint: mint,
		Stdout: os.Stdout, Stderr: os.Stderr, Launcher: mcpOperatorLauncher,
	}, pool.Close, nil
}
