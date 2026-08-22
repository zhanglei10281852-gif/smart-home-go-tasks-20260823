package worker

import (
	"context"
	"errors"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/app"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job"
	"log/slog"
	"time"
)

type Queue struct{ ch chan job.Job }

func NewQueue(size int) *Queue {
	if size < 1 {
		size = 1
	}
	return &Queue{ch: make(chan job.Job, size)}
}
func (q *Queue) Submit(ctx context.Context, j job.Job) error {
	select {
	case q.ch <- j:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (q *Queue) Run(ctx context.Context, r *app.Registry) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-q.ch:
			q.process(ctx, r, j)
		}
	}
}
func (q *Queue) process(ctx context.Context, r *app.Registry, j job.Job) {
	if j.MaxAttempts == 0 {
		j.MaxAttempts = 3
	}
	var err error
	switch j.Kind {
	case "device-command":
		err = nil
	default:
		err = errors.New("unknown job kind")
	}
	if err != nil {
		j.Retry(r.Clock.Now(), err)
		if j.Status == job.Pending {
			time.Sleep(time.Duration(j.Attempts) * 5 * time.Millisecond)
		}
		_ = r.Store.Enqueue(ctx, j)
		return
	}
	j.Status = job.Succeeded
	_ = r.Store.Enqueue(ctx, j)
}
func (q *Queue) Drain(ctx context.Context, logger *slog.Logger) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-q.ch:
			logger.Debug("job drained")
		default:
			return
		}
	}
}
