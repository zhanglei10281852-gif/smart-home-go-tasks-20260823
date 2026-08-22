package worker

import (
	"testing"
	"time"
)

func TestLeaseExpiry(t *testing.T) {
	l := &Lease{}
	now := time.Now()
	if !l.Acquire("a", now, time.Second) {
		t.Fatal("acquire")
	}
	if !l.Acquire("b", now.Add(2*time.Second), time.Second) {
		t.Fatal("expiry")
	}
}
