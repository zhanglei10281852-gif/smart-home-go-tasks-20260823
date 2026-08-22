package automation

import (
	"context"
	"time"
)

type Event struct {
	HomeID, DeviceID, Type string
	Value                  float64
	At                     time.Time
}
type Action struct {
	DeviceID, Command string
	Parameters        map[string]string
}
type Evaluator interface {
	Evaluate(context.Context, Automation, Event) ([]Action, error)
}
type RuleEvaluator struct{}

func (RuleEvaluator) Evaluate(ctx context.Context, a Automation, e Event) ([]Action, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if a.Status != Enabled || a.HomeID != e.HomeID {
		return nil, nil
	}
	return []Action{{DeviceID: e.DeviceID, Command: a.ActionType}}, nil
}
