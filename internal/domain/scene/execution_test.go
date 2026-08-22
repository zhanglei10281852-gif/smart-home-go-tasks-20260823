package scene

import (
	"context"
	"testing"
)

func TestExecuteEmpty(t *testing.T) {
	if err := (SerialExecutor{}).Execute(context.Background(), Scene{}, nil); err != nil {
		t.Fatal(err)
	}
}
func TestExecuteMultiple(t *testing.T) {
	if err := (SerialExecutor{}).Execute(context.Background(), Scene{}, []Step{{Order: 1}, {Order: 2}}); err != nil {
		t.Fatal(err)
	}
}
