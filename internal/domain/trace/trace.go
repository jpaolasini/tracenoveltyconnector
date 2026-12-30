// Package trace models the spans of one request and the chains they form.
package trace

import (
	"iter"

	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/chain"
)

// Trace is the set of spans recorded for one request.
type Trace struct {
	roots    []Span
	children map[SpanID][]Span
	complete bool
}

// New returns the trace made of spans, in any order. A span ID that occurs more
// than once is counted once, because clients may send the same span again.
func New(spans []Span) Trace {
	t := Trace{children: make(map[SpanID][]Span, len(spans))}
	seen := make(map[SpanID]struct{}, len(spans))
	for _, span := range spans {
		if _, duplicate := seen[span.id]; duplicate {
			continue
		}
		seen[span.id] = struct{}{}
		if span.isRoot() {
			t.roots = append(t.roots, span)
		} else {
			t.children[span.parent] = append(t.children[span.parent], span)
		}
	}
	t.complete = len(seen) > 0 && t.countReachable() == len(seen)
	return t
}

// Complete reports whether every span can be reached from a root. It is false when
// there is no root, a parent is missing, or spans are each other's parents.
func (t Trace) Complete() bool {
	return t.complete
}

// Chains returns each span that can be reached from a root, with the chain that
// leads to it. Parents come before their children.
func (t Trace) Chains() iter.Seq2[Span, chain.Chain] {
	return func(yield func(Span, chain.Chain) bool) {
		type step struct {
			span  Span
			chain chain.Chain
		}
		// An explicit stack, because recursion depth would be set by the sender.
		pending := make([]step, 0, len(t.roots))
		for _, root := range t.roots {
			pending = append(pending, step{root, chain.New(root.operation)})
		}
		for len(pending) > 0 {
			current := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if !yield(current.span, current.chain) {
				return
			}
			for _, child := range t.children[current.span.id] {
				pending = append(pending, step{child, current.chain.Extend(child.operation)})
			}
		}
	}
}

func (t Trace) countReachable() int {
	count := 0
	pending := append([]Span(nil), t.roots...)
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = append(pending[:len(pending)-1], t.children[current.id]...)
		count++
	}
	return count
}
