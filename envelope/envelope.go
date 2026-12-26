// Package envelope defines the WebSocket frame shared by agents and clients.
package envelope

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Version is the protocol version carried in every frame.
const Version = 1

// Envelope is one WebSocket message. Replies reuse the request ID.
type Envelope struct {
	V       int             `json:"v"`
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Seq     uint64          `json:"seq,omitempty"`
	SentAt  time.Time       `json:"sentAt"`
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is the machine readable failure of a request.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error codes.
const (
	CodeBadRequest   = "bad_request"
	CodeUnauthorized = "unauthorized"
	CodeForbidden    = "forbidden"
	CodeNotFound     = "not_found"
	CodeUnsupported  = "unsupported"
	CodeInternal     = "internal"
)

// ErrInvalid reports a frame that does not follow the envelope rules.
var ErrInvalid = errors.New("invalid envelope")

// New builds an envelope with the current version and time.
func New(msgType, id string, payload any) (Envelope, error) {
	e := Envelope{V: Version, Type: msgType, ID: id, SentAt: time.Now().UTC()}
	if payload == nil {
		return e, nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("marshal payload: %w", err)
	}
	e.Payload = raw
	return e, nil
}

// Validate checks the required fields.
func (e Envelope) Validate() error {
	if e.V != Version || e.Type == "" || e.ID == "" {
		return ErrInvalid
	}
	return nil
}
