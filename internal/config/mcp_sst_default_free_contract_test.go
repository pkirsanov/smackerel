// Package config — spec 109 SCOPE-01 contract test for the three SST keys
// `mcp.knowledge_server`, `mcp.audience` and `mcp.max_request_bytes`.
//
// Under .github/instructions/smackerel-no-defaults.instructions.md none of them
// may be supplied by a fallback. A defaulted flag would turn a deleted SST key
// into a silent, permanent "off"; a defaulted audience would let every legacy
// first-party token (which carries no aud) satisfy the check meant to reject
// it. Two obligations, asserted separately so a failure names the right one:
//
//  1. DECLARED — each key exists in config/smackerel.yaml with a non-null,
//     correctly-typed scalar.
//  2. NO DEFAULT ON THE RESOLUTION PATH — the generator reads each key through
//     `required_value` (directly, or via `env_override_value`, whose own
//     fallthrough is `required_value`) and emits it with the fail-loud
//     `${VAR:?…}` form. No `${VAR:-…}`, `${VAR-…}`, `${VAR:=…}`, getenv with a
//     default, or `yaml_get … || VAR=…` shape may exist for these keys.
//
// The invariant is a pure function over text so the adversarial fixtures are
// literals and the real generator is never mutated.
package config

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type mcpSSTKey struct {
	yamlPath string
	envVar   string
	// readCall is the exact read the generator must contain.
	readCall string
	tag      string
}

var mcpSSTKeys = []mcpSSTKey{
	{"mcp.knowledge_server", "SMACKEREL_MCP_KNOWLEDGE_SERVER", "env_override_value mcp_knowledge_server mcp.knowledge_server", "!!bool"},
	{"mcp.audience", "SMACKEREL_MCP_AUDIENCE", "required_value mcp.audience", "!!str"},
	{"mcp.max_request_bytes", "SMACKEREL_MCP_MAX_REQUEST_BYTES", "required_value mcp.max_request_bytes", "!!int"},
	{"mcp.tool_timeout_seconds", "SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS", "required_value mcp.tool_timeout_seconds", "!!int"},
	{"mcp.active_topics_limit", "SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT", "required_value mcp.active_topics_limit", "!!int"},
	{"mcp.recall_limit", "SMACKEREL_MCP_RECALL_LIMIT", "required_value mcp.recall_limit", "!!int"},
	{"mcp.graph_limit", "SMACKEREL_MCP_GRAPH_LIMIT", "required_value mcp.graph_limit", "!!int"},
	{"mcp.credential_ttl_hours", "SMACKEREL_MCP_CREDENTIAL_TTL_HOURS", "required_value mcp.credential_ttl_hours", "!!int"},
	{"mcp.recall_query_max_chars", "SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS", "required_value mcp.recall_query_max_chars", "!!int"},
	{"mcp.rate_limit_per_client_per_minute", "SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE", "required_value mcp.rate_limit_per_client_per_minute", "!!int"},
	{"mcp.allowed_origins", "SMACKEREL_MCP_ALLOWED_ORIGINS_JSON", "required_json_value mcp.allowed_origins", "!!seq"},
}

type mcpSSTDoc struct {
	MCP struct {
		KnowledgeServer yaml.Node `yaml:"knowledge_server"`
		Audience        yaml.Node `yaml:"audience"`
		MaxRequestBytes yaml.Node `yaml:"max_request_bytes"`
		ToolTimeout     yaml.Node `yaml:"tool_timeout_seconds"`
		ActiveTopics    yaml.Node `yaml:"active_topics_limit"`
		RecallLimit     yaml.Node `yaml:"recall_limit"`
		GraphLimit      yaml.Node `yaml:"graph_limit"`
		CredentialTTL   yaml.Node `yaml:"credential_ttl_hours"`
		RecallQueryMax  yaml.Node `yaml:"recall_query_max_chars"`
		RateLimit       yaml.Node `yaml:"rate_limit_per_client_per_minute"`
		AllowedOrigins  yaml.Node `yaml:"allowed_origins"`
	} `yaml:"mcp"`
}

func assertMCPSSTHasNoDefault(sstYAML, resolution string) error {
	var doc mcpSSTDoc
	if err := yaml.Unmarshal([]byte(sstYAML), &doc); err != nil {
		return fmt.Errorf("contract violation: config/smackerel.yaml is not valid YAML: %w", err)
	}
	nodes := map[string]yaml.Node{
		"mcp.knowledge_server":     doc.MCP.KnowledgeServer,
		"mcp.audience":             doc.MCP.Audience,
		"mcp.max_request_bytes":    doc.MCP.MaxRequestBytes,
		"mcp.tool_timeout_seconds": doc.MCP.ToolTimeout,
		"mcp.active_topics_limit":  doc.MCP.ActiveTopics,
		"mcp.recall_limit":         doc.MCP.RecallLimit,
		"mcp.graph_limit":          doc.MCP.GraphLimit,
		"mcp.credential_ttl_hours": doc.MCP.CredentialTTL,

		"mcp.recall_query_max_chars":           doc.MCP.RecallQueryMax,
		"mcp.rate_limit_per_client_per_minute": doc.MCP.RateLimit,
		"mcp.allowed_origins":                  doc.MCP.AllowedOrigins,
	}
	for _, k := range mcpSSTKeys {
		n := nodes[k.yamlPath]
		if n.Kind == 0 {
			return fmt.Errorf("contract violation: config/smackerel.yaml does not declare %s", k.yamlPath)
		}
		if n.Tag != k.tag {
			return fmt.Errorf("contract violation: %s is %s (%q), want %s; an empty or null declaration is not a declaration", k.yamlPath, n.Tag, n.Value, k.tag)
		}
		if k.tag == "!!str" && strings.TrimSpace(n.Value) == "" {
			return fmt.Errorf("contract violation: %s is empty", k.yamlPath)
		}
		if !strings.Contains(resolution, k.readCall) {
			return fmt.Errorf("contract violation: the resolution path never calls %q; a missing SST key would resolve to empty instead of aborting generation", k.readCall)
		}
		if !strings.Contains(resolution, "${"+k.envVar+":?") {
			return fmt.Errorf("contract violation: %s is never emitted with the fail-loud ${%s:?…} form", k.envVar, k.envVar)
		}
		for _, shape := range []string{"${" + k.envVar + ":-", "${" + k.envVar + "-", "${" + k.envVar + ":="} {
			if strings.Contains(resolution, shape) {
				return fmt.Errorf("contract violation (smackerel-no-defaults): fallback shape %q on the resolution path", shape)
			}
		}
		if regexp.MustCompile(`(?i)getenv(?:or)?\(\s*"?` + regexp.QuoteMeta(k.envVar) + `"?\s*,`).MatchString(resolution) {
			return fmt.Errorf("contract violation (smackerel-no-defaults): %s read via a getenv-with-default", k.envVar)
		}
		if regexp.MustCompile(regexp.QuoteMeta(k.yamlPath) + `[^\n]*\|\|`).MatchString(resolution) {
			return fmt.Errorf("contract violation (smackerel-no-defaults): %s read with a `||` fallback; the key is REQUIRED and must abort", k.yamlPath)
		}
	}
	return nil
}

const mcpSSTBaselineYAML = `mcp:
  knowledge_server: false
  audience: "smackerel-mcp"
  max_request_bytes: 1048576
  tool_timeout_seconds: 10
  active_topics_limit: 20
  recall_limit: 10
  graph_limit: 25
  credential_ttl_hours: 8760
  recall_query_max_chars: 256
  rate_limit_per_client_per_minute: 30
  allowed_origins: []
`

const mcpSSTBaselineResolution = `SMACKEREL_MCP_KNOWLEDGE_SERVER="$(env_override_value mcp_knowledge_server mcp.knowledge_server)"
SMACKEREL_MCP_AUDIENCE="$(required_value mcp.audience)"
SMACKEREL_MCP_MAX_REQUEST_BYTES="$(required_value mcp.max_request_bytes)"
SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS="$(required_value mcp.tool_timeout_seconds)"
SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT="$(required_value mcp.active_topics_limit)"
SMACKEREL_MCP_RECALL_LIMIT="$(required_value mcp.recall_limit)"
SMACKEREL_MCP_GRAPH_LIMIT="$(required_value mcp.graph_limit)"
SMACKEREL_MCP_CREDENTIAL_TTL_HOURS="$(required_value mcp.credential_ttl_hours)"
SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS="$(required_value mcp.recall_query_max_chars)"
SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE="$(required_value mcp.rate_limit_per_client_per_minute)"
SMACKEREL_MCP_ALLOWED_ORIGINS_JSON="$(required_json_value mcp.allowed_origins)"
SMACKEREL_MCP_KNOWLEDGE_SERVER=${SMACKEREL_MCP_KNOWLEDGE_SERVER:?resolved empty}
SMACKEREL_MCP_AUDIENCE=${SMACKEREL_MCP_AUDIENCE:?resolved empty}
SMACKEREL_MCP_MAX_REQUEST_BYTES=${SMACKEREL_MCP_MAX_REQUEST_BYTES:?resolved empty}
SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS=${SMACKEREL_MCP_TOOL_TIMEOUT_SECONDS:?resolved empty}
SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT=${SMACKEREL_MCP_ACTIVE_TOPICS_LIMIT:?resolved empty}
SMACKEREL_MCP_RECALL_LIMIT=${SMACKEREL_MCP_RECALL_LIMIT:?resolved empty}
SMACKEREL_MCP_GRAPH_LIMIT=${SMACKEREL_MCP_GRAPH_LIMIT:?resolved empty}
SMACKEREL_MCP_CREDENTIAL_TTL_HOURS=${SMACKEREL_MCP_CREDENTIAL_TTL_HOURS:?resolved empty}
SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS=${SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS:?resolved empty}
SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE=${SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE:?resolved empty}
SMACKEREL_MCP_ALLOWED_ORIGINS_JSON=${SMACKEREL_MCP_ALLOWED_ORIGINS_JSON:?resolved empty}
`

func TestMCPSST_LiveFiles(t *testing.T) {
	sst := readRepoFile(t, "config/smackerel.yaml")
	gen := readRepoFile(t, "scripts/commands/config.sh")
	if err := assertMCPSSTHasNoDefault(sst, gen); err != nil {
		t.Fatal(err)
	}
}

func TestMCPSST_BaselineConformsAndAdversarialMutationsAreRefused(t *testing.T) {
	if err := assertMCPSSTHasNoDefault(mcpSSTBaselineYAML, mcpSSTBaselineResolution); err != nil {
		t.Fatalf("baseline must conform (anti-tautology): %v", err)
	}
	mut := func(src, old, repl string) string {
		t.Helper()
		if !strings.Contains(src, old) {
			t.Fatalf("stale fixture: %q", old)
		}
		return strings.Replace(src, old, repl, 1)
	}
	for name, c := range map[string]struct{ yaml, res string }{
		"colon-dash default on flag":    {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_KNOWLEDGE_SERVER:?resolved empty}", "${SMACKEREL_MCP_KNOWLEDGE_SERVER:-false}")},
		"colon-dash default on aud":     {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_AUDIENCE:?resolved empty}", "${SMACKEREL_MCP_AUDIENCE:-smackerel-mcp}")},
		"bare emission":                 {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_MAX_REQUEST_BYTES:?resolved empty}", "$SMACKEREL_MCP_MAX_REQUEST_BYTES")},
		"|| fallback read":              {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, `"$(required_value mcp.audience)"`, `"$(yaml_get mcp.audience)" || X=""`)},
		"getenv with default":           {mcpSSTBaselineYAML, mcpSSTBaselineResolution + `a := os.Getenv("SMACKEREL_MCP_AUDIENCE", "smackerel-mcp")` + "\n"},
		"key removed from yaml":         {mut(mcpSSTBaselineYAML, "  audience: \"smackerel-mcp\"\n", ""), mcpSSTBaselineResolution},
		"null flag":                     {mut(mcpSSTBaselineYAML, "knowledge_server: false", "knowledge_server:"), mcpSSTBaselineResolution},
		"empty audience":                {mut(mcpSSTBaselineYAML, `audience: "smackerel-mcp"`, `audience: ""`), mcpSSTBaselineResolution},
		"string bound":                  {mut(mcpSSTBaselineYAML, "max_request_bytes: 1048576", `max_request_bytes: "big"`), mcpSSTBaselineResolution},
		"ttl colon-dash default":        {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_CREDENTIAL_TTL_HOURS:?resolved empty}", "${SMACKEREL_MCP_CREDENTIAL_TTL_HOURS:-8760}")},
		"ttl key removed from yaml":     {mut(mcpSSTBaselineYAML, "  credential_ttl_hours: 8760\n", ""), mcpSSTBaselineResolution},
		"ttl string value":              {mut(mcpSSTBaselineYAML, "credential_ttl_hours: 8760", `credential_ttl_hours: "a year"`), mcpSSTBaselineResolution},
		"query max colon-dash default":  {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS:?resolved empty}", "${SMACKEREL_MCP_RECALL_QUERY_MAX_CHARS:-256}")},
		"query max key removed":         {mut(mcpSSTBaselineYAML, "  recall_query_max_chars: 256\n", ""), mcpSSTBaselineResolution},
		"rate limit colon-dash default": {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE:?resolved empty}", "${SMACKEREL_MCP_RATE_LIMIT_PER_CLIENT_PER_MINUTE:-30}")},
		"rate limit key removed":        {mut(mcpSSTBaselineYAML, "  rate_limit_per_client_per_minute: 30\n", ""), mcpSSTBaselineResolution},
		"rate limit string value":       {mut(mcpSSTBaselineYAML, "rate_limit_per_client_per_minute: 30", `rate_limit_per_client_per_minute: "thirty"`), mcpSSTBaselineResolution},
		"origins key removed":           {mut(mcpSSTBaselineYAML, "  allowed_origins: []\n", ""), mcpSSTBaselineResolution},
		"origins null":                  {mut(mcpSSTBaselineYAML, "allowed_origins: []", "allowed_origins:"), mcpSSTBaselineResolution},
		"origins scalar":                {mut(mcpSSTBaselineYAML, "allowed_origins: []", `allowed_origins: "*"`), mcpSSTBaselineResolution},
		"origins || [] fallback read":   {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, `"$(required_json_value mcp.allowed_origins)"`, `"$(yaml_get_json mcp.allowed_origins)" || X="[]"`)},
		"origins colon-dash default":    {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, "${SMACKEREL_MCP_ALLOWED_ORIGINS_JSON:?resolved empty}", "${SMACKEREL_MCP_ALLOWED_ORIGINS_JSON:-[]}")},
		"ttl || fallback read":          {mcpSSTBaselineYAML, mut(mcpSSTBaselineResolution, `"$(required_value mcp.credential_ttl_hours)"`, `"$(yaml_get mcp.credential_ttl_hours)" || X=8760`)},
	} {
		if err := assertMCPSSTHasNoDefault(c.yaml, c.res); err == nil {
			t.Errorf("%s: contract accepted a defaulted/degraded shape", name)
		}
	}
}
