//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/notify/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/notify/domain"
	"github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/notify"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

const signalTimeout = 5 * time.Second

var inboxStart = time.Date(2026, 11, 17, 2, 0, 0, 0, time.UTC)

type inboxHarness struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	service *usecase.Service
	seeder  testkit.Seeder
}

func newInboxHarness(t *testing.T) *inboxHarness {
	t.Helper()
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(inboxStart)
	return &inboxHarness{
		t: t, ctx: context.Background(), pool: pool,
		service: &usecase.Service{Repository: store.New(pool), Clock: clock},
		seeder:  testkit.Seeder{T: t, Pool: pool, At: inboxStart},
	}
}

func (h *inboxHarness) send(userID uuid.UUID, urgency string, at time.Time) uuid.UUID {
	h.t.Helper()
	id := uuid.New()
	err := notify.Send(h.ctx, h.pool, userID, notify.Notification{
		ID: id, Type: "SETTLEMENT_ISSUED", Urgency: urgency, Title: fmt.Sprintf("Kabar %s", at.Format(time.RFC3339)),
		Link: "/app", CreatedAt: at,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return id
}

func (h *inboxHarness) sendMany(userID uuid.UUID, count int) []uuid.UUID {
	h.t.Helper()
	ids := make([]uuid.UUID, 0, count)
	for index := range count {
		ids = append(ids, h.send(userID, notify.UrgencyNormal, inboxStart.Add(time.Duration(index)*time.Minute)))
	}
	return ids
}

func (h *inboxHarness) inbox(userID uuid.UUID, query usecase.InboxQuery) usecase.Inbox {
	h.t.Helper()
	inbox, err := h.service.Inbox(h.ctx, userID, query)
	if err != nil {
		h.t.Fatal(err)
	}
	return inbox
}

func idsOf(items []usecase.Notification) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func expectIDs(t *testing.T, got, want []uuid.UUID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("want %d items, got %d", len(want), len(got))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("item %d: want %s, got %s", index, want[index], got[index])
		}
	}
}

func reversed(ids []uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for index := len(ids) - 1; index >= 0; index-- {
		out = append(out, ids[index])
	}
	return out
}

func TestFR_NTF_04_InboxPagesTwentyNewestFirstByCursor(t *testing.T) {
	h := newInboxHarness(t)
	userID := h.seeder.User("Anton Wijaya")
	newestFirst := reversed(h.sendMany(userID, 25))
	first := h.inbox(userID, usecase.InboxQuery{})
	expectIDs(t, idsOf(first.Items), newestFirst[:domain.InboxPageSize])
	if first.NextCursor == nil || *first.NextCursor != newestFirst[domain.InboxPageSize-1] {
		t.Fatalf("want cursor at the 20th item, got %v", first.NextCursor)
	}
	h.send(userID, notify.UrgencyNormal, inboxStart.Add(time.Hour))
	second := h.inbox(userID, usecase.InboxQuery{After: first.NextCursor})
	expectIDs(t, idsOf(second.Items), newestFirst[domain.InboxPageSize:])
	if second.NextCursor != nil {
		t.Fatalf("want no next cursor, got %v", second.NextCursor)
	}
}

func TestFR_NTF_04_InboxCursorKeepsEqualTimesInOrder(t *testing.T) {
	h := newInboxHarness(t)
	userID := h.seeder.User("Anton Wijaya")
	h.send(userID, notify.UrgencyNormal, inboxStart)
	h.send(userID, notify.UrgencyNormal, inboxStart)
	h.sendMany(userID, domain.InboxPageSize-1)
	first := h.inbox(userID, usecase.InboxQuery{})
	second := h.inbox(userID, usecase.InboxQuery{After: first.NextCursor})
	seen := map[uuid.UUID]int{}
	for _, id := range append(idsOf(first.Items), idsOf(second.Items)...) {
		seen[id]++
	}
	if len(seen) != domain.InboxFetchLimit {
		t.Fatalf("want %d distinct items, got %d", domain.InboxFetchLimit, len(seen))
	}
	for id, count := range seen {
		if count != 1 {
			t.Fatalf("item %s seen %d times", id, count)
		}
	}
}

func TestFR_NTF_04_InboxFiltersUnreadAndUrgent(t *testing.T) {
	h := newInboxHarness(t)
	userID := h.seeder.User("Anton Wijaya")
	ids := h.sendMany(userID, 4)
	urgent := h.send(userID, notify.UrgencyUrgent, inboxStart.Add(time.Hour))
	for _, id := range ids[:2] {
		if err := h.service.MarkRead(h.ctx, userID, id); err != nil {
			t.Fatal(err)
		}
	}
	unread := h.inbox(userID, usecase.InboxQuery{Filter: domain.InboxUnread})
	expectIDs(t, idsOf(unread.Items), []uuid.UUID{urgent, ids[3], ids[2]})
	urgentOnly := h.inbox(userID, usecase.InboxQuery{Filter: domain.InboxUrgent})
	expectIDs(t, idsOf(urgentOnly.Items), []uuid.UUID{urgent})
	all := h.inbox(userID, usecase.InboxQuery{Filter: "lain"})
	if all.Filter != domain.InboxAll || len(all.Items) != 5 {
		t.Fatalf("want all 5 items, got %s %d", all.Filter, len(all.Items))
	}
	for _, inbox := range []usecase.Inbox{unread, urgentOnly, all} {
		if inbox.Unread != 3 {
			t.Fatalf("want unread 3 for %s, got %d", inbox.Filter, inbox.Unread)
		}
	}
}

func TestFR_NTF_04_MarkAllReadClearsUnread(t *testing.T) {
	h := newInboxHarness(t)
	userID := h.seeder.User("Anton Wijaya")
	h.sendMany(userID, 3)
	if err := h.service.MarkAllRead(h.ctx, userID); err != nil {
		t.Fatal(err)
	}
	if got := h.inbox(userID, usecase.InboxQuery{}).Unread; got != 0 {
		t.Fatalf("want 0 unread, got %d", got)
	}
}

func TestFR_NTF_01_MarkReadSignalsBell(t *testing.T) {
	h := newInboxHarness(t)
	userID := h.seeder.User("Anton Wijaya")
	id := h.send(userID, notify.UrgencyNormal, inboxStart)
	conn, err := h.pool.Acquire(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(h.ctx, "LISTEN tepati_notifications"); err != nil {
		t.Fatal(err)
	}
	if err := h.service.MarkRead(h.ctx, userID, id); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(h.ctx, signalTimeout)
	defer cancel()
	for {
		signal, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			t.Fatalf("want signal for %s: %v", userID, err)
		}
		if signal.Payload == userID.String() {
			return
		}
	}
}

func TestBR_AUTHZ_02_OtherUsersNotificationIsNotFound(t *testing.T) {
	h := newInboxHarness(t)
	owner := h.seeder.User("Anton Wijaya")
	other := h.seeder.User("Budi Santoso")
	id := h.send(owner, notify.UrgencyNormal, inboxStart)
	if err := h.service.MarkRead(h.ctx, other, id); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	if got := h.inbox(owner, usecase.InboxQuery{}); got.Unread != 1 {
		t.Fatalf("want owner's item unread, got %d", got.Unread)
	}
	if got := h.inbox(other, usecase.InboxQuery{}); len(got.Items) != 0 {
		t.Fatalf("want empty inbox, got %d", len(got.Items))
	}
	if got := h.inbox(other, usecase.InboxQuery{After: &id}); len(got.Items) != 0 {
		t.Fatalf("want empty page for foreign cursor, got %d", len(got.Items))
	}
}
