package automation

import (
	"context"
	"testing"
	"time"
)

func TestAutomationState(t *testing.T) {
	a := Automation{Status: Draft}
	if a.Apply(Enabled) != nil {
		t.Fatal("enable")
	}
	if a.Apply(Draft) == nil {
		t.Fatal("rollback")
	}
	if a.Apply(Paused) != nil {
		t.Fatal("pause")
	}
}
func TestEvaluation(t *testing.T) {
	a := Automation{HomeID: "h", Status: Enabled, ActionType: "turn_on"}
	x, err := RuleEvaluator{}.Evaluate(context.Background(), a, Event{HomeID: "h", DeviceID: "d", At: time.Now()})
	if err != nil || len(x) != 1 {
		t.Fatalf("%v %#v", err, x)
	}
	x, err = RuleEvaluator{}.Evaluate(context.Background(), Automation{HomeID: "other", Status: Enabled}, Event{HomeID: "h"})
	if err != nil || len(x) != 0 {
		t.Fatal("filter")
	}
}
