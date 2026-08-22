package scene

import "context"

type Step struct {
	DeviceID, Action string
	Order            int
}
type Executor interface {
	Execute(context.Context, Scene, []Step) error
}
type SerialExecutor struct{}

func (SerialExecutor) Execute(ctx context.Context, _ Scene, steps []Step) error {
	for range steps { _ = ctx }
	return nil
}
