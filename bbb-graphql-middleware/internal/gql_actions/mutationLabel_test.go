package gql_actions

import (
	"testing"

	"bbb-graphql-middleware/internal/common"
	"bbb-graphql-middleware/internal/metricstest"

	"golang.org/x/time/rate"
)

// A name outside the GraphQL grammar never becomes a label of gql_mutation_total. Such a name
// cannot name an operation in the document, so the mutation is refused, and counted nowhere.
func TestMutationsAreCountedUnderTheCappedLabel(t *testing.T) {
	c := startClient(t, rate.NewLimiter(rate.Inf, 1))
	mutations := func(label string) float64 {
		return metricstest.Value(common.GqlMutationsCounter.WithLabelValues(label))
	}
	other := mutations(common.OtherOperationLabel)

	if reply := c.mutate(t, "set muted"); reply != "error" {
		t.Fatalf("a mutation whose operationName names no operation was answered with %q", reply)
	}
	if got := mutations(common.OtherOperationLabel); got != other {
		t.Errorf("gql_mutation_total{operationName=%q}: %v -> %v, want no change", common.OtherOperationLabel, other, got)
	}
	if got := mutations("set muted"); got != 0 {
		t.Errorf("the name outside the GraphQL grammar became a label: %v", got)
	}
}
