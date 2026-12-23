package refusal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/agent"
)

// allAgentOutcomes is every agent.Outcome value declared in
// internal/agent/executor.go. The test below also asserts the mapping is TOTAL
// over values this list does not know.
var allAgentOutcomes = []agent.Outcome{
	agent.OutcomeOK, agent.OutcomeUnknownIntent, agent.OutcomeAllowlistViolation,
	agent.OutcomeHallucinatedTool, agent.OutcomeToolError, agent.OutcomeToolReturnInvalid,
	agent.OutcomeSchemaFailure, agent.OutcomeLoopLimit, agent.OutcomeTimeout,
	agent.OutcomeProviderError, agent.OutcomeInputSchemaViolation,
}

// TP-01-05 (T10) — the full agent.Outcome map, including the
// OutcomeInputSchemaViolation -> JSON-RPC-error carve-out (SCN-109-008/009).
func TestMapOutcome_FullTable_TP_01_05(t *testing.T) {
	for _, o := range allAgentOutcomes {
		r := MapOutcome(o)
		switch o {
		case agent.OutcomeOK:
			if r.Kind != ToolResult || r.IsError || r.Token != Authorized {
				t.Errorf("%s: %+v", o, r)
			}
		case agent.OutcomeInputSchemaViolation:
			if r.Kind != ProtocolError {
				t.Errorf("%s must be a JSON-RPC error (protocol-level), got %+v", o, r)
			}
		default:
			// Every other non-OK outcome is a tool RESULT with isError true:
			// never a success-shaped body, never a protocol error.
			if r.Kind != ToolResult || !r.IsError || r.Token != ExecutionFailed {
				t.Errorf("%s: %+v, want ToolResult isError=true execution-failed", o, r)
			}
		}
		if r.Cause != string(o) {
			t.Errorf("%s: cause %q not preserved", o, r.Cause)
		}
		if !IsToken(string(r.Token)) {
			t.Errorf("%s maps to %q, outside the closed seven", o, r.Token)
		}
	}
	// Total: an outcome this package has never heard of is a failure, never OK.
	r := MapOutcome(agent.Outcome("some-future-outcome"))
	if !r.IsError || r.Token != ExecutionFailed || r.Kind != ToolResult {
		t.Fatalf("unknown outcome must fail closed: %+v", r)
	}
	// The table must cover the whole enum: 11 declared values.
	if len(allAgentOutcomes) != 11 {
		t.Fatalf("outcome table has %d rows, agent declares 11", len(allAgentOutcomes))
	}
}

func TestClosedVocabulary_ExactlySeven_NoVariants(t *testing.T) {
	if len(Tokens) != 7 {
		t.Fatalf("%d tokens", len(Tokens))
	}
	for _, tk := range Tokens {
		if !IsToken(string(tk)) {
			t.Errorf("%q not recognised", tk)
		}
		if strings.ToUpper(string(tk)) == string(tk) {
			t.Errorf("%q is not lowercase", tk)
		}
	}
	for _, bad := range []string{"Authorized", "AUTHORIZED", "unauthorized_toolset", "unauthorized toolset",
		"unauthorizedToolset", "ok", "success", "denied", "failed", "error", "", "authorized ", "refused-by-policy"} {
		if IsToken(bad) {
			t.Errorf("%q accepted as a token", bad)
		}
	}
}

func TestEnvelope_FixedFourFieldsFixedOrder(t *testing.T) {
	e := Envelope{
		Observed:    "client cli-7 invoked smackerel_recall at egress class remote-inference",
		Required:    "an operator grant of remote-inference for client cli-7",
		Remediation: "grant remote-inference to cli-7, or point the client at a local model",
		Reference:   `docs/Operations.md — "Grant or revoke remote-inference"`,
	}
	out, err := e.Render()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 4 {
		t.Fatalf("%d lines", len(lines))
	}
	for i, p := range []string{"observed:", "required:", "remediation:", "reference:"} {
		if !strings.HasPrefix(lines[i], p) {
			t.Errorf("line %d = %q, want prefix %q", i, lines[i], p)
		}
	}
}

func TestEnvelope_Violations(t *testing.T) {
	ok := Envelope{Observed: "o", Required: "r", Remediation: "m", Reference: "docs/API.md"}
	if _, err := ok.Render(); err != nil {
		t.Fatalf("baseline envelope: %v", err)
	}
	cases := map[string]func(Envelope) Envelope{
		"empty field":       func(e Envelope) Envelope { e.Required = " "; return e },
		"multi-line":        func(e Envelope) Envelope { e.Observed = "a\nb"; return e },
		"specs reference":   func(e Envelope) Envelope { e.Reference = "specs/109-mcp-knowledge-server/spec.md"; return e },
		"unlisted doc":      func(e Envelope) Envelope { e.Reference = "docs/Other.md"; return e },
		"file:line":         func(e Envelope) Envelope { e.Observed = "at handler.go:42"; return e },
		"ansi":              func(e Envelope) Envelope { e.Observed = "\x1b[31mred"; return e },
		"timestamp":         func(e Envelope) Envelope { e.Observed = "at 2026-12-16T10:00 it ran"; return e },
		"markup":            func(e Envelope) Envelope { e.Remediation = "run **this**"; return e },
		"go identifier":     func(e Envelope) Envelope { e.Observed = "routing.Executor returned"; return e },
		"banned word":       func(e Envelope) Envelope { e.Observed = "the call failed"; return e },
		"banned word ok":    func(e Envelope) Envelope { e.Required = "an ok result"; return e },
		"capture ack":       func(e Envelope) Envelope { e.Observed = "Saved as an idea"; return e },
		"capture ack split": func(e Envelope) Envelope { e.Observed = "saved   as idea"; return e },
		"emoji":             func(e Envelope) Envelope { e.Observed = "done \U0001F600"; return e },
	}
	for name, mut := range cases {
		if _, err := mut(ok).Render(); err == nil {
			t.Errorf("%s: envelope rendered, want refusal", name)
		}
	}
}

// The agent.Outcome identifiers are the carve-out (§9A.1): they may appear as
// the preserved cause even though several contain a banned word.
func TestBannedScan_CauseCarveOut(t *testing.T) {
	for _, o := range allAgentOutcomes {
		if o == agent.OutcomeOK {
			continue // the success outcome never appears in a failure message
		}
		if w := BannedWordIn("tool x ended with cause " + string(o)); w != "" {
			t.Errorf("cause %q wrongly flagged as banned word %q", o, w)
		}
	}
	if BannedWordIn("the call failed") != "failed" {
		t.Error("plain prose banned word not detected")
	}
}

// TP-01-05 mechanical scan — "saved as an idea" appears on NO MCP surface. The
// MCP surface is every non-test source file under internal/mcp plus every
// envelope this package can render.
func TestNoCaptureAckOnAnyMCPSurface_TP_01_05(t *testing.T) {
	root := filepath.Join("..")
	var scanned int
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		scanned++
		if ContainsCaptureAck(string(b)) {
			t.Errorf("%s contains the forbidden capture acknowledgement", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned < 6 {
		t.Fatalf("scanned only %d files; the walk is not covering internal/mcp", scanned)
	}
	for _, o := range allAgentOutcomes {
		if o == agent.OutcomeOK {
			continue
		}
		env, err := Envelope{
			Observed: "tool smackerel_recall ended with cause " + string(o), Required: "a domain call that returns a normal result",
			Remediation: "retry the call, then read the MCP audit ledger for this client", Reference: `docs/Operations.md — "Read the MCP audit ledger"`,
		}.Render()
		if err != nil {
			t.Errorf("failure envelope for %s does not render: %v", o, err)
		}
		if ContainsCaptureAck(env) {
			t.Errorf("envelope for %s carries a capture ack", o)
		}
	}
}
