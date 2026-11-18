package domain

import (
	"slices"
	"testing"
)

func TestFR_DSP_08_StatusGroupsCoverEveryStatusOnce(t *testing.T) {
	every := []string{
		StatusOpen, StatusCountered, StatusEscalated, StatusAccepted, StatusDeemed,
		StatusSuperseded, StatusJointCount, StatusUnresolved, StatusWithdrawn,
	}
	active, isActiveKnown := StatusesOf(GroupActive)
	closed, isClosedKnown := StatusesOf(GroupClosed)
	if !isActiveKnown || !isClosedKnown {
		t.Fatal("ACTIVE and CLOSED must be known groups")
	}
	joined := slices.Concat(active, closed)
	slices.Sort(joined)
	slices.Sort(every)
	if !slices.Equal(joined, every) {
		t.Fatalf("ACTIVE %v and CLOSED %v must split %v exactly once", active, closed, every)
	}
	all, isAllKnown := StatusesOf("")
	if !isAllKnown || all == nil || len(all) != 0 {
		t.Fatalf("empty group = %v, %v; want an empty, non-nil list", all, isAllKnown)
	}
	if _, isKnown := StatusesOf("SELESAI"); isKnown {
		t.Fatal("unknown group must not be known")
	}
}
