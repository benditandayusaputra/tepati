package ratelimit

import (
	"testing"
	"time"
)

type movableClock struct{ now time.Time }

func (m *movableClock) Now() time.Time { return m.now }

func TestWindowBlocksAfterLimitUntilOldestHitExpires(t *testing.T) {
	clock := &movableClock{time.Date(2026, 11, 23, 8, 0, 0, 0, time.UTC)}
	window := NewWindow(clock, 3, time.Hour)
	for range 3 {
		if window.RetryAfter("ip") != 0 {
			t.Fatal("want allowed before limit")
		}
		window.Hit("ip")
		clock.now = clock.now.Add(10 * time.Minute)
	}
	if got := window.RetryAfter("ip"); got != 30*time.Minute {
		t.Fatalf("want 30m, got %v", got)
	}
	clock.now = clock.now.Add(30 * time.Minute)
	if got := window.RetryAfter("ip"); got != 0 {
		t.Fatalf("want allowed after window, got %v", got)
	}
}

func TestWindowKeysAreIndependentAndResettable(t *testing.T) {
	clock := &movableClock{time.Date(2026, 11, 23, 8, 0, 0, 0, time.UTC)}
	window := NewWindow(clock, 1, time.Minute)
	window.Hit("a")
	if window.RetryAfter("b") != 0 || window.RetryAfter("a") == 0 {
		t.Fatal("want only key a blocked")
	}
	window.Reset("a")
	if window.RetryAfter("a") != 0 {
		t.Fatal("want key a allowed after reset")
	}
}
