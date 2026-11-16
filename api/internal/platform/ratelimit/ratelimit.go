package ratelimit

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type Window struct {
	clock    Clock
	limit    int
	duration time.Duration
	mu       sync.Mutex
	hits     map[string][]time.Time
}

func NewWindow(clock Clock, limit int, duration time.Duration) *Window {
	return &Window{clock: clock, limit: limit, duration: duration, hits: map[string][]time.Time{}}
}

func (w *Window) Hit(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.hits[key] = append(w.recentHits(key), w.clock.Now())
}

func (w *Window) RetryAfter(key string) time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	recent := w.recentHits(key)
	w.hits[key] = recent
	if len(recent) < w.limit {
		return 0
	}
	return recent[len(recent)-w.limit].Add(w.duration).Sub(w.clock.Now())
}

func (w *Window) Reset(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.hits, key)
}

func (w *Window) recentHits(key string) []time.Time {
	cutoff := w.clock.Now().Add(-w.duration)
	recent := []time.Time{}
	for _, at := range w.hits[key] {
		if at.After(cutoff) {
			recent = append(recent, at)
		}
	}
	return recent
}
