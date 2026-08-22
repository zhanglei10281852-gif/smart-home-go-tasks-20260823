package worker

import "time"

func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		return time.Second
	}
	if attempt > 8 {
		attempt = 8
	}
	return time.Duration(attempt) * time.Second
}
func Due(now, next time.Time) bool { return !next.After(now) }
