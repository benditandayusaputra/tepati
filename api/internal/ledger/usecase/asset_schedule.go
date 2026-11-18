package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

type AssetScheduleView struct {
	Asset AssetView
	Rows  []domain.ScheduleRow
}

func (s *Service) AssetSchedule(ctx context.Context, actor Actor, assetID uuid.UUID) (AssetScheduleView, error) {
	view := AssetScheduleView{Rows: []domain.ScheduleRow{}}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return view, err
	}
	record, err := repo.Asset(ctx, book.OrgID, assetID)
	if err != nil {
		return view, err
	}
	posted, err := repo.PostedDepreciation(ctx, book.OrgID)
	if err != nil {
		return view, err
	}
	months := []time.Time{}
	for _, row := range posted {
		if row.AssetID == record.ID {
			months = append(months, row.Month)
		}
	}
	view.Asset = assetViewOf(record, s.lastMonth(book))
	view.Rows = domain.ScheduleOf(domain.ScheduleInput{
		Asset: record.Asset, DisposedOn: record.DisposedOn, PostedMonths: months,
		CurrentMonth: firstOfMonth(localDate(s.Clock.Now(), book.Zone)),
	})
	return view, nil
}
