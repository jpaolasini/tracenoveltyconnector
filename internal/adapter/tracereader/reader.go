// Package tracereader translates OpenTelemetry trace data into domain traces.
package tracereader

import (
	"cmp"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/ptrace"

	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/chain"
	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/trace"
)

const (
	serviceNameKey      = "service.name"
	serviceNamespaceKey = "service.namespace"

	// Stand-ins for missing names. Dropping the span instead would let a sender
	// hide a call by leaving its name out.
	unknownService = "unknown_service"
	unnamedSpan    = "unnamed_span"
)

// Batch is the result of reading trace data.
type Batch struct {
	Traces []trace.Trace
	// Rejected counts spans without a usable trace or span ID.
	Rejected int
}

// Read groups the spans in data by trace. It does not modify data.
func Read(data ptrace.Traces) Batch {
	g := grouping{spans: map[pcommon.TraceID][]trace.Span{}}
	for _, resourceSpans := range data.ResourceSpans().All() {
		attributes := resourceSpans.Resource().Attributes()
		namespace := text(attributes, serviceNamespaceKey)
		service := cmp.Or(text(attributes, serviceNameKey), unknownService)
		for _, scopeSpans := range resourceSpans.ScopeSpans().All() {
			for _, span := range scopeSpans.Spans().All() {
				g.add(namespace, service, span)
			}
		}
	}
	return g.batch()
}

// grouping collects spans by trace, remembering the order traces were first seen so
// that the same input always gives the same output.
type grouping struct {
	order    []pcommon.TraceID
	spans    map[pcommon.TraceID][]trace.Span
	rejected int
}

func (g *grouping) add(namespace, service string, source ptrace.Span) {
	id := source.TraceID()
	span, err := toSpan(namespace, service, source)
	if err != nil || id.IsEmpty() {
		g.rejected++
		return
	}
	if _, known := g.spans[id]; !known {
		g.order = append(g.order, id)
	}
	g.spans[id] = append(g.spans[id], span)
}

func (g *grouping) batch() Batch {
	batch := Batch{Rejected: g.rejected}
	for _, id := range g.order {
		batch.Traces = append(batch.Traces, trace.New(g.spans[id]))
	}
	return batch
}

func toSpan(namespace, service string, source ptrace.Span) (trace.Span, error) {
	operation, err := chain.NewOperation(namespace, service, cmp.Or(source.Name(), unnamedSpan))
	if err != nil {
		return trace.Span{}, err
	}
	return trace.NewSpan(trace.SpanID(source.SpanID()), trace.SpanID(source.ParentSpanID()), operation)
}

func text(attributes pcommon.Map, key string) string {
	value, found := attributes.Get(key)
	if !found {
		return ""
	}
	return value.AsString()
}
