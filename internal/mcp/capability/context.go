package capability

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/smackerel/smackerel/internal/agent"
)

// The three `context` tools (spec 109 D5 Tool Inventory, Scope 02). Each is an
// explicit Descriptor row under its D5 wire name; the name is a literal here,
// never derived from agent.All(), a struct field or a map key.
const (
	ToolActiveTopics  ToolID = "smackerel_active_topics"
	ToolDailyBrief    ToolID = "smackerel_daily_brief"
	ToolServerContext ToolID = "smackerel_server_context"
)

// Brief is the latest synthesised daily brief as the synthesis service holds it.
type Brief struct {
	Date        string
	Text        string
	WordCount   int
	IsQuiet     bool
	GeneratedAt time.Time
}

// BriefSource is the synthesis-service seam behind smackerel_daily_brief. The
// production adapter lives in cmd/core and wraps internal/digest; this package
// owns the port so it never imports a database driver. ok is false when the
// service holds no brief yet (an honest empty state, not an error).
type BriefSource interface {
	LatestBrief(ctx context.Context) (b Brief, ok bool, err error)
}

// Topic is one active topic with its lifecycle state.
type Topic struct {
	Name            string
	LifecycleState  string
	CaptureCount30d int
	Momentum        float64
}

// TopicSource is the lifecycle-service seam behind smackerel_active_topics.
// limit is the SST-supplied bound (mcp.active_topics_limit).
type TopicSource interface {
	ActiveTopics(ctx context.Context, limit int) ([]Topic, error)
}

// ContextDeps are the collaborators of the `context` toolset. Every field is
// supplied by the caller (cmd/core resolves them from the SST); there is no
// default for any of them. A nil source is legal and honest: it registers the
// tool with Readiness.Available=false instead of a handler that fabricates.
type ContextDeps struct {
	Briefs            BriefSource
	Topics            TopicSource
	ActiveTopicsLimit int
	ToolTimeout       time.Duration
	ServerName        string
	ServerVersion     string
}

// ContextManifest builds the validated export manifest for the `context`
// toolset, in D5 T2 order (toolset ordinal, name ascending). It is a slice.
func ContextManifest(d ContextDeps) ([]Descriptor, error) {
	switch {
	case d.ActiveTopicsLimit <= 0:
		return nil, errors.New("capability: ActiveTopicsLimit must be > 0 (mcp.active_topics_limit)")
	case d.ToolTimeout <= 0:
		return nil, errors.New("capability: ToolTimeout must be > 0 (mcp.tool_timeout_seconds)")
	case d.ServerName == "" || d.ServerVersion == "":
		return nil, errors.New("capability: ServerName and ServerVersion are required")
	}
	local := Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}
	emptyIn := Schema{"type": "object", "properties": map[string]any{}, "additionalProperties": false}

	ready := func(ok bool, reason string) func(context.Context) Readiness {
		return func(context.Context) Readiness {
			if ok {
				return Readiness{Available: true}
			}
			return Readiness{Reason: reason}
		}
	}

	ds := []Descriptor{
		{
			ID:          ToolActiveTopics,
			Description: "The currently-active topics from the lifecycle service, each with its lifecycle state.",
			Toolset:     ToolsetContext,
			Input:       emptyIn,
			Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"topics": map[string]any{"type": "array", "items": map[string]any{
					"type": "object", "additionalProperties": false,
					"properties": map[string]any{
						"name":              map[string]any{"type": "string"},
						"lifecycle_state":   map[string]any{"type": "string"},
						"capture_count_30d": map[string]any{"type": "integer"},
						"momentum":          map[string]any{"type": "number"},
					},
				}},
			}},
			RequiredScopes:       []Scope{"mcp:context"},
			Egress:               EgressLocal,
			DerivedAcrossSources: true,
			Annotations:          local,
			Provenance:           ProvenanceNone,
			Readiness:            ready(d.Topics != nil, "lifecycle service is not wired"),
			Timeout:              d.ToolTimeout,
			Handler:              activeTopicsHandler(d.Topics, d.ActiveTopicsLimit),
		},
		{
			ID:          ToolDailyBrief,
			Description: "The latest daily brief from the synthesis service.",
			Toolset:     ToolsetContext,
			Input:       emptyIn,
			Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"has_brief":    map[string]any{"type": "boolean"},
				"date":         map[string]any{"type": "string"},
				"text":         map[string]any{"type": "string"},
				"word_count":   map[string]any{"type": "integer"},
				"is_quiet":     map[string]any{"type": "boolean"},
				"generated_at": map[string]any{"type": "string"},
			}},
			RequiredScopes:       []Scope{"mcp:context"},
			Egress:               EgressLocal,
			DerivedAcrossSources: true,
			Annotations:          local,
			Provenance:           ProvenanceNone,
			Readiness:            ready(d.Briefs != nil, "synthesis service is not wired"),
			Timeout:              d.ToolTimeout,
			Handler:              dailyBriefHandler(d.Briefs),
		},
		{
			ID:          ToolServerContext,
			Description: "Server identity, the protocol version in effect, the toolsets this credential is granted, and per-tool readiness.",
			Toolset:     ToolsetContext,
			Input:       emptyIn,
			Output: Schema{"type": "object", "additionalProperties": false, "properties": map[string]any{
				"server":           map[string]any{"type": "object"},
				"protocol_version": map[string]any{"type": "string"},
				"granted_toolsets": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"tools":            map[string]any{"type": "array"},
			}},
			RequiredScopes: []Scope{"mcp:context"},
			Egress:         EgressLocal,
			Annotations:    local,
			Provenance:     ProvenanceNone,
			Readiness:      ready(true, ""),
			Timeout:        d.ToolTimeout,
			Handler:        serverContextHandler(d.ServerName, d.ServerVersion),
		},
	}
	if err := Validate(ds); err != nil {
		return nil, err
	}
	return ds, nil
}

// requireNoArguments enforces the closed input schema: these tools take no
// arguments, so anything beyond an absent value, null or {} is a schema
// violation (the §12 invalid-params carve-out).
func requireNoArguments(raw []byte) error {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(t, &m); err != nil || len(m) != 0 {
		return &OutcomeError{Outcome: agent.OutcomeInputSchemaViolation}
	}
	return nil
}

type briefOut struct {
	HasBrief    bool   `json:"has_brief"`
	Date        string `json:"date"`
	Text        string `json:"text"`
	WordCount   int    `json:"word_count"`
	IsQuiet     bool   `json:"is_quiet"`
	GeneratedAt string `json:"generated_at"`
}

func dailyBriefHandler(src BriefSource) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		if err := requireNoArguments(inv.Arguments); err != nil {
			return Result{}, err
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		b, ok, err := src.LatestBrief(ctx)
		if err != nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		if !ok {
			return Result{Content: briefOut{}}, nil
		}
		return Result{Content: briefOut{
			HasBrief: true, Date: b.Date, Text: b.Text, WordCount: b.WordCount,
			IsQuiet: b.IsQuiet, GeneratedAt: b.GeneratedAt.UTC().Format(time.RFC3339),
		}}, nil
	}
}

type topicOut struct {
	Name            string  `json:"name"`
	LifecycleState  string  `json:"lifecycle_state"`
	CaptureCount30d int     `json:"capture_count_30d"`
	Momentum        float64 `json:"momentum"`
}

type topicsOut struct {
	Topics []topicOut `json:"topics"`
}

func activeTopicsHandler(src TopicSource, limit int) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		if err := requireNoArguments(inv.Arguments); err != nil {
			return Result{}, err
		}
		if src == nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError}
		}
		ts, err := src.ActiveTopics(ctx, limit)
		if err != nil {
			return Result{}, &OutcomeError{Outcome: agent.OutcomeToolError, Cause: err}
		}
		out := topicsOut{Topics: make([]topicOut, 0, len(ts))}
		for _, t := range ts {
			out.Topics = append(out.Topics, topicOut{t.Name, t.LifecycleState, t.CaptureCount30d, t.Momentum})
		}
		return Result{Content: out}, nil
	}
}

type serverInfoOut struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type toolStatusOut struct {
	Name      string `json:"name"`
	Toolset   string `json:"toolset"`
	Available bool   `json:"available"`
}

type serverContextOut struct {
	Server          serverInfoOut   `json:"server"`
	ProtocolVersion string          `json:"protocol_version"`
	GrantedToolsets []string        `json:"granted_toolsets"`
	Tools           []toolStatusOut `json:"tools"`
}

// serverContextHandler reports state that varies with the presented
// credential: its granted toolsets and the readiness of the tools in them. It
// reads only the Invocation (built from THIS request), never a session.
func serverContextHandler(name, version string) func(context.Context, Invocation) (Result, error) {
	return func(ctx context.Context, inv Invocation) (Result, error) {
		if err := requireNoArguments(inv.Arguments); err != nil {
			return Result{}, err
		}
		if inv.ToolStatuses == nil {
			return Result{}, fmt.Errorf("capability: %s invoked without a per-request status resolver", ToolServerContext)
		}
		out := serverContextOut{
			Server:          serverInfoOut{Name: name, Version: version},
			ProtocolVersion: inv.ProtocolVersion,
			GrantedToolsets: make([]string, 0, len(inv.Granted)),
			Tools:           []toolStatusOut{},
		}
		// Only toolsets that export names are reported, in D5 ordinal order, so
		// the output is deterministic whatever order the credential lists them.
		for _, ts := range ToolsetOrdinals {
			for _, g := range inv.Granted {
				if g == ts {
					out.GrantedToolsets = append(out.GrantedToolsets, string(ts))
					break
				}
			}
		}
		for _, s := range inv.ToolStatuses(ctx) {
			out.Tools = append(out.Tools, toolStatusOut{string(s.ID), string(s.Toolset), s.Available})
		}
		return Result{Content: out}, nil
	}
}
