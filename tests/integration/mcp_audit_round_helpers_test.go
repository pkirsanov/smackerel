//go:build integration

// Spec 109 audit round — shared helpers for the integration lane. The three
// audit-round bounds come from the SST through the generated test env (the lane
// exports it), never from a literal in a test, and a missing or malformed value
// FAILS the test: there is no default here either (smackerel-no-defaults).
package integration

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/transport"
)

// mcpSSTPositiveInt reads one positive-integer SST value from the generated env.
func mcpSSTPositiveInt(t *testing.T, key string) int {
	t.Helper()
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		t.Fatalf("%s is not set: run via `./smackerel.sh test integration`, which exports the generated test env (no test default exists)", key)
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		t.Fatalf("%s = %q, want a positive integer", key, raw)
	}
	return n
}

// mcpSSTOrigins reads mcp.allowed_origins (a JSON array) from the generated env.
func mcpSSTOrigins(t *testing.T) []string {
	t.Helper()
	raw, ok := os.LookupEnv("SMACKEREL_MCP_ALLOWED_ORIGINS_JSON")
	if !ok || raw == "" {
		t.Fatal("SMACKEREL_MCP_ALLOWED_ORIGINS_JSON is not set: run via `./smackerel.sh test integration` (no test default exists)")
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		t.Fatalf("SMACKEREL_MCP_ALLOWED_ORIGINS_JSON = %q, want a JSON array of strings: %v", raw, err)
	}
	return out
}

func mcpRecallQueryMaxChars(t *testing.T) int {
	return mcpSSTPositiveInt(t, "SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS")
}

func mcpRateLimitPerClient(t *testing.T) int {
	return mcpSSTPositiveInt(t, "SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE")
}

// mcpWithSSTBounds completes a transport.Config with the SST rate limit and
// origin allow-list.
func mcpWithSSTBounds(t *testing.T, cfg transport.Config) transport.Config {
	t.Helper()
	cfg.RateLimitPerClientPerMinute = mcpRateLimitPerClient(t)
	cfg.AllowedOrigins = mcpSSTOrigins(t)
	return cfg
}
