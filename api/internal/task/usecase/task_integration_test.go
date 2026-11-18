//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	dropstore "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	notifystore "github.com/benditandayusaputra/tepati/api/internal/notify/adapter/store"
	notifyusecase "github.com/benditandayusaputra/tepati/api/internal/notify/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database/dbtest"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	stockstore "github.com/benditandayusaputra/tepati/api/internal/stock/adapter/store"
	stockusecase "github.com/benditandayusaputra/tepati/api/internal/stock/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/task/adapter/store"
	"github.com/benditandayusaputra/tepati/api/internal/task/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

var taskAt = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

func TestFR_DSH_01_NTF_01_DropShowsTaskStockAndNotification(t *testing.T) {
	pool := dbtest.NewSchema(t)
	clock := testkit.NewClock(taskAt)
	seed := testkit.Seeder{T: t, Pool: pool, At: taskAt}
	storeUser, consignorUser := seed.User("Sri Rahayu"), seed.User("Anton Wijaya")
	storeID := seed.Organization(testkit.Organization{Owner: storeUser, Type: "STORE", Name: "Warung Bu Sri", CityCode: testkit.CitySemarang})
	consignorID := seed.Organization(testkit.Organization{Owner: consignorUser, Type: "CONSIGNOR", Name: "Roti Mas Anton", CityCode: testkit.CitySemarang})
	partnershipID := seed.Partnership(testkit.Partnership{StoreID: storeID, ConsignorID: consignorID})
	roti := seed.Product(testkit.Product{ConsignorID: consignorID, Name: "Roti Manis", SKU: "ROT-0001", ShelfLifeDays: 2})
	seed.Terms(partnershipID, "ON_COUNT", testkit.Term{ProductID: roti, Model: "FIXED_DEPOSIT", RetailPrice: 2000, DepositPrice: 1750})
	writer := testkit.NewSealWriter(t)
	drops, err := dropstore.New(pool, writer, idgen.UUIDv7{})
	if err != nil {
		t.Fatal(err)
	}
	calendar := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	dropService := &dropusecase.Service{Store: drops, Calendar: calendar, Clock: clock, IDs: idgen.UUIDv7{}}
	_, err = dropService.RecordByStore(context.Background(), dropusecase.Actor{UserID: storeUser}, dropusecase.StoreRecordInput{
		PartnershipID: partnershipID, Lines: []dropusecase.LineInput{{ProductID: roti, Qty: 20}},
		PhotoFileIDs: []uuid.UUID{seed.EvidenceFile(storeUser, filesdomain.SourceCamera)}, IdempotencyKey: "kunci-uji-tugas",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertTasks(t, pool, clock, consignorUser, storeUser)
	assertStock(t, stockusecase.Service{Repository: stockstore.New(pool), Clock: clock}, consignorUser, partnershipID, roti)
	assertNotifications(t, notifyusecase.Service{Repository: notifystore.New(pool), Clock: clock}, consignorUser)
}

func assertTasks(t *testing.T, pool *pgxpool.Pool, clock *testkit.ManualClock, consignorUser, storeUser uuid.UUID) {
	t.Helper()
	service := &usecase.Service{Repository: store.New(pool), Clock: clock}
	inbox, err := service.Inbox(context.Background(), consignorUser)
	if err != nil || inbox.OpenCount != 1 || inbox.Tasks[0].Kind != "DROP_REVIEW" || inbox.Tasks[0].Consequence != "Dianggap sesuai" {
		t.Fatalf("consignor inbox = %+v err %v", inbox, err)
	}
	if !inbox.Tasks[0].DueAt.Equal(taskAt.Add(48 * time.Hour)) {
		t.Fatalf("FR-DSH-02 due = %v", inbox.Tasks[0].DueAt)
	}
	storeInbox, err := service.Inbox(context.Background(), storeUser)
	if err != nil || storeInbox.OpenCount != 0 || len(storeInbox.Tasks) != 1 || !storeInbox.Tasks[0].IsWaiting {
		t.Fatalf("store inbox = %+v err %v", storeInbox, err)
	}
}

func assertStock(t *testing.T, service stockusecase.Service, userID, partnershipID, productID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	batches, err := service.PartnershipStock(ctx, stockusecase.Actor{UserID: userID}, partnershipID)
	if err != nil || len(batches) != 1 || batches[0].Remaining != 20 || batches[0].Status != "SAFE" {
		t.Fatalf("FR-STK-01 batches = %+v err %v", batches, err)
	}
	holdings, err := service.Combined(ctx, stockusecase.Actor{UserID: userID})
	if err != nil || len(holdings) != 1 || holdings[0].Units != 20 || holdings[0].PartnerName != "Warung Bu Sri" {
		t.Fatalf("FR-STK-02 holdings = %+v err %v", holdings, err)
	}
	card, err := service.Card(ctx, stockusecase.Actor{UserID: userID}, partnershipID, productID)
	if err != nil || len(card) != 1 || card[0].SourceNumber != "TM-202612-0001" {
		t.Fatalf("FR-STK-04 card = %+v err %v", card, err)
	}
}

func assertNotifications(t *testing.T, service notifyusecase.Service, userID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	inbox, err := service.Inbox(ctx, userID, notifyusecase.InboxQuery{})
	if err != nil || inbox.Unread != 1 || inbox.Items[0].Link == "" {
		t.Fatalf("FR-NTF-01 inbox = %+v err %v", inbox, err)
	}
	if err := service.MarkRead(ctx, userID, inbox.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := service.MarkRead(ctx, userID, inbox.Items[0].ID); err == nil {
		t.Fatal("marking twice must report not found")
	}
	if err := service.MarkAllRead(ctx, userID); err != nil {
		t.Fatal(err)
	}
	snapshot, err := service.Snapshot(ctx, userID)
	if err != nil || snapshot.Unread != 0 || snapshot.Latest == nil {
		t.Fatalf("snapshot = %+v err %v", snapshot, err)
	}
}
