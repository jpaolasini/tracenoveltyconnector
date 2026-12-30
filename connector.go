package tracenoveltyconnector

import (
	"context"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/pdata/ptrace"
)

// Compile-time check that traceObserver satisfies the Collector's interface.
var _ connector.Traces = (*traceObserver)(nil)

// traceObserver receives a read-only view of every trace batch. Detection is not
// implemented yet, so it accepts each batch and emits nothing.
type traceObserver struct {
	component.StartFunc
	component.ShutdownFunc
}

// Capabilities declares that the connector never changes the spans it receives.
func (*traceObserver) Capabilities() consumer.Capabilities {
	return consumer.Capabilities{MutatesData: false}
}

// ConsumeTraces always succeeds, because an error here would reach the pipeline
// that delivers the user's traces.
func (*traceObserver) ConsumeTraces(context.Context, ptrace.Traces) error {
	return nil
}
