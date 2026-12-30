package trace_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/chain"
	"github.com/jpaolasini/tracenoveltyconnector/internal/domain/trace"
)

func TestSpanRequiresID(t *testing.T) {
	_, err := trace.NewSpan(trace.SpanID{}, trace.SpanID{}, operation(t, "checkout"))

	require.ErrorIs(t, err, trace.ErrMissingSpanID)
}

func TestChainsFollowParents(t *testing.T) {
	// Children arrive before their parents, as they often do in practice.
	tr := trace.New([]trace.Span{
		span(t, 4, 3, "stripe"),
		span(t, 3, 1, "payments"),
		span(t, 2, 1, "fraud"),
		span(t, 1, 0, "checkout"),
	})

	assert.True(t, tr.Complete())
	assert.ElementsMatch(t, []string{
		"checkout: call",
		"checkout: call > fraud: call",
		"checkout: call > payments: call",
		"checkout: call > payments: call > stripe: call",
	}, chains(tr))
}

// DET-40
func TestCompleteness(t *testing.T) {
	tests := map[string]struct {
		spans      []trace.Span
		complete   bool
		wantChains int
	}{
		"no spans":       {nil, false, 0},
		"single root":    {[]trace.Span{span(t, 1, 0, "a")}, true, 1},
		"two roots":      {[]trace.Span{span(t, 1, 0, "a"), span(t, 2, 0, "b")}, true, 2},
		"no root":        {[]trace.Span{span(t, 2, 1, "b")}, false, 0},
		"missing parent": {[]trace.Span{span(t, 1, 0, "a"), span(t, 3, 2, "c")}, false, 1},
		"own parent":     {[]trace.Span{span(t, 1, 0, "a"), span(t, 2, 2, "b")}, false, 1},
		"parent loop": {
			[]trace.Span{span(t, 1, 0, "a"), span(t, 2, 3, "b"), span(t, 3, 2, "c")}, false, 1,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			tr := trace.New(test.spans)
			assert.Equal(t, test.complete, tr.Complete())
			assert.Len(t, chains(tr), test.wantChains)
		})
	}
}

// DET-42
func TestRepeatedSpanCountsOnce(t *testing.T) {
	tr := trace.New([]trace.Span{span(t, 1, 0, "a"), span(t, 2, 1, "b"), span(t, 2, 1, "b"), span(t, 1, 0, "a")})

	assert.True(t, tr.Complete())
	assert.Len(t, chains(tr), 2)
}

func TestChainsCanStopEarly(t *testing.T) {
	tr := trace.New([]trace.Span{span(t, 1, 0, "a"), span(t, 2, 1, "b")})
	visited := 0
	for s := range tr.Chains() {
		assert.Equal(t, operation(t, "a"), s.Operation())
		visited++
		break
	}
	assert.Equal(t, 1, visited)
}

// Any set of parent links must end, and visit no span twice.
func FuzzAnyParentLinks(f *testing.F) {
	f.Add([]byte{0, 1, 1, 3})
	f.Add([]byte{2, 1})
	f.Add([]byte{1})
	f.Fuzz(func(t *testing.T, parents []byte) {
		if len(parents) > 255 {
			t.Skip("span IDs in this test are one byte")
		}
		spans := make([]trace.Span, len(parents))
		for i, parent := range parents {
			spans[i] = span(t, byte(i+1), parent, "a")
		}
		tr := trace.New(spans)
		assert.Equal(t, tr.Complete(), len(spans) > 0 && len(chains(tr)) == len(spans))
	})
}

func chains(tr trace.Trace) []string {
	var found []string
	for _, c := range tr.Chains() {
		found = append(found, c.String())
	}
	return found
}

func span(tb testing.TB, id, parent byte, service string) trace.Span {
	tb.Helper()
	s, err := trace.NewSpan(trace.SpanID{id}, trace.SpanID{parent}, operation(tb, service))
	require.NoError(tb, err)
	return s
}

func operation(tb testing.TB, service string) chain.Operation {
	tb.Helper()
	o, err := chain.NewOperation("", service, "call")
	require.NoError(tb, err)
	return o
}
