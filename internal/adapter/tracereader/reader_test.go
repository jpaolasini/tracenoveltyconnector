package tracereader_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/ptrace"

	"github.com/jpaolasini/tracenoveltyconnector/internal/adapter/tracereader"
)

func TestReadBuildsChainsAcrossServices(t *testing.T) {
	data := ptrace.NewTraces()
	addSpan(addService(data, "shop", "checkout"), 1, 1, 0, "POST /orders")
	addSpan(addService(data, "", "payments"), 1, 2, 1, "POST /charge")
	data.MarkReadOnly() // any write now panics

	batch := tracereader.Read(data)

	require.Len(t, batch.Traces, 1)
	assert.Zero(t, batch.Rejected)
	assert.True(t, batch.Traces[0].Complete())
	assert.Equal(t, []string{
		"shop/checkout: POST /orders",
		"shop/checkout: POST /orders > payments: POST /charge",
	}, chains(batch))
}

func TestReadKeepsTracesApart(t *testing.T) {
	data := ptrace.NewTraces()
	service := addService(data, "", "checkout")
	addSpan(service, 1, 1, 0, "first")
	addSpan(service, 2, 1, 0, "second")
	addSpan(service, 1, 2, 1, "first child")

	batch := tracereader.Read(data)

	require.Len(t, batch.Traces, 2)
	assert.Equal(t, []string{
		"checkout: first", "checkout: first > checkout: first child", "checkout: second",
	}, chains(batch))
}

// DET-6
func TestMissingNamesAreReplacedNotDropped(t *testing.T) {
	data := ptrace.NewTraces()
	addSpan(addService(data, "", ""), 1, 1, 0, "")

	batch := tracereader.Read(data)

	assert.Zero(t, batch.Rejected)
	assert.Equal(t, []string{"unknown_service: unnamed_span"}, chains(batch))
}

func TestSpansWithoutIDsAreRejected(t *testing.T) {
	data := ptrace.NewTraces()
	service := addService(data, "", "checkout")
	addSpan(service, 0, 1, 0, "no trace ID")
	addSpan(service, 1, 0, 0, "no span ID")

	batch := tracereader.Read(data)

	assert.Equal(t, 2, batch.Rejected)
	assert.Empty(t, batch.Traces)
}

func TestReadEmptyData(t *testing.T) {
	assert.Equal(t, tracereader.Batch{}, tracereader.Read(ptrace.NewTraces()))
}

// Whatever arrives on the wire, reading it must not panic or lose count of spans.
func FuzzRead(f *testing.F) {
	data := ptrace.NewTraces()
	service := addService(data, "shop", "checkout")
	addSpan(service, 1, 1, 0, "POST /orders")
	addSpan(service, 1, 2, 1, "GET /stock")
	addSpan(service, 0, 3, 9, "")
	encoded, err := (&ptrace.ProtoMarshaler{}).MarshalTraces(data)
	require.NoError(f, err)
	f.Add(encoded)
	f.Fuzz(func(t *testing.T, encoded []byte) {
		data, err := (&ptrace.ProtoUnmarshaler{}).UnmarshalTraces(encoded)
		if err != nil {
			t.Skip("not trace data")
		}
		batch := tracereader.Read(data)
		assert.LessOrEqual(t, batch.Rejected+len(chains(batch)), data.SpanCount())
	})
}

func BenchmarkRead(b *testing.B) {
	data := ptrace.NewTraces()
	for i := range byte(10) {
		addSpan(addService(data, "shop", "service"), 1, i+1, i, "GET /items")
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, t := range tracereader.Read(data).Traces {
			for _, c := range t.Chains() {
				_ = c.ID()
			}
		}
	}
}

func chains(batch tracereader.Batch) []string {
	var found []string
	for _, t := range batch.Traces {
		for _, c := range t.Chains() {
			found = append(found, c.String())
		}
	}
	return found
}

func addService(data ptrace.Traces, namespace, name string) ptrace.SpanSlice {
	resource := data.ResourceSpans().AppendEmpty()
	if namespace != "" {
		resource.Resource().Attributes().PutStr("service.namespace", namespace)
	}
	if name != "" {
		resource.Resource().Attributes().PutStr("service.name", name)
	}
	return resource.ScopeSpans().AppendEmpty().Spans()
}

func addSpan(spans ptrace.SpanSlice, traceID, id, parent byte, name string) {
	span := spans.AppendEmpty()
	span.SetTraceID(pcommon.TraceID{traceID})
	span.SetSpanID(pcommon.SpanID{id})
	span.SetParentSpanID(pcommon.SpanID{parent})
	span.SetName(name)
}
