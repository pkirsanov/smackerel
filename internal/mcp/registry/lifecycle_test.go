package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/smackerel/smackerel/internal/mcp/authz"
	"github.com/smackerel/smackerel/internal/mcp/capability"
)

// TP-08-01: the stored state machine admits only registered -> credentialed ->
// revoked and registered -> revoked. Every other pair, including every way out
// of revoked, is refused, so a revoked id can never be credentialed again.
func TestLifecycle_OnlyForwardTransitionsAreAdmitted_TP_08_01(t *testing.T) {
	all := []State{StateRegistered, StateCredentialed, StateRevoked}
	admitted := map[[2]State]bool{
		{StateRegistered, StateCredentialed}: true,
		{StateCredentialed, StateRevoked}:    true,
		{StateRegistered, StateRevoked}:      true,
	}
	for _, from := range all {
		for _, to := range all {
			err := CanTransition(from, to)
			switch {
			case admitted[[2]State{from, to}] && err != nil:
				t.Errorf("%s -> %s refused: %v", from, to, err)
			case !admitted[[2]State{from, to}] && !errors.Is(err, ErrInvalidTransition):
				t.Errorf("%s -> %s admitted (err=%v); it must be refused", from, to, err)
			}
		}
	}
	for _, to := range all {
		if CanTransition(StateRevoked, to) == nil {
			t.Errorf("revoked -> %s admitted: a revoked identity must never come back", to)
		}
	}
	if CanTransition("granted", StateRevoked) == nil || CanTransition(StateRegistered, "active") == nil {
		t.Error("derived display states must not be valid stored states")
	}
}

// The display states granted and active are derived, never stored, and never
// reachable for a client that is not credentialed.
func TestDerive_DisplayStatesFromStoredStateAndRows_TP_08_01(t *testing.T) {
	cases := []struct {
		stored        State
		grant, active bool
		want          Display
	}{
		{StateRegistered, false, false, DisplayRegistered},
		{StateRegistered, true, true, DisplayRegistered},
		{StateCredentialed, false, false, DisplayCredentialed},
		{StateCredentialed, true, false, DisplayGranted},
		{StateCredentialed, false, true, DisplayActive},
		{StateCredentialed, true, true, DisplayActive},
		{StateRevoked, true, true, DisplayRevoked},
	}
	for _, c := range cases {
		if got := Derive(c.stored, c.grant, c.active); got != c.want {
			t.Errorf("Derive(%s, grant=%v, active=%v) = %s, want %s", c.stored, c.grant, c.active, got, c.want)
		}
	}
}

func TestValidateGrant_ClosedVocabulary_TP_08_01(t *testing.T) {
	good := []struct {
		k authz.GrantKind
		v string
	}{
		{authz.GrantToolset, "context"}, {authz.GrantToolset, "memory-read"}, {authz.GrantToolset, "hospitality-read"},
		{authz.GrantDataScope, "corpus"}, {authz.GrantEgressClass, "remote-inference"},
	}
	for _, g := range good {
		if err := ValidateGrant(g.k, g.v); err != nil {
			t.Errorf("%s %s refused: %v", g.k, g.v, err)
		}
	}
	bad := []struct {
		k    authz.GrantKind
		v    string
		want error
	}{
		{authz.GrantToolset, "memory-write", ErrUnknownToolset},
		{authz.GrantToolset, "Context", ErrUnknownToolset},
		{authz.GrantToolset, "", ErrUnknownToolset},
		{authz.GrantDataScope, "everything", ErrInvalidGrant},
		{authz.GrantEgressClass, "local-inference", ErrInvalidGrant},
		{authz.GrantEgressClass, "*", ErrInvalidGrant},
		{"source", "gmail", ErrInvalidGrant},
	}
	for _, g := range bad {
		if err := ValidateGrant(g.k, g.v); !errors.Is(err, g.want) {
			t.Errorf("%s %q: err=%v, want %v", g.k, g.v, err, g.want)
		}
	}
	// Every toolset the manifest exports is grantable, so the operator surface
	// can never be narrower than the catalog.
	for _, ts := range capability.ToolsetOrdinals {
		if err := ValidateGrant(authz.GrantToolset, string(ts)); err != nil {
			t.Errorf("exported toolset %s is not grantable: %v", ts, err)
		}
	}
}

// Register validates before it touches the database, so a bad request writes
// nothing (the store is constructed with a nil-tolerant guard only for inputs
// the validators reject first).
func TestRegister_RejectsBadInputBeforeAnyWrite_TP_08_01(t *testing.T) {
	s := &Store{db: nil}
	for name, in := range map[string]RegisterInput{
		"empty name":         {DisplayName: "  ", Locality: capability.EgressLocal, By: "op"},
		"bad locality":       {DisplayName: "n", Locality: "remote", By: "op"},
		"no operator":        {DisplayName: "n", Locality: capability.EgressLocal},
		"unknown toolset":    {DisplayName: "n", Locality: capability.EgressLocal, By: "op", RequestedToolsets: []string{"memory-write"}},
		"misspelled toolset": {DisplayName: "n", Locality: capability.EgressLocal, By: "op", RequestedToolsets: []string{"contxt"}},
	} {
		if _, err := s.Register(t.Context(), in); err == nil {
			t.Errorf("%s accepted", name)
		} else if strings.Contains(err.Error(), "nil pointer") {
			t.Errorf("%s reached the database: %v", name, err)
		}
	}
}

func TestNewStore_RequiresEveryCollaborator(t *testing.T) {
	if _, err := NewStore(nil, nil, nil); err == nil {
		t.Fatal("NewStore accepted nothing")
	}
}
