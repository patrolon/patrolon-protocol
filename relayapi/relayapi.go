// Package relayapi defines the Core to relay contract and the push encryption.
//
// Signature: base64 Ed25519 over SigningString(timestamp, nonce, body).
// Ciphertext: base64(12 byte nonce || AES-256-GCM sealed Notification), with
// AAD as additional data.
package relayapi

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Request headers of signed calls. Timestamp is Unix seconds.
const (
	HeaderInstance  = "X-Patrolon-Instance"
	HeaderTimestamp = "X-Patrolon-Timestamp"
	HeaderNonce     = "X-Patrolon-Nonce"
	HeaderSignature = "X-Patrolon-Signature"
)

// AAD binds ciphertexts to this format.
const AAD = "patrolon-push-v1"

// MaxClockSkew bounds the accepted age of a signed request.
const MaxClockSkew = 2 * time.Minute

// Results of a send.
const (
	ResultSent         = "sent"
	ResultInvalidToken = "invalid_token"
	ResultError        = "error"
)

// SigningString is the message that gets signed.
func SigningString(timestamp, nonce string, body []byte) string {
	sum := sha256.Sum256(body)
	return timestamp + "\n" + nonce + "\n" + hex.EncodeToString(sum[:])
}

// RegisterRequest is the body of POST /v1/instances. PublicKey is base64.
type RegisterRequest struct {
	Invite    string `json:"invite,omitempty"`
	PublicKey string `json:"publicKey"`
}

// RegisterResponse identifies the installation.
type RegisterResponse struct {
	InstanceID string `json:"instanceId"`
}

// SendRequest is the body of POST /v1/notifications.
type SendRequest struct {
	Platform   string `json:"platform"`
	Token      string `json:"token"`
	CollapseID string `json:"collapseId"`
	Ciphertext string `json:"ciphertext"`
}

// SendResponse reports the outcome.
type SendResponse struct {
	Result string `json:"result"`
}

// Notification is the plaintext only Core and the phone can read.
type Notification struct {
	NotificationID string    `json:"notificationId"`
	SentAt         time.Time `json:"sentAt"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Severity       string    `json:"severity"`
	IncidentID     string    `json:"incidentId,omitempty"`
}

// Errors are returned as {"error": code} with status 401, 403, 409 or 429.
// A 429 carries Retry-After. Failed sends with ResultError may be retried,
// with a new nonce. Ciphertext is at most MaxCiphertext characters.
const MaxCiphertext = 3500
