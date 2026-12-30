// Package chain models the path a request takes from the start of a trace to one
// of its spans.
package chain

import (
	"slices"
	"strings"
)

// MaxDepth is the most operations a chain keeps. It stops a loop of calls from
// creating an unlimited number of chains. The value is provisional.
const MaxDepth = 64

// Chain is the ordered list of operations from the root of a trace to a span,
// inclusive. It is immutable: Extend returns a new chain.
//
// A path longer than MaxDepth keeps its root and its most recent operations. Both
// ends matter: the root says what the request was for, and the last operation is
// the one being judged.
type Chain struct {
	operations []Operation
	pruned     bool
}

// New returns a chain that starts, and so far ends, at root.
func New(root Operation) Chain {
	return Chain{operations: []Operation{root}}
}

// Extend returns the chain that continues from c to next.
//
// Calling the same operation again directly returns c unchanged, so a retry or a
// simple recursion does not look like a new path. At MaxDepth the oldest operation
// after the root is dropped to make room.
func (c Chain) Extend(next Operation) Chain {
	if c.endsWith(next) {
		return c
	}
	// Concat always copies. Appending could let two children of one parent share
	// memory and overwrite each other.
	if len(c.operations) < MaxDepth {
		return Chain{operations: slices.Concat(c.operations, []Operation{next})}
	}
	return Chain{
		operations: slices.Concat(c.operations[:1], c.operations[2:], []Operation{next}),
		pruned:     true,
	}
}

func (c Chain) endsWith(operation Operation) bool {
	return len(c.operations) > 0 && c.operations[len(c.operations)-1] == operation
}

// Depth returns the number of operations the chain keeps, at most MaxDepth.
func (c Chain) Depth() int {
	return len(c.operations)
}

// Pruned reports whether operations after the root were dropped.
func (c Chain) Pruned() bool {
	return c.pruned
}

// String returns the chain in readable form, from the root onwards.
func (c Chain) String() string {
	steps := make([]string, 0, len(c.operations)+1)
	for _, operation := range c.operations {
		steps = append(steps, operation.String())
	}
	if c.pruned {
		steps = slices.Insert(steps, 1, "...")
	}
	return strings.Join(steps, " > ")
}
