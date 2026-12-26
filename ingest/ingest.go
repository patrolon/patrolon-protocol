// Package ingest defines the REST bodies used by custom sources under
// /api/v1/ingest, authorized with "Authorization: Bearer <api key>".
//
// PUT /ingest/resources creates or updates resources; one key owns at most 500.
// Only the owner writes to a resource (status, events, metrics), until its key
// is revoked.
// DELETE /ingest/resources/{externalId} (escape "/" as %2F) removes one, ends
// its open incident and answers 204, or 404 when the key may not delete it: a
// key deletes what it owns and what a revoked key left behind.
package ingest

import "github.com/patrolon/patrolon-protocol/domain"

// Events is the body of POST /ingest/events.
type Events struct {
	Events []domain.Event `json:"events"`
}

// Metrics is the body of POST /ingest/metrics. EntityID is the ExternalID.
type Metrics struct {
	Samples []domain.MetricSample `json:"samples"`
}

// Resource is one custom resource and its optional view.
type Resource struct {
	ExternalID string            `json:"externalId"`
	Name       string            `json:"name"`
	Status     domain.Status     `json:"status"`
	Attributes map[string]string `json:"attributes,omitempty"`
	View       *domain.View      `json:"view,omitempty"`
}

// Resources is the body of PUT /ingest/resources.
type Resources struct {
	Resources []Resource `json:"resources"`
}
