package chain_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/chain"
)

func TestOperationRequiresServiceAndName(t *testing.T) {
	tests := map[string]struct {
		namespace, service, name string
		want                     error
	}{
		"complete":           {"shop", "checkout", "POST /orders", nil},
		"namespace optional": {"", "checkout", "POST /orders", nil},
		"no service":         {"shop", "", "POST /orders", chain.ErrMissingService},
		"no name":            {"shop", "checkout", "", chain.ErrMissingName},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := chain.NewOperation(test.namespace, test.service, test.name)
			require.ErrorIs(t, err, test.want)
		})
	}
}

func TestSamePathHasSameID(t *testing.T) {
	assert.Equal(t, path(t, "checkout", "payments").ID(), path(t, "checkout", "payments").ID())
}

// DET-20: how an operation was reached is part of its identity.
func TestDifferentPathsHaveDifferentIDs(t *testing.T) {
	paths := map[string]chain.Chain{
		"checkout then stripe": path(t, "checkout", "stripe"),
		"health then stripe":   path(t, "health", "stripe"),
		"reversed":             path(t, "stripe", "checkout"),
		"only stripe":          path(t, "stripe"),
		"extra hop":            path(t, "checkout", "payments", "stripe"),
	}
	seen := map[chain.ID]string{}
	for name, p := range paths {
		assert.Empty(t, seen[p.ID()], "%s has the same ID", name)
		seen[p.ID()] = name
	}
}

// DET-21: moving a character between fields must change the ID.
func TestIDDoesNotConfuseFieldBoundaries(t *testing.T) {
	first := chain.New(operation(t, "a", "bc", "d"))
	second := chain.New(operation(t, "ab", "c", "d"))

	assert.NotEqual(t, first.ID(), second.ID())
}

// DET-21: IDs are stored. If this fails, the encoding changed: raise
// encodingVersion and plan a migration instead of updating the value. The expected
// value was calculated outside this code.
func TestIDIsStableAcrossReleases(t *testing.T) {
	c := chain.New(operation(t, "shop", "checkout", "POST /orders")).
		Extend(operation(t, "", "payments", "POST /charge"))

	assert.Equal(t, "af164a3bdfe74b41aecff78303080ac9", c.ID().String())
}

// DET-23
func TestDirectRepeatsCollapse(t *testing.T) {
	assert.Equal(t, path(t, "checkout", "retry"), path(t, "checkout", "retry", "retry", "retry"))
	assert.Equal(t, 3, path(t, "a", "b", "a").Depth(), "a return visit is not a direct repeat")
}

// DET-23
func TestDepthIsCapped(t *testing.T) {
	full := chain.New(operation(t, "", "service-1", "call"))
	for i := 2; i <= chain.MaxDepth; i++ {
		full = full.Extend(operation(t, "", "service-"+strconv.Itoa(i), "call"))
	}
	require.Equal(t, chain.MaxDepth, full.Depth())
	require.False(t, full.Truncated())

	beyond := full.Extend(operation(t, "", "one-more", "call"))
	other := full.Extend(operation(t, "", "another", "call"))

	assert.Equal(t, chain.MaxDepth, beyond.Depth())
	assert.True(t, beyond.Truncated())
	assert.NotEqual(t, full.ID(), beyond.ID())
	assert.Equal(t, beyond.ID(), other.ID(), "everything past the cap is one chain")
	assert.Equal(t, beyond, beyond.Extend(operation(t, "", "deeper", "call")))
}

func TestExtendDoesNotChangeParentOrSiblings(t *testing.T) {
	parent := path(t, "a", "b", "c")
	before := parent.String()

	left := parent.Extend(operation(t, "", "left", "call"))
	right := parent.Extend(operation(t, "", "right", "call"))

	assert.Equal(t, before, parent.String())
	assert.Equal(t, before+" > left: call", left.String())
	assert.Equal(t, before+" > right: call", right.String())
}

func TestStringReadsFromRoot(t *testing.T) {
	c := chain.New(operation(t, "shop", "checkout", "POST /orders")).
		Extend(operation(t, "", "payments", "POST /charge"))
	assert.Equal(t, "shop/checkout: POST /orders > payments: POST /charge", c.String())

	for i := range chain.MaxDepth {
		c = c.Extend(operation(t, "", strconv.Itoa(i), "call"))
	}
	assert.Contains(t, c.String(), " > ...")
}

// DET-21, DET-22: two operations share an ID only if they are the same.
func FuzzIDIsUnambiguous(f *testing.F) {
	f.Add("a", "bc", "d", "ab", "c", "d")
	f.Add("", "a", "b", "", "a", "b")
	f.Add("", "a > b", "c", "", "a", "b > c")
	f.Fuzz(func(t *testing.T, ns1, svc1, name1, ns2, svc2, name2 string) {
		first, err1 := chain.NewOperation(ns1, svc1, name1)
		second, err2 := chain.NewOperation(ns2, svc2, name2)
		if err1 != nil || err2 != nil {
			t.Skip("not a valid operation")
		}
		assert.Equal(t, first == second, chain.New(first).ID() == chain.New(second).ID())
	})
}

func BenchmarkExtendAndID(b *testing.B) {
	parent := path(b, "gateway", "checkout", "payments", "ledger")
	next := operation(b, "shop", "audit", "POST /entries")
	b.ReportAllocs()
	for b.Loop() {
		_ = parent.Extend(next).ID()
	}
}

func path(tb testing.TB, services ...string) chain.Chain {
	tb.Helper()
	c := chain.New(operation(tb, "", services[0], "call"))
	for _, service := range services[1:] {
		c = c.Extend(operation(tb, "", service, "call"))
	}
	return c
}

func operation(tb testing.TB, namespace, service, name string) chain.Operation {
	tb.Helper()
	o, err := chain.NewOperation(namespace, service, name)
	require.NoError(tb, err)
	return o
}
