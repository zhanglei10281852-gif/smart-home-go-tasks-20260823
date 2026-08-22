package platform

import (
	"context"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	c := LoadConfig()
	if c.Address == "" || c.DatabaseURL == "" {
		t.Fatal("config")
	}
}
func TestRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "r1")
	if RequestID(ctx) != "r1" {
		t.Fatal("id")
	}
}
func TestClock(t *testing.T) {
	now := time.Now()
	if (FixedClock{Value: now}).Now() != now {
		t.Fatal("clock")
	}
}
