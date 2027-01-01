// Mirrors the Go types. Copy to src/types/protocol.d.ts in TypeScript clients.
export type Status = "healthy" | "degraded" | "down" | "unknown";
export type ResourceKind = "container" | "disk" | "interface" | "check" | "custom" | "ups"
	| "pool" | "drive" | "alert" | "system"
	| "route" | "service" | "certificate" | "speedtest";
export type Severity = "info" | "warning" | "critical";
export type IncidentState = "open" | "acknowledged" | "resolved";

export interface Envelope<T = unknown> {
	v: 1;
	type: string;
	id: string;
	seq?: number;
	sentAt: string;
	payload?: T;
	error?: { code: string; message: string };
}

export interface Host {
	id: string;
	name: string;
	os: string;
	arch: string;
	status: Status;
	lastSeen: string;
	labels?: Record<string, string>;
}

export interface Resource {
	id: string;
	hostId: string;
	kind: ResourceKind;
	externalId: string;
	name: string;
	status: Status;
	attributes?: Record<string, string>;
}

export interface MonitorEvent {
	id: string;
	hostId?: string;
	resourceId?: string;
	type: string;
	severity: Severity;
	occurredAt: string;
	data?: Record<string, string>;
}

export interface Incident {
	id: string;
	fingerprint: string;
	hostId?: string;
	resourceId?: string;
	title: string;
	severity: Severity;
	state: IncidentState;
	openedAt: string;
	acknowledgedAt?: string;
	resolvedAt?: string;
}

export interface Info {
	version: string;
	apiVersion: number;
	minimumAgentVersion: string;
	minimumMobileVersion: string;
	recommendedAgentVersion: string;
	recommendedMobileVersion: string;
}

export interface PairingRequest {
	code: string;
	publicKey: string;
	name: string;
	platform: string;
}

// POST /api/v1/auth/admin: the password, or the admin token while no password is
// set or recovery is on.
export type AdminLoginRequest = { password: string } | { adminToken: string };

// GET /api/v1/auth/admin/status
export interface AdminStatus {
  passwordSet: boolean;
  recovery: boolean;
}

// PUT /api/v1/auth/admin/password (Bearer admin access token), answers 204.
export interface AdminPasswordRequest {
  password: string; // 12 to 128 characters
  currentPassword?: string;
}

export interface TokenResponse {
	accessToken: string;
	expiresAt: string;
}

export interface List<T> {
	items: T[];
	nextCursor?: string;
}

export interface PageRequest {
	cursor?: string;
	limit?: number;
	state?: IncidentState;
	hostId?: string;
}

export interface PairingCreated {
	id: string;
	code: string;
	expiresAt: string;
	qr?: string;
}

export interface PairingQR {
	v: 1;
	addresses: string[];
	code: string;
	pushKey: string;
	corePublicKey?: string;
}

export interface PairingResponse {
	id: string;
	pushKey?: string;
	corePublicKey?: string;
}

export interface Device {
	id: string;
	name: string;
	platform: string;
	createdAt: string;
	lastSeen?: string;
	online: boolean;
}

export interface Agent {
	id: string;
	name: string;
	version: string;
	lastSeen?: string;
	online: boolean;
	os?: string; // of the agent's host, such as "traefik" or "speedtest"
}

export interface Presence {
	id: string;
	kind: "device" | "agent" | "admin";
	name: string;
	platform?: string;
	version?: string;
	ip: string;
	connectedAt: string;
	online: boolean;
}

export interface Overview {
	hosts: Partial<Record<Status, number>>;
	resources: Partial<Record<Status, number>>;
	openIncidents: Incident[];
	recentEvents: MonitorEvent[];
}

export interface HostDetail {
	host: Host;
	resources: Resource[];
}

export interface ViewBlock {
	type: "stat" | "gauge" | "chart" | "list" | "status";
	title: string;
	key: string;
	unit?: string;
}

export interface ResourceDetail {
	resource: Resource;
	view?: { blocks: ViewBlock[] };
}

export interface MetricPoint {
	at: string;
	values: Record<string, number>;
}

export interface Check {
	id?: string;
	name: string;
	type: "http" | "tcp";
	target: string;
	intervalSeconds: number;
	timeoutSeconds: number;
	expectedStatus?: number;
	enabled: boolean;
}

export interface Preferences {
	minSeverity: Severity;
	hostIds?: string[];
}

export interface Channel {
	type: "ntfy" | "webhook" | "telegram" | "native";
	enabled: boolean;
	settings: Record<string, string>;
}

export interface APIKey {
	id: string;
	name: string;
	key?: string;
	createdAt: string;
	lastUsedAt?: string;
}

export interface PushNotificationPayload {
	notificationId: string;
	sentAt: string;
	title: string;
	body: string;
	severity: Severity;
	incidentId?: string;
}

export interface PushStatusResponse {
	available: boolean;
}

// Request types: overview.get hosts.list hosts.get resources.list resources.get
// metrics.query{entityId,from,to} events.list incidents.list incidents.ack{id}
// devices.list devices.revoke{id} agents.list agents.remove{id}
// push.status push.register{token,platform} push.unregister preferences.get preferences.set
// checks.list checks.create checks.update checks.delete{id}
// Admin only: pairing.create{kind:"device"|"agent"} pairing.cancel{id}
// channels.list channels.set channels.test{type} apikeys.create{name}
// apikeys.list apikeys.revoke{id} presence.list
// Broadcasts: incident.opened|updated|resolved(Incident) host.status(Host)
// resource.upserted(Resource) resource.removed{id} event.created(MonitorEvent)
// metrics.sample({entityId,at,values}) resync.required presence.changed(Presence)
// POST /auth/logout with "Authorization: Bearer <accessToken>" answers 204 and
// ends that token.
// Challenge signature covers "patrolon-auth-v1:" + challenge.
// POST /auth/challenge accepts clientNonce (max 128) and then returns
// coreSignature over "patrolon-core-v1:" + clientNonce, verifiable with the
// pinned corePublicKey. WebSocket
// subprotocols: "patrolon.v1", "bearer.<accessToken>".

export interface ChallengeRequest {
	id: string;
	clientNonce?: string;
}

export interface ChallengeResponse {
	challenge: string;
	coreSignature?: string;
}

// Request "metrics.latest" {entityIds} (at most 100) returns List<LatestMetric>.
// devices.* and agents.* are administrator only, except a device may revoke itself.
export interface LatestMetric {
	entityId: string;
	at: string;
	values: Record<string, number>;
}

// Request "availability.get" {window: "24h" | "7d", hostId?} returns Availability.
// Status unknown means no data and never counts as up.
export interface Availability {
	bucketSeconds: number;
	buckets: { at: string; status: Status }[];
	uptimePercent?: number;
}

// Request "integrations.list" returns List<Integration> (devices and admin).
// Administrator only: "integrations.create" {type, name, host, port} returns the
// Integration after a first poll; "integrations.remove" {id}.
export interface Integration {
	id?: string;
	type: "nut";
	name: string;
	host: string;
	port: number;
	status?: "ok" | "error" | "pending";
	error?: string;
	lastSyncAt?: string;
	devices?: string[];
}

// A "ups" resource has hostId "", kind "ups" and the attributes below. Its status
// is healthy (online), degraded (on battery), down (low battery) or unknown.
// Read it with "resources.get" {id}, "resources.list" or the "resource.upserted"
// broadcast. Events: ups.online, ups.on_battery, ups.low_battery,
// integration.unreachable, integration.recovered (data.name).
export type UPSAttributes = {
	integrationId: string;
	upsStatus: "online" | "onBattery" | "lowBattery" | "unknown";
} & Partial<
	Record<
		| "statusFlags" // NUT ups.status, such as "OL CHRG"
		| "model"
		| "manufacturer"
		| "firmware"
		| "batteryType"
		| "beeperStatus" // such as "enabled"
		// Decimal numbers as strings.
		| "batteryLowPercent"
		| "inputVoltageNominal" // V
		| "outputVoltageNominal" // V
		| "outputFrequencyNominalHz"
		| "apparentPowerNominalVA"
		| "realPowerNominalWatts"
		| "shutdownDelaySeconds"
		| "startDelaySeconds"
		| "shutdownTimerSeconds" // only while counting down
		| "startTimerSeconds", // only while counting down
		string
	>
>;

// Values of a "ups" resource in "metrics.latest", "metrics.query" and the
// "metrics.sample" broadcast, keyed by its resource id. A key is absent when the
// unit does not report it.
export type UPSMetric =
	| "batteryPercent"
	| "loadPercent"
	| "runtimeSeconds"
	| "inputVoltage" // V
	| "outputVoltage" // V
	| "batteryVoltage" // V
	| "inputFrequencyHz"
	| "outputFrequencyHz"
	| "realPowerWatts"
	| "apparentPowerVA";

// NAS resources (patrolon-agent-truenas). They belong to the host of the agent.
// Attribute values are strings; numbers in decimal, times in RFC 3339. Unknown
// or unreported attributes are absent.

// kind "pool", externalId "pool:<id>". Metrics: "diskPercent", "usedBytes",
// "totalBytes".
export type PoolAttributes = Partial<
	Record<
		| "poolStatus" // "ONLINE" | "DEGRADED" | "FAULTED" | "OFFLINE" | "UNAVAIL" | "REMOVED"
		| "poolHealthy" // "true" | "false"
		| "poolWarning" // "true" | "false"
		| "statusDetail"
		| "sizeBytes"
		| "allocatedBytes"
		| "freeBytes"
		| "scanFunction" // "SCRUB" | "RESILVER"
		| "scanState" // "SCANNING" | "FINISHED" | "CANCELED"
		| "scanPercent"
		| "scanErrors"
		| "scanStartedAt"
		| "scanEndedAt",
		string
	>
>;

// kind "drive", externalId "drive:<id>". Metric: "temperatureCelsius".
export type DriveAttributes = Partial<
	Record<
		"diskName" | "model" | "serial" | "sizeBytes" | "pool" | "driveType",
		string
	>
>;

// kind "alert", externalId "alert:<id>". Not counted in the dashboard summary.
export type AlertAttributes = Partial<
	Record<
		| "alertLevel" // "INFO" | "NOTICE" | "WARNING" | "ERROR" | "CRITICAL" | "ALERT" | "EMERGENCY"
		| "alertText"
		| "alertAt"
		| "dismissed", // "true" | "false"
		string
	>
>;

// kind "system", externalId "system". Status "down": the NAS API cannot be
// read and the other resources are the last known ones. Not counted in the
// dashboard summary.
export type SystemAttributes = Partial<
	Record<
		"version" | "hostname" | "model" | "cores" | "memoryBytes" | "bootedAt",
		string
	>
>;

// Catalog. "apps.list" returns AppsResponse (devices and admin). Admin only:
// "apps.save" App -> App, "apps.remove" {id}, "apps.suggestions" ->
// List<AppSuggestion>. Broadcast "apps.changed" has no payload.
export interface App {
	id?: string;
	name: string;
	description?: string;
	url: string;
	icon?: string;
	resourceId?: string;
	version?: string;
	position: number;
	healthUrl?: string; // requested by Core; decides status when set
	status?: Status;
	statusSince?: string;
	uptimePercent?: number;
}

export interface AppsResponse {
	items: App[];
	traefikConnected: boolean;
}

export interface AppSuggestion {
	resourceId: string;
	name: string;
	url: string;
	status: Status;
}

// Traefik agent. Its host has os "traefik".
export type RouteAttributes = {
	rule?: string;
	service?: string;
	url?: string;
	tls?: "true" | "false";
	entryPoints?: string;
	provider?: string;
	error?: string;
};
export type ServiceAttributes = { serversUp?: string; serversTotal?: string; provider?: string };
export type CertificateAttributes = { notAfter?: string };
export type TraefikMetric = "requestsPerSec" | "error4xxPercent" | "error5xxPercent" | "latencyMs";

// A Speedtest Tracker host has os "speedtest" and two resources: the system one
// and kind "speedtest", externalId "speedtest". Status "down": the newest test
// failed; "degraded": see the "reason" attribute.
export interface SpeedtestAttributes {
	testedAt?: string; // RFC 3339
	downloadBitsPerSec?: string;
	uploadBitsPerSec?: string;
	latencyMs?: string;
	jitterMs?: string;
	packetLossPercent?: string;
	isp?: string;
	serverName?: string;
	serverLocation?: string;
	reason?: "failed" | "slow" | "stale";
}
export type SpeedtestMetric = "downloadBitsPerSec" | "uploadBitsPerSec" | "latencyMs" | "jitterMs" | "packetLossPercent";

// Watched domain names. Devices: domains.list -> { items: Domain[] },
// domains.history {id} -> { items: DomainChange[] }, domains.refresh {id} ->
// Domain (rate limited). Admin: domains.save DomainRequest -> Domain,
// domains.remove {id}, domains.suggestions -> { items: DomainSuggestion[] }.
// Broadcast "domains.changed" has no payload.
export interface Domain {
	id: string;
	name: string;
	status: Status;
	registrar?: string;
	expiresAt?: string;
	expirySource?: "rdap" | "whois" | "manual";
	certExpiresAt?: string;
	certIssuer?: string;
	a?: string[];
	aaaa?: string[];
	mx?: string[];
	ns?: string[];
	checkedAt?: string;
	problem?: string;
	icon?: string; // data URI of the site's favicon (PNG, JPEG, WebP, GIF, ICO)
}
export interface DomainRequest {
	id?: string;
	name: string;
	expiresOn?: string; // YYYY-MM-DD
}
export interface DomainChange {
	at: string;
	field: "registrar" | "expiresAt" | "certIssuer" | "a" | "aaaa" | "mx" | "ns";
	before?: string[];
	after?: string[];
}
export interface DomainSuggestion {
	name: string;
}
