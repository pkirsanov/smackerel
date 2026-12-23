// Spec 109 SCOPE-01 — the smackerel_mcp_* metric family (spec 109 §11).
// The smackerel_* namespace is extended, not forked: these register on the
// same default registry as every other family.
//
// Cardinality is bounded by construction:
//   - toolset/tool/outcome/reason draw only from closed sets. The audit writer
//     buckets any tool name outside the D5 inventory as "unregistered" so a
//     client inventing names cannot mint unbounded series.
//   - client_id is a registered MCPClient id, bounded by the operator's
//     registry (spec 109 §11 names it as a label).
package metrics

import "github.com/prometheus/client_golang/prometheus"

// MCPToolInvocations — volume and outcome mix.
var MCPToolInvocations = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "smackerel_mcp_tool_invocations_total",
		Help: "MCP tool invocations by toolset, tool and closed-vocabulary outcome",
	},
	[]string{"toolset", "tool", "outcome"},
)

// MCPToolDenied — authorization pressure.
var MCPToolDenied = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "smackerel_mcp_tool_denied_total",
		Help: "MCP tool invocations denied by toolset, tool and closed-vocabulary reason",
	},
	[]string{"toolset", "tool", "reason"},
)

// MCPRemoteEgress — D1 accountability: one increment per remote-inference
// invocation, equal to the ledger's remote-inference row count.
var MCPRemoteEgress = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "smackerel_mcp_remote_egress_total",
		Help: "MCP invocations served at egress class remote-inference, by client and toolset",
	},
	[]string{"client_id", "toolset"},
)

// MCPExecutionErrorSurfaced — proves failures surfaced as failures.
var MCPExecutionErrorSurfaced = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "smackerel_mcp_execution_error_surfaced_total",
		Help: "MCP domain-call failures surfaced to the client as isError results, by agent outcome",
	},
	[]string{"outcome"},
)

// MCPProjectionRawContentBlocked — MUST ALWAYS BE 0. Non-zero is a P0: the
// marshal-time detector saw a content_raw key, which means the closed
// projection type was breached.
var MCPProjectionRawContentBlocked = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "smackerel_mcp_projection_raw_content_blocked_total",
		Help: "MCP responses in which the marshal-time detector found a content_raw key (MUST always be 0; non-zero is a P0)",
	},
)

func init() {
	prometheus.MustRegister(
		MCPToolInvocations,
		MCPToolDenied,
		MCPRemoteEgress,
		MCPExecutionErrorSurfaced,
		MCPProjectionRawContentBlocked,
	)
}
