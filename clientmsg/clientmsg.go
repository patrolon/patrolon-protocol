// Package clientmsg defines the WebSocket message types of mobile and admin.
package clientmsg

// Requests available to paired devices and the administrator.
const (
	OverviewGet     = "overview.get"
	HostsList       = "hosts.list"
	HostsGet        = "hosts.get"
	ResourcesList   = "resources.list"
	ResourcesGet    = "resources.get"
	MetricsQuery    = "metrics.query"
	MetricsLatest   = "metrics.latest"
	AvailabilityGet = "availability.get"
	// IntegrationsList is readable by devices; it holds no secrets.
	IntegrationsList = "integrations.list"
	EventsList       = "events.list"
	IncidentsList    = "incidents.list"
	IncidentsAck     = "incidents.ack"
	// A device may only revoke itself; the administrator any device.
	DevicesRevoke  = "devices.revoke"
	PushStatus     = "push.status"
	PushRegister   = "push.register"
	PushUnregister = "push.unregister"
	PreferencesGet = "preferences.get"
	PreferencesSet = "preferences.set"
	ChecksList     = "checks.list"
	ChecksCreate   = "checks.create"
	ChecksUpdate   = "checks.update"
	ChecksDelete   = "checks.delete"
	// AppsList is readable by devices; the reply is AppsResponse.
	AppsList = "apps.list"
)

// Requests available to the administrator only.
const (
	DevicesList   = "devices.list"
	AgentsList    = "agents.list"
	AgentsRemove  = "agents.remove"
	PairingCreate = "pairing.create"
	PairingCancel = "pairing.cancel"
	ChannelsList  = "channels.list"
	ChannelsSet   = "channels.set"
	ChannelsTest  = "channels.test"
	APIKeysCreate = "apikeys.create"
	APIKeysList   = "apikeys.list"
	APIKeysRevoke = "apikeys.revoke"
	PresenceList  = "presence.list"
	// Integration changes.
	IntegrationsCreate = "integrations.create"
	IntegrationsRemove = "integrations.remove"
	// Catalog changes. AppsSave takes App and returns it, AppsRemove IDRequest,
	// AppsSuggestions returns List[AppSuggestion].
	AppsSave        = "apps.save"
	AppsRemove      = "apps.remove"
	AppsSuggestions = "apps.suggestions"
)

// Broadcasts sent by Core. Payloads: incident.* domain.Incident, host.status
// domain.Host, resource.upserted domain.Resource, resource.removed IDRequest,
// event.created domain.Event, metrics.sample domain.MetricSample,
// presence.changed Presence; resync.required has none.
const (
	IncidentOpened   = "incident.opened"
	IncidentUpdated  = "incident.updated"
	IncidentResolved = "incident.resolved"
	HostStatus       = "host.status"
	ResourceUpserted = "resource.upserted"
	ResourceRemoved  = "resource.removed"
	EventCreated     = "event.created"
	MetricsSample    = "metrics.sample"
	ResyncRequired   = "resync.required"
	PresenceChanged  = "presence.changed"
	// AppsChanged has no payload; clients list again.
	AppsChanged = "apps.changed"
)
