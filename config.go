package tracenoveltyconnector

import "go.opentelemetry.io/collector/component"

// Config holds the user's settings for the connector. It has none yet.
type Config struct{}

func createDefaultConfig() component.Config {
	return &Config{}
}
