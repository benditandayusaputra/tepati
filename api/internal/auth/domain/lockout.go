package domain

import "time"

type LoginFailures struct {
	Count       int
	LockedUntil *time.Time
}

func (f LoginFailures) IsLocked(now time.Time) bool {
	return f.LockedUntil != nil && now.Before(*f.LockedUntil)
}

func (f LoginFailures) RetryAfter(now time.Time) time.Duration {
	if !f.IsLocked(now) {
		return 0
	}
	return f.LockedUntil.Sub(now)
}

func (f LoginFailures) AfterFailure(now time.Time) LoginFailures {
	count := f.Count + 1
	if count < maxConsecutiveLoginFailure {
		return LoginFailures{Count: count}
	}
	lockedUntil := now.Add(loginLockDuration)
	return LoginFailures{Count: 0, LockedUntil: &lockedUntil}
}

func RetryMinutes(wait time.Duration) int {
	minutes := int(wait / time.Minute)
	if wait%time.Minute > 0 {
		minutes++
	}
	return max(minutes, 1)
}

const (
	IPLoginFailureLimit  = maxConsecutiveLoginFailure
	IPLoginFailureWindow = loginLockDuration
)
