package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	reportdomain "github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/settlement/domain"
)

const maxAgedSettlements = 1000

type Filter struct {
	PartnershipID *uuid.UUID
	Status        string
	Age           string
	List          kernel.ListFilter
}

type SettlementQuery struct {
	OrgID         uuid.UUID
	PartnershipID *uuid.UUID
	Status        string
	IsOpenOnly    bool
	Text          string
	FromDate      *time.Time
	ToDate        *time.Time
	After         *kernel.Cursor
	Limit         int32
}

func (s *Service) List(ctx context.Context, actor Actor, filter Filter) (kernel.Page[Summary], error) {
	repo := s.Store.Reader()
	own, err := repo.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return kernel.Page[Summary]{}, err
	}
	query := queryOf(own.ID, filter)
	if filter.Age == "" {
		return s.pagedList(ctx, repo, query)
	}
	return s.agedList(ctx, query, filter.Age)
}

func queryOf(orgID uuid.UUID, filter Filter) SettlementQuery {
	return SettlementQuery{
		OrgID: orgID, PartnershipID: filter.PartnershipID, Status: filter.Status, Text: filter.List.Text,
		FromDate: filter.List.From, ToDate: filter.List.To, After: filter.List.After, Limit: kernel.ListFetchLimit,
	}
}

func (s *Service) pagedList(ctx context.Context, repo Repository, query SettlementQuery) (kernel.Page[Summary], error) {
	records, err := repo.Settlements(ctx, query)
	if err != nil {
		return kernel.Page[Summary]{}, err
	}
	summaries := make([]Summary, 0, len(records))
	for _, record := range records {
		summaries = append(summaries, s.summaryOf(record, query.OrgID))
	}
	return kernel.PageOf(summaries, cursorOf), nil
}

func (s *Service) agedList(ctx context.Context, query SettlementQuery, age string) (kernel.Page[Summary], error) {
	query.IsOpenOnly, query.After, query.Limit = true, nil, maxAgedSettlements
	records, err := s.Store.Reader().Settlements(ctx, query)
	if err != nil {
		return kernel.Page[Summary]{}, err
	}
	now := s.Clock.Now()
	kept := []Summary{}
	for _, record := range records {
		summary := s.summaryOf(record, query.OrgID)
		if openSettlementOf(summary, now).HasAge(age) {
			kept = append(kept, summary)
		}
	}
	return kernel.Page[Summary]{Items: kept}, nil
}

func openSettlementOf(summary Summary, now time.Time) reportdomain.OpenSettlement {
	storeToday := partnershipdomain.LocalDate(now, summary.StoreZone)
	return reportdomain.OpenSettlement{
		IsOverdue: summary.IsOverdue, IsDisputed: summary.Status == domain.StatusDisputed,
		DaysToDue: reportdomain.DaysBetween(storeToday, summary.DueDate),
	}
}

func cursorOf(summary Summary) kernel.Cursor {
	return kernel.Cursor{At: summary.IssuedAt, ID: summary.ID}
}
