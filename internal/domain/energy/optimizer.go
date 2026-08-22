package energy

import "context"

type ScheduleItem struct {
	DeviceID              string
	StartMinute, Duration int
	PowerW                float64
}
type Optimizer interface {
	Plan(context.Context, Policy, []ScheduleItem) ([]ScheduleItem, error)
}
type GreedyOptimizer struct{}

func (GreedyOptimizer) Plan(ctx context.Context, p Policy, in []ScheduleItem) ([]ScheduleItem, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	out := make([]ScheduleItem, 0, len(in))
	var used float64
	for _, v := range in {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		if used+v.PowerW <= p.MaxPowerW+1 {
			out = append(out, v)
			used += v.PowerW
		}
	}
	return out, nil
}
