package tracenoveltyconnector

import (
	"context"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/consumer"
)

// typeName is the name users write in the Collector configuration.
const typeName = "trace_novelty"

// NewFactory returns the factory the Collector uses to create the connector.
func NewFactory() connector.Factory {
	return connector.NewFactory(
		component.MustNewType(typeName),
		createDefaultConfig,
		connector.WithTracesToMetrics(createTracesToMetrics, component.StabilityLevelDevelopment),
	)
}

func createTracesToMetrics(
	context.Context,
	connector.Settings,
	component.Config,
	consumer.Metrics,
) (connector.Traces, error) {
	return &traceObserver{}, nil
}
