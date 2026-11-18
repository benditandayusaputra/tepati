package domain

import "testing"

func TestFR_NTF_04_InboxFilterFallsBackToAll(t *testing.T) {
	cases := map[string]InboxFilter{
		"":             InboxAll,
		"semua":        InboxAll,
		"belum-dibaca": InboxUnread,
		"mendesak":     InboxUrgent,
		"lain":         InboxAll,
	}
	for raw, want := range cases {
		if got := ParseInboxFilter(raw); got != want {
			t.Errorf("%q: want %q, got %q", raw, want, got)
		}
	}
	if !InboxUnread.IsUnreadOnly() || InboxUnread.IsUrgentOnly() || !InboxUrgent.IsUrgentOnly() || InboxAll.IsUnreadOnly() {
		t.Fatal("unexpected filter flags")
	}
}

func TestFR_NTF_04_InboxHasMoreOnlyPastTwenty(t *testing.T) {
	if HasMoreInbox(20) || !HasMoreInbox(21) {
		t.Fatal("want has more only past twenty")
	}
}
