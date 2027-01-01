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
	// OS is that of the agent's host, which tells what kind of agent it is,
	// such as "traefik" or "speedtest". Empty before the agent reported.
	OS string `json:"os,omitempty"`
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

// MaxAppIconBytes limits App.Icon, and MaxApps the catalog.
const (
	MaxAppIconBytes = 64 * 1024
	MaxApps         = 200
)

// App is one entry of the catalog. Core never requests URL: status comes only
// from the linked resource (a Traefik route, a check or a container).
type App struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// URL is http or https and holds no user info.
	URL string `json:"url"`
	// Icon is a data URI of a PNG, JPEG or WebP image; empty shows initials.
	Icon       string `json:"icon,omitempty"`
	ResourceID string `json:"resourceId,omitempty"`
	Version    string `json:"version,omitempty"`
	Position   int    `json:"position"`
	// HealthURL, when set, is requested by Core and decides Status instead of
	// the linked resource. http or https without user info.
	HealthURL string `json:"healthUrl,omitempty"`

	// The rest is set by Core and ignored on save.
	Status domain.Status `json:"status,omitempty"`
	// StatusSince is when the linked resource got its status.
	StatusSince *time.Time `json:"statusSince,omitempty"`
	// UptimePercent covers the observed part of the last 7 days.
	UptimePercent *float64 `json:"uptimePercent,omitempty"`
}

// AppsResponse is the catalog. TraefikConnected says a Traefik agent is enrolled.
type AppsResponse struct {
	Items            []App `json:"items"`
	TraefikConnected bool  `json:"traefikConnected"`
}

// AppSuggestion is a Traefik route with a URL that is not in the catalog.
type AppSuggestion struct {
	ResourceID string        `json:"resourceId"`
	Name       string        `json:"name"`
	URL        string        `json:"url"`
	Status     domain.Status `json:"status"`
}

// DomainExpirySource says where Domain.ExpiresAt comes from.
type DomainExpirySource string

// Expiry sources.
const (
	DomainExpiryRDAP   DomainExpirySource = "rdap"
	DomainExpiryWHOIS  DomainExpirySource = "whois"
	DomainExpiryManual DomainExpirySource = "manual"
)

// Domain is a watched domain name and what the last check found. Its status is
// "down" when the registration or the certificate has expired, "degraded" when
// one of them expires soon or the name does not resolve, and "unknown" before
// the first check.
type Domain struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Status    domain.Status      `json:"status"`
	Registrar string             `json:"registrar,omitempty"`
	ExpiresAt *time.Time         `json:"expiresAt,omitempty"`
	Source    DomainExpirySource `json:"expirySource,omitempty"`
	// The certificate served on port 443 of the name.
	CertExpiresAt *time.Time `json:"certExpiresAt,omitempty"`
	CertIssuer    string     `json:"certIssuer,omitempty"`
	// DNS records of the name; A and AAAA are its addresses.
	A         []string   `json:"a,omitempty"`
	AAAA      []string   `json:"aaaa,omitempty"`
	MX        []string   `json:"mx,omitempty"`
	NS        []string   `json:"ns,omitempty"`
	CheckedAt *time.Time `json:"checkedAt,omitempty"`
	// Problem says what the last check could not read.
	Problem string `json:"problem,omitempty"`
	// Icon is the site's favicon as a data URI of a PNG, JPEG, WebP, GIF or ICO
	// image, fetched by Core; empty when the site has none.
	Icon string `json:"icon,omitempty"`
}

// DomainRequest adds a domain, or changes the one with ID. The name of an
// existing domain cannot change. ExpiresOn, as YYYY-MM-DD, is for registries
// that publish no expiry date; a published date replaces it.
type DomainRequest struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	ExpiresOn string `json:"expiresOn,omitempty"`
}

// DomainChange is one change Core saw between two checks. Field is
// "registrar", "expiresAt", "certIssuer", "a", "aaaa", "mx" or "ns".
type DomainChange struct {
	At     time.Time `json:"at"`
	Field  string    `json:"field"`
	Before []string  `json:"before,omitempty"`
	After  []string  `json:"after,omitempty"`
}

// DomainSuggestion is a registrable domain Core knows about but does not watch.
type DomainSuggestion struct {
	Name string `json:"name"`
}
