package domain

// View describes how clients render a custom resource.
type View struct {
	Blocks []Block `json:"blocks"`
}

// Block renders one value. Type is stat, gauge, chart, list or status.
// Key names a metric value or resource attribute.
type Block struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	Key   string `json:"key"`
	Unit  string `json:"unit,omitempty"`
}
