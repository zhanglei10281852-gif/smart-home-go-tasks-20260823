package worker

import (
	"sync"
	"time"
)

type Lease struct {
	mu     sync.Mutex
	holder string
	until  time.Time
}

func (l *Lease) Acquire(id string, now time.Time, ttl time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder != "" && now.Before(l.until) {
		return false
	}
	l.holder = id
	l.until = now.Add(ttl)
	return true
}
func (l *Lease) Release(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder == id {
		l.holder = ""
		l.until = time.Time{}
	}
}
