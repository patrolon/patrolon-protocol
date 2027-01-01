// Package agentmsg defines the messages between agents and Core.
package agentmsg

import "github.com/patrolon/patrolon-protocol/domain"

// Identifiers in agent frames: Core assigns its own UUIDs. Resource.ExternalID
// identifies a resource; Event.ResourceID and MetricSample.EntityID carry that
// ExternalID. An empty value means the host itself. Event.HostID is ignored.
//
// Core acknowledges inventory.snapshot, events.batch and metrics.batch frames
// after they are stored, reusing the frame ID.

// Metric keys Core evaluates against thresholds, see package domain.
const (
	MetricCPUPercent    = domain.MetricCPUPercent
	MetricMemoryPercent = domain.MetricMemoryPercent
	MetricDiskPercent   = domain.MetricDiskPercent
)

// Event data keys Core reads.
const (
	DataExitCode = domain.DataExitCode
	DataHealth   = domain.DataHealth
)

// Message types.
const (
	TypeHello             = "hello"
	TypeWelcome           = "welcome"
	TypeInventorySnapshot = "inventory.snapshot"
	TypeEventsBatch       = "events.batch"
	TypeMetricsBatch      = "metrics.batch"
	TypeHeartbeat         = "heartbeat"
	TypeAck               = "ack"
	TypeConfigUpdate      = "config.update"
	TypeError             = "error"
)

// Hello is the first agent message.
type Hello struct {
	AgentVersion string      `json:"agentVersion"`
	Host         domain.Host `json:"host"`
}

// Welcome accepts the agent and sets its intervals.
type Welcome struct {
	CoreVersion string `json:"coreVersion"`
	Config      Config `json:"config"`
}

// Config is the runtime configuration Core pushes to an agent.
type Config struct {
	MetricsIntervalSeconds   int `json:"metricsIntervalSeconds"`
	HeartbeatIntervalSeconds int `json:"heartbeatIntervalSeconds"`
}

// Limits of one inventory snapshot for the NAS kinds. Core rejects a snapshot
// above them, or with more than 2000 resources in all.
const (
	MaxPools   = 64
	MaxDrives  = 512
	MaxAlerts  = 100
	MaxSystems = 1

	MaxRoutes       = 500
	MaxServices     = 500
	MaxCertificates = 200
)

// InventorySnapshot replaces the known resources of a host. What is left out is
// removed, so a NAS agent that cannot read its API sends the system resource
// with status "down" together with the resources it last knew.
type InventorySnapshot struct {
	Resources []domain.Resource `json:"resources"`
}

// EventsBatch carries events that must be acknowledged.
type EventsBatch struct {
	Events []domain.Event `json:"events"`
}

// MetricsBatch carries metric samples.
type MetricsBatch struct {
	Samples []domain.MetricSample `json:"samples"`
}

// Ack confirms persistence of every frame up to Seq.
type Ack struct {
	Seq uint64 `json:"seq"`
}
