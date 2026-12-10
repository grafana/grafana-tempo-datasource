package models

import "encoding/json"

// Settings mirrors the plugin-specific jsonData keys for the schema conformance test.
// Test-only; the backend reads jsonData loosely.
type Settings struct {
	EnableSecureSocksProxy bool             `json:"enableSecureSocksProxy"`
	StreamingEnabled       StreamingEnabled `json:"streamingEnabled"`
	TracesToLogsV2         TracesToLogsV2   `json:"tracesToLogsV2"`
	TracesToLogs           TracesToLogs     `json:"tracesToLogs"`
	TracesToMetrics        TracesToMetrics  `json:"tracesToMetrics"`
	TracesToProfiles       TracesToProfiles `json:"tracesToProfiles"`
	ServiceMap             ServiceMap       `json:"serviceMap"`
	NodeGraph              NodeGraph        `json:"nodeGraph"`
	Search                 Search           `json:"search"`
	TraceQuery             TraceQuery       `json:"traceQuery"`
	TimeRangeForTags       NumberOrString   `json:"timeRangeForTags"`
	TagLimit               NumberOrString   `json:"tagLimit"`
	SpanBar                SpanBar          `json:"spanBar"`
}

// NumberOrString holds a jsonData value that may be a number or a string, for
// example timeRangeForTags (seconds or a duration such as "3d") and tagLimit
// (the UI stores a numeric string). It has its own MarshalJSON so the
// conformance test does not infer the JSON type from the Go kind.
type NumberOrString struct {
	Value any
}

func (s NumberOrString) MarshalJSON() ([]byte, error) { return json.Marshal(s.Value) }

func (s *NumberOrString) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &s.Value) }

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type StreamingEnabled struct {
	Search  bool `json:"search"`
	Metrics bool `json:"metrics"`
}

type TracesToLogsV2 struct {
	DatasourceUID      string     `json:"datasourceUid"`
	Tags               []KeyValue `json:"tags"`
	SpanStartTimeShift string     `json:"spanStartTimeShift"`
	SpanEndTimeShift   string     `json:"spanEndTimeShift"`
	FilterByTraceID    bool       `json:"filterByTraceID"`
	FilterBySpanID     bool       `json:"filterBySpanID"`
	Query              string     `json:"query"`
	CustomQuery        bool       `json:"customQuery"`
}

// TracesToLogs is the legacy shape, migrated to TracesToLogsV2 on read.
type TracesToLogs struct {
	DatasourceUID      string     `json:"datasourceUid"`
	Tags               []string   `json:"tags"`
	MappedTags         []KeyValue `json:"mappedTags"`
	MapTagNamesEnabled bool       `json:"mapTagNamesEnabled"`
	SpanStartTimeShift string     `json:"spanStartTimeShift"`
	SpanEndTimeShift   string     `json:"spanEndTimeShift"`
	FilterByTraceID    bool       `json:"filterByTraceID"`
	FilterBySpanID     bool       `json:"filterBySpanID"`
	LokiSearch         bool       `json:"lokiSearch"`
}

type MetricQuery struct {
	Name  string `json:"name"`
	Query string `json:"query"`
}

type TracesToMetrics struct {
	DatasourceUID      string        `json:"datasourceUid"`
	Tags               []KeyValue    `json:"tags"`
	Queries            []MetricQuery `json:"queries"`
	SpanStartTimeShift string        `json:"spanStartTimeShift"`
	SpanEndTimeShift   string        `json:"spanEndTimeShift"`
}

type TracesToProfiles struct {
	DatasourceUID string     `json:"datasourceUid"`
	Tags          []KeyValue `json:"tags"`
	ProfileTypeID string     `json:"profileTypeId"`
	Query         string     `json:"query"`
	CustomQuery   bool       `json:"customQuery"`
}

type ServiceMap struct {
	DatasourceUID string `json:"datasourceUid"`
}

type NodeGraph struct {
	Enabled bool `json:"enabled"`
}

type SearchFilter struct {
	ID            string `json:"id"`
	IsCustomValue bool   `json:"isCustomValue"`
	Label         string `json:"label"`
	Operator      string `json:"operator"`
	Scope         string `json:"scope"`
	Tag           string `json:"tag"`
	Value         any    `json:"value"`
	ValueType     string `json:"valueType"`
}

type Search struct {
	Hide    bool           `json:"hide"`
	Filters []SearchFilter `json:"filters"`
}

type TraceQuery struct {
	TimeShiftEnabled   bool   `json:"timeShiftEnabled"`
	SpanStartTimeShift string `json:"spanStartTimeShift"`
	SpanEndTimeShift   string `json:"spanEndTimeShift"`
}

type SpanBar struct {
	Type string `json:"type"`
	Tag  string `json:"tag"`
}
