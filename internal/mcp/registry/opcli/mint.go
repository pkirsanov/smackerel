package opcli

import (
	"errors"
	"fmt"
	"time"

	"github.com/smackerel/smackerel/internal/auth"
)

// MintInput is everything a credential needs. Every field is required: there is
// no default audience, no default lifetime and no default clock.
type MintInput struct {
	ClientID   string
	Audience   auth.Audience
	TTL        time.Duration
	SigningKey string
	KeyID      string
	Issuer     string
	HashKey    string
	Now        func() time.Time
}

// Minted is a freshly minted credential. WireToken is the only place the secret
// exists; the registry keeps TokenID and Hash.
type Minted struct {
	WireToken string
	TokenID   string
	Hash      string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// Mint issues an MCP-audience credential (design section 10.3, D-08-3). It uses
// auth.IssueToken with Audience set, sub = the client id, jti = a fresh token
// id and NO scope claim: a scope claim is never a grant. It deliberately does
// not use auth.IssueAndPersistToken, which has no Audience field and would
// enrol the MCP client as a first-party principal in auth_users / auth_tokens.
func Mint(in MintInput) (Minted, error) {
	switch {
	case in.ClientID == "":
		return Minted{}, errors.New("mcp issue: a client id is required")
	case in.Audience == "":
		return Minted{}, errors.New("mcp issue: the MCP audience is required (mcp.audience); an empty audience would mint a first-party-shaped token")
	case in.TTL <= 0:
		return Minted{}, errors.New("mcp issue: a positive credential lifetime is required (mcp.credential_ttl_hours)")
	case in.SigningKey == "" || in.KeyID == "" || in.Issuer == "":
		return Minted{}, errors.New("mcp issue: signing key, key id and issuer are required (auth.signing.*)")
	case in.HashKey == "":
		return Minted{}, errors.New("mcp issue: the at-rest hashing key is required (auth.at_rest_hashing_key)")
	case in.Now == nil:
		return Minted{}, errors.New("mcp issue: a clock is required")
	}
	tokenID, err := auth.GenerateTokenID()
	if err != nil {
		return Minted{}, err
	}
	res, err := auth.IssueToken(auth.IssueOptions{
		UserID: in.ClientID, TokenID: tokenID, SigningKey: in.SigningKey, KeyID: in.KeyID,
		TTL: in.TTL, Issuer: in.Issuer, Now: in.Now, Audience: in.Audience,
	})
	if err != nil {
		return Minted{}, fmt.Errorf("mcp issue: mint: %w", err)
	}
	hash, err := auth.HashToken(res.WireToken, in.HashKey)
	if err != nil {
		return Minted{}, fmt.Errorf("mcp issue: hash: %w", err)
	}
	return Minted{WireToken: res.WireToken, TokenID: tokenID, Hash: hash, IssuedAt: res.IssuedAt, ExpiresAt: res.ExpiresAt}, nil
}
