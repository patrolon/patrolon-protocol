// Package domain holds the normalized data model shared by all components.
package domain

import "time"

// Status is the health of a host or resource.
type Status string

// Health states.
const (
	StatusHealthy  Status = "healthy"
	StatusDegraded Status = "degraded"
	StatusDown     Status = "down"
	StatusUnknown  Status = "unknown"
)

// ResourceKind classifies a monitored resource.
type ResourceKind string

// Resource kinds. A ups has the UPS* attributes; upsStatus is "online",
// "onBattery", "lowBattery" or "unknown".
const (
	KindContainer ResourceKind = "container"
	KindDisk      ResourceKind = "disk"
	KindInterface ResourceKind = "interface"
	KindCheck     ResourceKind = "check"
	KindCustom    ResourceKind = "custom"
	// KindUPS is a UPS read from a NUT server; it belongs to no host.
	KindUPS ResourceKind = "ups"
	// Reported by a NAS agent such as patrolon-agent-truenas, see the Pool*,
	// Drive*, Alert* and System* attributes. The externalId of each starts with
	// PoolPrefix, DrivePrefix or AlertPrefix, or is SystemExternalID.
	KindPool   ResourceKind = "pool"
	KindDrive  ResourceKind = "drive" // a physical disk; "disk" is a file system
	KindAlert  ResourceKind = "alert"
	KindSystem ResourceKind = "system"
	// Reported by patrolon-agent-traefik together with KindSystem, see the
	// Route*, Service* and Cert* attributes. The externalId of each starts with
	// RoutePrefix, ServicePrefix or CertPrefix.
	KindRoute       ResourceKind = "route"
	KindService     ResourceKind = "service"
	KindCertificate ResourceKind = "certificate"
	// KindSpeedtest is the latest result of a Speedtest Tracker, reported by
	// patrolon-agent-speedtest together with KindSystem, see the Speedtest*
	// attributes. Its externalId is SpeedtestExternalID.
	KindSpeedtest ResourceKind = "speedtest"
)

// Severity ranks events and incidents.
type Severity string

// Severities.
const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// IncidentState is the lifecycle position of an incident.
type IncidentState string

// Incident states.
const (
	IncidentOpen         IncidentState = "open"
	IncidentAcknowledged IncidentState = "acknowledged"
	IncidentResolved     IncidentState = "resolved"
)

// Host is a monitored machine.
type Host struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	OS       string            `json:"os"`
	Arch     string            `json:"arch"`
	Status   Status            `json:"status"`
	LastSeen time.Time         `json:"lastSeen"`
	Labels   map[string]string `json:"labels,omitempty"`
}

// Resource is anything monitored on a host.
type Resource struct {
	ID         string            `json:"id"`
	HostID     string            `json:"hostId"`
	Kind       ResourceKind      `json:"kind"`
	ExternalID string            `json:"externalId"`
	Name       string            `json:"name"`
	Status     Status            `json:"status"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// Event is a normalized occurrence. ID is assigned by the source and unique.
type Event struct {
	ID         string            `json:"id"`
	HostID     string            `json:"hostId,omitempty"`
	ResourceID string            `json:"resourceId,omitempty"`
	Type       string            `json:"type"`
	Severity   Severity          `json:"severity"`
	OccurredAt time.Time         `json:"occurredAt"`
	Data       map[string]string `json:"data,omitempty"`
}

// Event types.
const (
	EventContainerStart  = "container.start"
	EventContainerStop   = "container.stop"
	EventContainerDie    = "container.die"
	EventContainerOOM    = "container.oom"
	EventContainerHealth = "container.health_status"
	EventUPSOnline       = "ups.online"
	EventUPSOnBattery    = "ups.on_battery"
	EventUPSLowBattery   = "ups.low_battery"
	// Integration events carry DataName.
	EventIntegrationUnreachable = "integration.unreachable"
	EventIntegrationRecovered   = "integration.recovered"
)

// Incident groups events about one ongoing problem.
type Incident struct {
	ID             string        `json:"id"`
	Fingerprint    string        `json:"fingerprint"`
	HostID         string        `json:"hostId,omitempty"`
	ResourceID     string        `json:"resourceId,omitempty"`
	Title          string        `json:"title"`
	Severity       Severity      `json:"severity"`
	State          IncidentState `json:"state"`
	OpenedAt       time.Time     `json:"openedAt"`
	AcknowledgedAt *time.Time    `json:"acknowledgedAt,omitempty"`
	ResolvedAt     *time.Time    `json:"resolvedAt,omitempty"`
}

// MetricSample is the values of one entity at one instant.
type MetricSample struct {
	EntityID string             `json:"entityId"`
	At       time.Time          `json:"at"`
	Values   map[string]float64 `json:"values"`
}

// Metric value keys. Percentages are 0 to 100 for hosts and disks; a container
// cpuPercent of 100 is one full CPU. An empty entity id means the host.
const (
	MetricCPUPercent       = "cpuPercent"
	MetricMemoryPercent    = "memoryPercent"
	MetricDiskPercent      = "diskPercent"
	MetricMemoryUsedBytes  = "memoryUsedBytes"
	MetricMemoryTotalBytes = "memoryTotalBytes"
	MetricUsedBytes        = "usedBytes"
	MetricTotalBytes       = "totalBytes"
	MetricRxBytesPerSec    = "rxBytesPerSec"
	MetricTxBytesPerSec    = "txBytesPerSec"
	MetricLoad1            = "load1"
	MetricLoad5            = "load5"
	MetricLoad15           = "load15"
	MetricUptimeSeconds    = "uptimeSeconds"
	// MetricCPUCount is the number of logical CPUs of a host.
	MetricCPUCount = "cpuCount"
	// UPS values.
	MetricBatteryPercent = "batteryPercent"
	MetricLoadPercent    = "loadPercent"
	MetricRuntimeSeconds = "runtimeSeconds"
	// Reported only by some units. Voltages are in volts.
	MetricInputVoltage      = "inputVoltage"
	MetricOutputVoltage     = "outputVoltage"
	MetricBatteryVoltage    = "batteryVoltage"
	MetricInputFrequencyHz  = "inputFrequencyHz"
	MetricOutputFrequencyHz = "outputFrequencyHz"
	MetricRealPowerWatts    = "realPowerWatts"
	MetricApparentPowerVA   = "apparentPowerVA"
	// Temperature of a drive.
	MetricTemperatureCelsius = "temperatureCelsius"
)

// Attributes of a ups resource. Values are strings; numbers are written in
// decimal. All but integrationId and upsStatus are absent when the unit does
// not report them.
const (
	UPSIntegrationID = "integrationId"
	UPSStatus        = "upsStatus"
	UPSStatusFlags   = "statusFlags" // as reported, such as "OL CHRG"
	UPSModel         = "model"
	UPSManufacturer  = "manufacturer"
	UPSFirmware      = "firmware"
	UPSBatteryType   = "batteryType"
	UPSBeeperStatus  = "beeperStatus"

	UPSBatteryLowPercent        = "batteryLowPercent"
	UPSInputVoltageNominal      = "inputVoltageNominal"
	UPSOutputVoltageNominal     = "outputVoltageNominal"
	UPSOutputFrequencyNominalHz = "outputFrequencyNominalHz"
	UPSApparentPowerNominalVA   = "apparentPowerNominalVA"
	UPSRealPowerNominalWatts    = "realPowerNominalWatts"
	UPSShutdownDelaySeconds     = "shutdownDelaySeconds"
	UPSStartDelaySeconds        = "startDelaySeconds"
	// Running countdowns; absent when none runs.
	UPSShutdownTimerSeconds = "shutdownTimerSeconds"
	UPSStartTimerSeconds    = "startTimerSeconds"
)

// External ids of NAS resources.
const (
	PoolPrefix       = "pool:"
	DrivePrefix      = "drive:"
	AlertPrefix      = "alert:"
	SystemExternalID = "system"
)

// Attributes of the NAS resources. Values are strings, numbers in decimal,
// times in RFC 3339; all are optional unless Core is said to need them.
const (
	// Pool. Core derives the pool status from the first two.
	PoolStatus         = "poolStatus"  // "ONLINE", "DEGRADED", "FAULTED", "OFFLINE", "UNAVAIL", "REMOVED"
	PoolHealthy        = "poolHealthy" // "true" or "false"
	PoolWarning        = "poolWarning" // "true" or "false"
	PoolStatusDetail   = "statusDetail"
	PoolSizeBytes      = "sizeBytes"
	PoolAllocatedBytes = "allocatedBytes"
	PoolFreeBytes      = "freeBytes"
	PoolScanFunction   = "scanFunction" // "SCRUB" or "RESILVER"
	PoolScanState      = "scanState"    // "SCANNING", "FINISHED", "CANCELED"
	PoolScanPercent    = "scanPercent"
	PoolScanErrors     = "scanErrors" // above 0 opens a warning
	PoolScanStartedAt  = "scanStartedAt"
	PoolScanEndedAt    = "scanEndedAt"

	// Drive. sizeBytes is PoolSizeBytes.
	DriveName   = "diskName" // device name, such as "sda"
	DriveModel  = "model"
	DriveSerial = "serial"
	DrivePool   = "pool"      // pool name
	DriveType   = "driveType" // "HDD" or "SSD"

	// Alert. Core derives the status from level and dismissed.
	AlertLevel     = "alertLevel" // "INFO", "NOTICE", "WARNING", "ERROR", "CRITICAL", "ALERT", "EMERGENCY"
	AlertText      = "alertText"
	AlertAt        = "alertAt"
	AlertDismissed = "dismissed" // "true" or "false"

	// System. A status "down" means the NAS API cannot be read.
	SystemVersion     = "version"
	SystemHostname    = "hostname"
	SystemModel       = "model"
	SystemCores       = "cores"
	SystemMemoryBytes = "memoryBytes"
	SystemBootedAt    = "bootedAt"
)

// Event data keys.
const (
	DataExitCode = "exitCode"
	DataHealth   = "health"
	// DataRequested is "true" on a die that followed a stop signal.
	DataRequested = "requested"
	DataName      = "name"
)

// OSTraefik is Host.OS of a Traefik agent.
const OSTraefik = "traefik"

// OSSpeedtest is Host.OS of a Speedtest Tracker agent.
const OSSpeedtest = "speedtest"

// External id prefixes of Traefik resources.
const (
	RoutePrefix   = "route:"
	ServicePrefix = "service:"
	CertPrefix    = "cert:"
)

// Attributes of the Traefik resources. Values are strings; lists are comma
// separated. The system resource carries SystemVersion.
const (
	RouteRule        = "rule"
	RouteService     = "service" // externalId of the service
	RouteURL         = "url"     // first URL derived from a Host() rule
	RouteTLS         = "tls"     // "true" or "false"
	RouteEntryPoints = "entryPoints"
	RouteProvider    = "provider"
	RouteError       = "error"
	// serversUp and serversTotal are absent without a Traefik health check.
	ServiceServersUp    = "serversUp"
	ServiceServersTotal = "serversTotal"
	CertNotAfter        = "notAfter" // RFC 3339
)

// Metric keys of a Traefik host, present when Traefik exposes Prometheus
// metrics.
const (
	MetricRequestsPerSec = "requestsPerSec"
	MetricError4xxPct    = "error4xxPercent"
	MetricError5xxPct    = "error5xxPercent"
	MetricLatencyMs      = "latencyMs"
)

// SpeedtestExternalID is the external id of a speedtest resource.
const SpeedtestExternalID = "speedtest"

// Attributes of a speedtest resource, about the newest result. The speeds and
// latency are also sent as metric samples dated with the time of each test.
const (
	SpeedtestTestedAt       = "testedAt" // RFC 3339
	SpeedtestDownloadBps    = "downloadBitsPerSec"
	SpeedtestUploadBps      = "uploadBitsPerSec"
	SpeedtestLatencyMs      = "latencyMs"
	SpeedtestJitterMs       = "jitterMs"
	SpeedtestPacketLoss     = "packetLossPercent" // absent when not measured
	SpeedtestISP            = "isp"
	SpeedtestServerName     = "serverName"
	SpeedtestServerLocation = "serverLocation"
	// SpeedtestReason says why the status is not healthy: one of the
	// SpeedtestReason* values, absent otherwise.
	SpeedtestReason = "reason"
)

// Values of SpeedtestReason. A failed test makes the resource down; the others
// make it degraded.
const (
	SpeedtestReasonFailed = "failed" // the newest test did not complete
	SpeedtestReasonSlow   = "slow"   // below a threshold
	SpeedtestReasonStale  = "stale"  // no new result for too long
)

// Metric keys of a speedtest resource, besides MetricLatencyMs.
const (
	MetricDownloadBitsPerSec = "downloadBitsPerSec"
	MetricUploadBitsPerSec   = "uploadBitsPerSec"
	MetricJitterMs           = "jitterMs"
	MetricPacketLossPercent  = "packetLossPercent"
)
