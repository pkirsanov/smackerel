package authz

import (
	"context"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/capability"
)

// TP-02-08 (operator-diagnostic half, bubbles.test post-audit pass). The client
// sees the same Case A refusal whether a toolset is ungranted or a derived tool
// is withheld from a source-restricted credential, but the OPERATOR's log line
// must name the axis that actually denied. Dropping the DerivedAcrossSources
// arm of operatorReason survived the audit-round mutation set because no test
// read Decision.Operator for this case.
func TestTP_02_08_OperatorReasonNamesTheSourceRestrictionAxis(t *testing.T) {
	m := derivedManifest()
	ctx := context.Background()
	grant := []capability.ToolsetID{capability.ToolsetContext}
	onlyS := Credential{ClientID: "s", Toolsets: grant, Locality: capability.EgressLocal, AllowedSources: []string{"src-s"}}
	ungranted := Credential{ClientID: "u", Locality: capability.EgressLocal}

	d := Authorize(ctx, m, onlyS, "smackerel_daily_brief")
	if d.Disposition != MethodNotFound {
		t.Fatalf("restricted call to a derived tool: %+v, want MethodNotFound", d)
	}
	if !strings.Contains(d.Operator, "source-restricted") || strings.Contains(d.Operator, "not granted") {
		t.Fatalf("operator reason = %q, want it to name the source restriction, not a missing grant", d.Operator)
	}
	u := Authorize(ctx, m, ungranted, "smackerel_daily_brief")
	if !strings.Contains(u.Operator, "not granted") || strings.Contains(u.Operator, "source-restricted") {
		t.Fatalf("operator reason for an ungranted toolset = %q, want a missing-grant reason", u.Operator)
	}
}
