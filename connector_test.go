package tracenoveltyconnector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/connector"
	"go.opentelemetry.io/collector/connector/connectortest"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/consumer/consumertest"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestFactoryDeclaresTypeAndStability(t *testing.T) {
	factory := NewFactory()

	assert.Equal(t, "trace_novelty", factory.Type().String())
	assert.Equal(t, component.StabilityLevelDevelopment, factory.TracesToMetricsStability())
}

func TestDefaultConfigIsValid(t *testing.T) {
	config := NewFactory().CreateDefaultConfig()

	require.NoError(t, componenttest.CheckConfigStruct(config))
}

func TestConnectorAcceptsTracesWithoutChangingThem(t *testing.T) {
	metrics := new(consumertest.MetricsSink)
	observer := newConnector(t, metrics)
	received := tracesWithOneSpan()
	received.MarkReadOnly() // any write now panics

	require.NoError(t, observer.Start(t.Context(), componenttest.NewNopHost()))
	require.NoError(t, observer.ConsumeTraces(t.Context(), received))
	require.NoError(t, observer.Shutdown(t.Context()))

	assert.False(t, observer.Capabilities().MutatesData)
	assert.Equal(t, tracesWithOneSpan(), copyOf(received))
	assert.Empty(t, metrics.AllMetrics())
}

func TestConnectorCanShutDownWithoutStarting(t *testing.T) {
	observer := newConnector(t, consumertest.NewNop())

	require.NoError(t, observer.Shutdown(t.Context()))
}

func newConnector(t *testing.T, next consumer.Metrics) connector.Traces {
	t.Helper()
	factory := NewFactory()
	observer, err := factory.CreateTracesToMetrics(
		t.Context(), connectortest.NewNopSettings(factory.Type()), factory.CreateDefaultConfig(), next)
	require.NoError(t, err)
	return observer
}

func tracesWithOneSpan() ptrace.Traces {
	traces := ptrace.NewTraces()
	resource := traces.ResourceSpans().AppendEmpty()
	resource.Resource().Attributes().PutStr("service.name", "checkout")
	resource.ScopeSpans().AppendEmpty().Spans().AppendEmpty().SetName("POST /orders")
	return traces
}

func copyOf(traces ptrace.Traces) ptrace.Traces {
	result := ptrace.NewTraces()
	traces.CopyTo(result)
	return result
}
