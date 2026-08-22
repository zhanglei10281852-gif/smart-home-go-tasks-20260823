package worker

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job"
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	if Backoff(1) != time.Second || Backoff(3) != 4*time.Second {
		t.Fatal("backoff")
	}
}
func TestLease(t *testing.T) {
	l := &Lease{}
	now := time.Now()
	if !l.Acquire("a", now, time.Minute) {
		t.Fatal("acquire")
	}
	if l.Acquire("b", now, time.Minute) {
		t.Fatal("exclusive")
	}
	l.Release("a")
	if !l.Acquire("b", now, time.Minute) {
		t.Fatal("release")
	}
}
func TestRetry(t *testing.T) {
	j := job.Job{MaxAttempts: 2, Status: job.Running}
	j.Retry(time.Now(), context.Canceled)
	if j.Status != job.Pending {
		t.Fatal("pending")
	}
	j.Retry(time.Now(), context.Canceled)
	if j.Status != job.Dead {
		t.Fatal("dead")
	}
}
