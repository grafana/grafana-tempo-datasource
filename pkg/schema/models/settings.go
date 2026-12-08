package models

// Settings mirrors the plugin-specific jsonData keys for the schema conformance test.
// Test-only; the backend reads jsonData loosely.
type Settings struct {
	EnableSecureSocksProxy bool           `json:"enableSecureSocksProxy"`
	StreamingEnabled       map[string]any `json:"streamingEnabled"`
	TracesToLogsV2         map[string]any `json:"tracesToLogsV2"`
	TracesToLogs           map[string]any `json:"tracesToLogs"`
	TracesToMetrics        map[string]any `json:"tracesToMetrics"`
	TracesToProfiles       map[string]any `json:"tracesToProfiles"`
	ServiceMap             map[string]any `json:"serviceMap"`
	NodeGraph              map[string]any `json:"nodeGraph"`
	Search                 map[string]any `json:"search"`
	TraceQuery             map[string]any `json:"traceQuery"`
	TimeRangeForTags       float64        `json:"timeRangeForTags"`
	TagLimit               float64        `json:"tagLimit"`
	SpanBar                map[string]any `json:"spanBar"`
}
