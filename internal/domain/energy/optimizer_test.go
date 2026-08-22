package energy

import (
	"context"
	"testing"
)

func TestOptimizerRejectsInvalid(t *testing.T) {
	_, err := GreedyOptimizer{}.Plan(context.Background(), Policy{HomeID: "h", Mode: ModeBalanced, MaxPowerW: 0}, nil)
	if err == nil {
		t.Fatal("invalid")
	}
}
func TestOptimizerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := GreedyOptimizer{}.Plan(ctx, Policy{HomeID: "h", Mode: ModeBalanced, MaxPowerW: 10}, []ScheduleItem{{PowerW: 1}})
	if err == nil {
		t.Fatal("cancel")
	}
}
