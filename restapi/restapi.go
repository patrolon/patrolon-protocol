// Package restapi defines the few REST payloads under /api/v1.
package restapi

import "time"

// Info is the response of GET /api/v1/info.
type Info struct {
	Version                  string `json:"version"`
	APIVersion               int    `json:"apiVersion"`
	MinimumAgentVersion      string `json:"minimumAgentVersion"`
	MinimumMobileVersion     string `json:"minimumMobileVersion"`
	RecommendedAgentVersion  string `json:"recommendedAgentVersion"`
	RecommendedMobileVersion string `json:"recommendedMobileVersion"`
}

// PairingRequest is the body of POST /api/v1/pairing.
type PairingRequest struct {
	Code      string `json:"code"`
	PublicKey string `json:"publicKey"`
	Name      string `json:"name"`
	Platform  string `json:"platform"`
	// NeedPushKey is set when the code was typed instead of scanned.
	NeedPushKey bool `json:"needPushKey,omitempty"`
}

// PairingResponse identifies the new device or agent. Platform "agent" pairs an agent.
type PairingResponse struct {
	ID      string `json:"id"`
	PushKey string `json:"pushKey,omitempty"`
	// CorePublicKey is the base64 Ed25519 identity of Core. Clients pin it.
	CorePublicKey string `json:"corePublicKey,omitempty"`
}

// ChallengeRequest is the body of POST /api/v1/auth/challenge.
type ChallengeRequest struct {
	ID string `json:"id"`
	// ClientNonce, at most 128 characters, asks Core to prove its identity.
	ClientNonce string `json:"clientNonce,omitempty"`
}

// ChallengeResponse carries the nonce to sign.
type ChallengeResponse struct {
	Challenge string `json:"challenge"`
	// CoreSignature is the base64 signature over CorePrefix + ClientNonce. It
	// detects an impostor at a known address, not a relay to the real Core.
	CoreSignature string `json:"coreSignature,omitempty"`
}

// TokenRequest is the body of POST /api/v1/auth/token.
type TokenRequest struct {
	ID        string `json:"id"`
	Challenge string `json:"challenge"`
	Signature string `json:"signature"`
}

// POST /api/v1/auth/logout has no body: "Authorization: Bearer <accessToken>"
// ends that token and answers 204.

// AdminTokenRequest is the body of POST /api/v1/auth/admin. It carries the
// password, or the admin token while no password is set or recovery is on.
type AdminTokenRequest struct {
	AdminToken string `json:"adminToken,omitempty"`
	Password   string `json:"password,omitempty"`
}

// AdminStatus answers GET /api/v1/auth/admin/status, which needs no sign in.
type AdminStatus struct {
	PasswordSet bool `json:"passwordSet"`
	Recovery    bool `json:"recovery"`
}

// AdminPasswordRequest is the body of PUT /api/v1/auth/admin/password, sent
// with "Authorization: Bearer <accessToken>" of the administrator.
type AdminPasswordRequest struct {
	Password        string `json:"password"`
	CurrentPassword string `json:"currentPassword,omitempty"`
}

// TokenResponse carries a short lived access token.
type TokenResponse struct {
	AccessToken string    `json:"accessToken"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// Authentication rules.
//
// Devices and agents own an Ed25519 key; PublicKey and Signature are standard
// base64. The signature covers ChallengePrefix + Challenge. Pairing codes are 8
// characters from CodeAlphabet, single use, valid 5 minutes. A client address may
// fail 5 times in 5 minutes, then POST /pairing answers 429.
//
// WebSockets (/api/v1/stream for devices and admin, /api/v1/agent/connect for
// agents) offer the subprotocols Subprotocol and BearerPrefix + accessToken.
// The server selects Subprotocol.
const (
	ChallengePrefix = "patrolon-auth-v1:"
	CorePrefix      = "patrolon-core-v1:"
	CodeAlphabet    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	Subprotocol     = "patrolon.v1"
	BearerPrefix    = "bearer."
)
