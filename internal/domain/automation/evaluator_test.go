package automation

import (
	"context"
	"testing"
)

func TestEvaluationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := RuleEvaluator{}.Evaluate(ctx, Automation{Status: Enabled, HomeID: "h"}, Event{HomeID: "h"})
	if err == nil {
		t.Fatal("cancel")
	}
}
func TestDraftProducesNothing(t *testing.T) {
	x, err := RuleEvaluator{}.Evaluate(context.Background(), Automation{Status: Draft, HomeID: "h"}, Event{HomeID: "h"})
	if err != nil || len(x) != 0 {
		t.Fatal("draft")
	}
}
