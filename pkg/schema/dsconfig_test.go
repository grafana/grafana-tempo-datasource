package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	"github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"k8s.io/kube-openapi/pkg/spec3"

	"github.com/grafana/grafana-tempo-datasource/pkg/schema/models"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// settingsJSONModel adds the keys the plugin SDK reads from jsonData.
type settingsJSONModel struct {
	models.Settings
	KeepCookies       []string `json:"keepCookies"`
	Timeout           float64  `json:"timeout"`
	OAuthPassThru     bool     `json:"oauthPassThru"`
	TLSAuth           bool     `json:"tlsAuth"`
	TLSAuthWithCACert bool     `json:"tlsAuthWithCACert"`
	TLSSkipVerify     bool     `json:"tlsSkipVerify"`
	ServerName        string   `json:"serverName"`
}

//go:generate go test -run TestPlugin -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "tempo",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: settingsJSONModel{},
		SecureKeys:        []string{"basicAuthPassword", "tlsCACert", "tlsClientCert", "tlsClientKey"},
		// Each example's Value is shaped like a v0alpha1 DataSource resource body, with
		// apiVersion and kind set: "spec" holds the root and jsonData fields declared in dsconfig.json, and
		// "secure" holds the write-only secrets as {"create": "<value>"} entries.
		SettingsExamples: &pluginschema.SettingsExamples{
			Examples: map[string]*spec3.Example{
				"": {
					ExampleProps: spec3.ExampleProps{
						Summary:     "Minimal configuration",
						Description: "Connect to a Tempo instance with no authentication. Only the URL is required.",
						Value: map[string]any{
							"apiVersion": "tempo.datasource.grafana.app/v0alpha1",
							"kind":       "DataSource",
							"spec": map[string]any{
								"url": "http://localhost:3200",
							},
						},
					},
				},
				"basicAuth": {
					ExampleProps: spec3.ExampleProps{
						Summary:     "Basic authentication",
						Description: "Authenticate with a username and password. Basic auth also applies to gRPC streaming. Use at most one of basicAuth and oauthPassThru.",
						Value: map[string]any{
							"apiVersion": "tempo.datasource.grafana.app/v0alpha1",
							"kind":       "DataSource",
							"secure": map[string]any{
								"basicAuthPassword": map[string]any{"create": "REPLACE_WITH_PASSWORD"},
							},
							"spec": map[string]any{
								"url":           "https://tempo.example.com",
								"basicAuth":     true,
								"basicAuthUser": "tempo-user",
							},
						},
					},
				},
				"correlations": {
					ExampleProps: spec3.ExampleProps{
						Summary:     "Trace to logs, service graph and tag settings",
						Description: "Link spans to a Loki data source with tracesToLogsV2, read service graph metrics from a Prometheus data source, enable the node graph and streaming search, and change how tags are loaded. timeRangeForTags is in seconds and tagLimit is the maximum number of tags and tag values.",
						Value: map[string]any{
							"apiVersion": "tempo.datasource.grafana.app/v0alpha1",
							"kind":       "DataSource",
							"spec": map[string]any{
								"url": "http://localhost:3200",
								"jsonData": map[string]any{
									"tracesToLogsV2": map[string]any{
										"datasourceUid":      "loki-uid",
										"tags":               []any{map[string]any{"key": "service.name", "value": "service"}},
										"spanStartTimeShift": "-1h",
										"spanEndTimeShift":   "1h",
										"filterByTraceID":    true,
										"filterBySpanID":     false,
										"customQuery":        false,
									},
									"serviceMap":       map[string]any{"datasourceUid": "prometheus-uid"},
									"nodeGraph":        map[string]any{"enabled": true},
									"streamingEnabled": map[string]any{"search": true},
									"timeRangeForTags": 86400,
									"tagLimit":         5000,
								},
							},
						},
					},
				},
			},
		},
	})
}
