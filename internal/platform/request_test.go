package platform

import (
	"context"
	"testing"
)

func TestRequestIsolation(t *testing.T) {
	a := WithRequestID(context.Background(), "a")
	b := WithRequestID(context.Background(), "b")
	if RequestID(a) == RequestID(b) {
		t.Fatal("isolation")
	}
}
