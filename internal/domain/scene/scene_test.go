package scene

import (
	"context"
	"testing"
)

func TestSceneFlow(t *testing.T) {
	s := Scene{Status: Draft}
	if s.Transition(Ready) != nil {
		t.Fatal("ready")
	}
	s.Status = Ready
	if s.Transition(Running) != nil {
		t.Fatal("run")
	}
	if s.Transition(Failed) == nil {
		t.Fatal("invalid from ready")
	}
}
func TestSerialCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if (SerialExecutor{}).Execute(ctx, Scene{}, []Step{{}}) == nil {
		t.Fatal("cancel")
	}
}
