package clientmsg

import (
	"time"

	"github.com/patrolon/patrolon-protocol/domain"
)

// IDRequest addresses one record (get, revoke, remove, delete, cancel, ack).
type IDRequest struct {
	ID string `json:"id"`
}

// PageRequest asks for one page. Cursor is opaque.
type PageRequest struct {
	Cursor string               `json:"cursor,omitempty"`
	Limit  int                  `json:"limit,omitempty"`
	State  domain.IncidentState `json:"state,omitempty"`
	HostID string               `json:"hostId,omitempty"`
}

// List is the reply of every list request.
type List[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// PairingCreateRequest asks for a single use code. Kind is "device" or "agent".
type PairingCreateRequest struct {
	Kind string `json:"kind"`
}

// PairingCreated is the new code. QR is the JSON of PairingQR, devices only.
type PairingCreated struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
	QR        string    `json:"qr,omitempty"`
}

// PairingQR is what the phone scans. PushKey is base64 AES-256.
type PairingQR struct {
	V         int      `json:"v"`
	Addresses []string `json:"addresses"`
	Code      string   `json:"code"`
	PushKey   string   `json:"pushKey"`
	// CorePublicKey is the base64 Ed25519 identity of Core, to be pinned.
	CorePublicKey string `json:"corePublicKey,omitempty"`
}

// Device is a paired phone.
type Device struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Platform  string     `json:"platform"`
	CreatedAt time.Time  `json:"createdAt"`
	LastSeen  *time.Time `json:"lastSeen,omitempty"`
	Online    bool       `json:"online"`
}

// Agent is an enrolled agent.
type Agent struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Version  string     `json:"version"`
	LastSeen *time.Time `json:"lastSeen,omitempty"`
	Online   bool       `json:"online"`
}

// Presence is one live connection. Kind is "device", "agent" or "admin".
type Presence struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Platform    string    `json:"platform,omitempty"`
	Version     string    `json:"version,omitempty"`
	IP          string    `json:"ip"`
	ConnectedAt time.Time `json:"connectedAt"`
	Online      bool      `json:"online"`
}

// Overview feeds the dashboard. Counts are keyed by status.
type Overview struct {
	Hosts         map[domain.Status]int `json:"hosts"`
	Resources     map[domain.Status]int `json:"resources"`
	OpenIncidents []domain.Incident     `json:"openIncidents"`
	RecentEvents  []domain.Event        `json:"recentEvents"`
}

// HostDetail is the reply of hosts.get.
type HostDetail struct {
	Host      domain.Host       `json:"host"`
	Resources []domain.Resource `json:"resources"`
}

// ResourceDetail is the reply of resources.get.
type ResourceDetail struct {
	Resource domain.Resource `json:"resource"`
	View     *domain.View    `json:"view,omitempty"`
}

// MetricsQueryRequest selects a time range of one entity.
type MetricsQueryRequest struct {
	EntityID string    `json:"entityId"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
}

// MetricPoint is one bucket.
type MetricPoint struct {
	At     time.Time          `json:"at"`
	Values map[string]float64 `json:"values"`
}

// MetricsQueryResponse holds at most 500 points.
type MetricsQueryResponse struct {
	Points []MetricPoint `json:"points"`
}

// Integration is an external system Core reads from. Type is "nut". Core only
// reads: it never sends commands or changes settings.
type Integration struct {
	ID   string `json:"id,omitempty"`
	Type string `json:"type"`
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
	// Status is "ok", "error" or "pending"; Error says why it failed.
	Status     string     `json:"status,omitempty"`
	Error      string     `json:"error,omitempty"`
	LastSyncAt *time.Time `json:"lastSyncAt,omitempty"`
	// Devices are the names of the UPS units found.
	Devices []string `json:"devices,omitempty"`
}

// Check is an HTTP or TCP probe run by Core.
type Check struct {
	ID              string `json:"id,omitempty"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Target          string `json:"target"`
	IntervalSeconds int    `json:"intervalSeconds"`
	TimeoutSeconds  int    `json:"timeoutSeconds"`
	ExpectedStatus  int    `json:"expectedStatus,omitempty"`
	Enabled         bool   `json:"enabled"`
}

// Preferences filter the notifications of one device. Empty HostIDs means all.
type Preferences struct {
	MinSeverity domain.Severity `json:"minSeverity"`
	HostIDs     []string        `json:"hostIds,omitempty"`
}

// PushStatusResponse says whether this Core can send native push. A device asks
// for the notification permission only when it can.
type PushStatusResponse struct {
	Available bool `json:"available"`
}

// PushRegisterRequest stores the native push token. Platform is "ios" or "android".
type PushRegisterRequest struct {
	Token    string `json:"token"`
	Platform string `json:"platform"`
}

// Channel is a server wide notification channel: ntfy, webhook, telegram, native.
// Secret settings are write only; Core returns them as "set".
// Setting keys: ntfy url, topic, token; webhook url, secret; telegram botToken, chatId; native relayUrl, invite.
type Channel struct {
	Type     string            `json:"type"`
	Enabled  bool              `json:"enabled"`
	Settings map[string]string `json:"settings"`
}

// ChannelTestRequest sends a test notification.
type ChannelTestRequest struct {
	Type string `json:"type"`
}

// APIKey authorizes a custom ingest source. Key is returned only on creation.
type APIKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Key        string     `json:"key,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// MetricsLatestRequest asks for the newest sample of up to 100 entities.
type MetricsLatestRequest struct {
	EntityIDs []string `json:"entityIds"`
}

// LatestMetric is the newest sample of one entity.
type LatestMetric struct {
	EntityID string             `json:"entityId"`
	At       time.Time          `json:"at"`
	Values   map[string]float64 `json:"values"`
}

// AvailabilityRequest asks for health history. Window is "24h" or "7d".
// An empty HostID covers every host.
type AvailabilityRequest struct {
	HostID string `json:"hostId,omitempty"`
	Window string `json:"window"`
}

// AvailabilityBucket is one slice of the window. Status unknown means no data
// was collected; it never counts as up.
type AvailabilityBucket struct {
	At     time.Time     `json:"at"`
	Status domain.Status `json:"status"`
}

// Availability is the reply. UptimePercent is the share of observed time
// without a critical incident; nil when nothing was observed.
type Availability struct {
	BucketSeconds int                  `json:"bucketSeconds"`
	Buckets       []AvailabilityBucket `json:"buckets"`
	UptimePercent *float64             `json:"uptimePercent,omitempty"`
}
