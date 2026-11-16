package testkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	filesstore "github.com/benditandayusaputra/tepati/api/internal/files/adapter/store"
	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	filesusecase "github.com/benditandayusaputra/tepati/api/internal/files/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store/scheduledb"
)

type Hours struct {
	ClosedWeekdays []time.Weekday
	OpenFrom       int
	OpenUntil      int
	ReceiveFrom    int
	ReceiveUntil   int
}

type minuteRange struct {
	Start int
	End   int
}

func (s Seeder) StoreHours(storeID uuid.UUID, hours Hours) {
	s.T.Helper()
	ctx := context.Background()
	queries := scheduledb.New(s.Pool)
	effectiveFrom := s.At.AddDate(0, 0, -30)
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		open, receiving := []minuteRange{{hours.OpenFrom, hours.OpenUntil}}, []minuteRange{{hours.ReceiveFrom, hours.ReceiveUntil}}
		for _, closed := range hours.ClosedWeekdays {
			if closed == weekday {
				open, receiving = []minuteRange{}, []minuteRange{}
			}
		}
		openJSON, openErr := json.Marshal(open)
		receivingJSON, receivingErr := json.Marshal(receiving)
		day, dayErr := database.Int32(int(weekday))
		err := errors.Join(openErr, receivingErr, dayErr)
		if err == nil {
			err = queries.InsertStoreHours(ctx, scheduledb.InsertStoreHoursParams{
				OrganizationID: storeID, Version: 1, EffectiveFrom: effectiveFrom, Weekday: day,
				OpenRanges: openJSON, ReceivingRanges: receivingJSON, CreatedAt: s.At,
			})
		}
		if err != nil {
			s.T.Fatalf("seed store hours: %v", err)
		}
	}
}

func (s Seeder) EvidenceFile(ownerUserID uuid.UUID, source filesdomain.Source) uuid.UUID {
	s.T.Helper()
	return s.File(ownerUserID, filesdomain.PurposeEvidence, source)
}

func (s Seeder) File(ownerUserID uuid.UUID, purpose filesdomain.Purpose, source filesdomain.Source) uuid.UUID {
	s.T.Helper()
	id := uuid.New()
	err := filesstore.Insert(context.Background(), s.Pool, filesusecase.Record{
		ID: id, OwnerUserID: ownerUserID, Purpose: purpose, Visibility: filesdomain.VisibilityPrivate,
		ContentType: "image/jpeg", StorageKey: fmt.Sprintf("uji/%s.jpg", id), SHA256: id[:], Source: source,
		Size: 1, Width: 1, Height: 1, CreatedAt: s.At,
	})
	if err != nil {
		s.T.Fatalf("seed file: %v", err)
	}
	return id
}
