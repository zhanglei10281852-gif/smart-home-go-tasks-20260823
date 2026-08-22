package energy

import (
	"context"
	"testing"
)

func TestPolicy(t *testing.T) {
	p := Policy{HomeID: "h", Mode: ModeSavings, MaxPowerW: 100}
	if p.Validate() != nil {
		t.Fatal("valid")
	}
	if (&p).Update(ModeComfort, 0) == nil {
		t.Fatal("invalid")
	}
}
func TestPlan(t *testing.T) {
	p := Policy{HomeID: "h", Mode: ModeBalanced, MaxPowerW: 100}
	items, err := GreedyOptimizer{}.Plan(context.Background(), p, []ScheduleItem{{DeviceID: "a", PowerW: 60}, {DeviceID: "b", PowerW: 60}})
	if err != nil || len(items) != 1 {
		t.Fatalf("%v %#v", err, items)
	}
}
