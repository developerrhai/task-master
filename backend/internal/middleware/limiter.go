package middleware

import (
	"sync"
	"time"
)

// Limiter is a fixed-window, in-memory counter. One API process serves the app.
type Limiter struct {
	mu   sync.Mutex
	hits map[string]*window
}

type window struct {
	count int
	ends  time.Time
}

func NewLimiter() *Limiter { return &Limiter{hits: map[string]*window{}} }

// Hit counts one request and returns the count and the time left in the window.
func (l *Limiter) Hit(key string, d time.Duration) (int, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w := l.hits[key]
	if w == nil || now.After(w.ends) {
		if len(l.hits) > 10000 {
			for k, v := range l.hits {
				if now.After(v.ends) {
					delete(l.hits, k)
				}
			}
		}
		w = &window{ends: now.Add(d)}
		l.hits[key] = w
	}
	w.count++
	return w.count, w.ends.Sub(now)
}
