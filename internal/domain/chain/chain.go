// Package chain models the path a request takes from the start of a trace to one
// of its spans.
package chain

import (
	"slices"
	"strings"
)

// MaxDepth is the most operations a chain can hold. It stops recursive calls from
// creating an unlimited number of chains.
const MaxDepth = 64

// Chain is the ordered list of operations from the root of a trace to a span,
// inclusive. It is immutable: Extend returns a new chain.
type Chain struct {
	operations []Operation
	truncated  bool
}

// New returns a chain that starts, and so far ends, at root.
func New(root Operation) Chain {
	return Chain{operations: []Operation{root}}
}

// Extend returns the chain that continues from c to next.
//
// Calling the same operation again directly returns c unchanged, so a retry or a
// simple recursion does not look like a new path. Beyond MaxDepth the operation is
// left out and the result is marked as truncated.
func (c Chain) Extend(next Operation) Chain {
	if c.truncated || c.endsWith(next) {
		return c
	}
	if len(c.operations) == MaxDepth {
		return Chain{operations: c.operations, truncated: true}
	}
	// Clip makes append copy. Without it, two children of one parent could share
	// memory and overwrite each other.
	return Chain{operations: append(slices.Clip(c.operations), next)}
}

func (c Chain) endsWith(operation Operation) bool {
	return len(c.operations) > 0 && c.operations[len(c.operations)-1] == operation
}

// Depth returns the number of operations in the chain.
func (c Chain) Depth() int {
	return len(c.operations)
}

// Truncated reports whether operations were left out because of MaxDepth.
func (c Chain) Truncated() bool {
	return c.truncated
}

// String returns the chain in readable form, from the root onwards.
func (c Chain) String() string {
	steps := make([]string, 0, len(c.operations)+1)
	for _, operation := range c.operations {
		steps = append(steps, operation.String())
	}
	if c.truncated {
		steps = append(steps, "...")
	}
	return strings.Join(steps, " > ")
}
