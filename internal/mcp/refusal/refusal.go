// Package refusal is the closed seven-token disposition vocabulary (spec 109
// §9A.1) and the fixed four-field refusal envelope (§9A.2). A new disposition
// is added by amending the spec's table and this file, never by coining a
// synonym at a call site (R-109-UX1).
package refusal

import (
	"fmt"
	"regexp"
	"strings"
)

// Token is one of exactly seven dispositions. It is the closed value set for
// the audit ledger's outcome and denial_reason columns and for the outcome /
// reason metric label values.
type Token string

const (
	Authorized              Token = "authorized"
	UnauthorizedToolset     Token = "unauthorized-toolset"
	UnauthorizedEgressClass Token = "unauthorized-egress-class"
	CapabilityUnavailable   Token = "capability-unavailable"
	DegradedFallback        Token = "degraded-fallback"
	Refused                 Token = "refused"
	ExecutionFailed         Token = "execution-failed"
)

// Tokens is the closed set, in §9A.1 table order.
var Tokens = []Token{
	Authorized, UnauthorizedToolset, UnauthorizedEgressClass,
	CapabilityUnavailable, DegradedFallback, Refused, ExecutionFailed,
}

// IsToken reports whether s is exactly one of the seven tokens: no synonym,
// no case variant, no whitespace variant (R-109-UX1).
func IsToken(s string) bool {
	for _, t := range Tokens {
		if string(t) == s {
			return true
		}
	}
	return false
}

// Envelope is the fixed four-field refusal shape. Exactly these four, in
// exactly this order, one line each (R-109-UX2/UX3).
type Envelope struct {
	Observed    string
	Required    string
	Remediation string
	Reference   string
}

// AllowedReferenceTargets are the governance docs a reference line may point
// at (R-109-UX5). A specs/ path is never permitted.
var AllowedReferenceTargets = []string{
	"docs/Operations.md", "docs/API.md", "docs/Architecture.md", "docs/smackerel.md",
}

// Render emits the four lines, each keyed by its prefix, in the fixed order.
// It validates first: an envelope that would violate R-109-UX2..UX6 is not
// rendered, so a malformed refusal cannot reach a client.
func (e Envelope) Render() (string, error) {
	if err := e.Validate(); err != nil {
		return "", err
	}
	return "observed:    " + e.Observed + "\n" +
		"required:    " + e.Required + "\n" +
		"remediation: " + e.Remediation + "\n" +
		"reference:   " + e.Reference, nil
}

var (
	goPosition   = regexp.MustCompile(`\.go:\d+`)
	ansiEscape   = regexp.MustCompile("\x1b\\[")
	timestampish = regexp.MustCompile(`\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}|\b\d{2}:\d{2}:\d{2}\b`)
	markdownMark = regexp.MustCompile(`\*\*|__|` + "`")
	goIdent      = regexp.MustCompile(`\b[a-z][a-z0-9]*\.[A-Z][A-Za-z0-9]*\b|\bgoroutine\b|\bpanic:`)
)

// Validate enforces R-109-UX2..UX6 and the banned-vocabulary rule on the
// envelope's own text.
func (e Envelope) Validate() error {
	fields := []struct{ name, val string }{
		{"observed", e.Observed}, {"required", e.Required},
		{"remediation", e.Remediation}, {"reference", e.Reference},
	}
	for _, f := range fields {
		if strings.TrimSpace(f.val) == "" {
			return fmt.Errorf("refusal: envelope field %q is empty; all four fields are mandatory (R-109-UX2)", f.name)
		}
		if strings.ContainsAny(f.val, "\n\r") {
			return fmt.Errorf("refusal: envelope field %q spans more than one line (R-109-UX3)", f.name)
		}
		switch {
		case goPosition.MatchString(f.val):
			return fmt.Errorf("refusal: envelope field %q carries a file:line marker (R-109-UX6)", f.name)
		case ansiEscape.MatchString(f.val):
			return fmt.Errorf("refusal: envelope field %q carries ANSI color (R-109-UX6)", f.name)
		case timestampish.MatchString(f.val):
			return fmt.Errorf("refusal: envelope field %q carries a timestamp; the ledger owns ts (R-109-UX6)", f.name)
		case markdownMark.MatchString(f.val):
			return fmt.Errorf("refusal: envelope field %q carries markup (R-109-UX6)", f.name)
		case goIdent.MatchString(f.val):
			return fmt.Errorf("refusal: envelope field %q carries a Go identifier or panic text (R-109-UX6)", f.name)
		case hasEmoji(f.val):
			return fmt.Errorf("refusal: envelope field %q carries an emoji (R-109-UX6)", f.name)
		}
		if w := BannedWordIn(f.val); w != "" {
			return fmt.Errorf("refusal: envelope field %q contains banned status word %q (R-109-UX1)", f.name, w)
		}
		if ContainsCaptureAck(f.val) {
			return fmt.Errorf("refusal: envelope field %q contains the forbidden capture acknowledgement (R-109-UX21)", f.name)
		}
	}
	if strings.Contains(e.Reference, "specs/") {
		return fmt.Errorf("refusal: reference %q points at a specs/ path; governance docs only (R-109-UX5)", e.Reference)
	}
	ok := false
	for _, t := range AllowedReferenceTargets {
		if strings.HasPrefix(e.Reference, t) {
			ok = true
			break
		}
	}
	if !ok {
		return fmt.Errorf("refusal: reference %q is not one of %v (R-109-UX5)", e.Reference, AllowedReferenceTargets)
	}
	return nil
}

func hasEmoji(s string) bool {
	for _, r := range s {
		if r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) {
			return true
		}
	}
	return false
}

// BannedWords is the R-109-UX1 banned status vocabulary, verbatim.
var BannedWords = []string{
	"ok", "success", "succeeded", "passed", "done", "complete", "error", "failed",
	"failure", "denied", "forbidden", "rejected", "blocked", "warning", "warn",
	"partial", "soft-fail", "skipped", "retrying", "unknown",
}

// causeCarveOut matches the agent.Outcome identifiers (§9A.1 carve-out): they
// are the INPUT to the §12 mapping and are preserved in the message as the
// cause, so they are masked before the banned-word scan.
var causeCarveOut = regexp.MustCompile(
	`\b(?:unknown-intent|allowlist-violation|hallucinated-tool|tool-error|tool-return-invalid|schema-failure|loop-limit|timeout|provider-error|input-schema-violation)\b`)

var bannedRes = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(BannedWords))
	for i, w := range BannedWords {
		out[i] = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9-])` + regexp.QuoteMeta(w) + `(?:$|[^A-Za-z0-9-])`)
	}
	return out
}()

// BannedWordIn returns the first banned status word present in s (after
// masking the agent.Outcome cause carve-out), or "".
func BannedWordIn(s string) string {
	masked := causeCarveOut.ReplaceAllString(s, " ")
	for i, re := range bannedRes {
		if re.MatchString(masked) {
			return BannedWords[i]
		}
	}
	return ""
}

var captureAck = regexp.MustCompile(`(?i)saved\s+as\s+(?:an?\s+)?idea`)

// ContainsCaptureAck reports the forbidden R-109-UX21 class of phrasing.
func ContainsCaptureAck(s string) bool { return captureAck.MatchString(s) }
