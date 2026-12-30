package trace

import (
	"errors"

	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/chain"
)

// ErrMissingSpanID is returned when a span has no ID.
var ErrMissingSpanID = errors.New("span has no ID")

// SpanID identifies a span within its trace. The zero value means "none".
type SpanID [8]byte

// Span is one operation in a trace, linked to the span that caused it.
type Span struct {
	id        SpanID
	parent    SpanID
	operation chain.Operation
}

// NewSpan returns a span. A zero parent makes it a root.
func NewSpan(id, parent SpanID, operation chain.Operation) (Span, error) {
	if id == (SpanID{}) {
		return Span{}, ErrMissingSpanID
	}
	return Span{id: id, parent: parent, operation: operation}, nil
}

// Operation returns the work the span describes.
func (s Span) Operation() chain.Operation {
	return s.operation
}

func (s Span) isRoot() bool {
	return s.parent == SpanID{}
}
