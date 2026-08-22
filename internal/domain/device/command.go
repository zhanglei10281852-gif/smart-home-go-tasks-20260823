package device

import "context"

type Command struct {
	ID, DeviceID, Action, IdempotencyKey string
	Parameters                           map[string]string
}
type Result struct {
	Accepted bool
	Message  string
}
type Transport interface {
	Send(context.Context, Command) (Result, error)
}
type Simulator struct{}

func (Simulator) Send(ctx context.Context, c Command) (Result, error) {
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	default:
	}
	return Result{Accepted: true, Message: c.Action}, nil
}
