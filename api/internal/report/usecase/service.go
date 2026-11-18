package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	orgdomain "github.com/benditandayusaputra/tepati/api/internal/org/domain"
	partnershipdomain "github.com/benditandayusaputra/tepati/api/internal/partnership/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
)

const topRowLimit int32 = 5

var businessTypes = map[orgdomain.Type]bool{orgdomain.TypeConsignor: true, orgdomain.TypeStore: true}

type Actor struct{ UserID uuid.UUID }

type Service struct {
	Repository Repository
	Clock      Clock
}

type Totals struct {
	SalesTotals
	PartnerStock
}

type Dashboard struct {
	Side        string
	Zone        *time.Location
	Period      domain.Period
	Totals      Totals
	Aging       domain.Aging
	NetProfit   *int64
	Daily       []domain.Day[DailySale]
	TopProducts []ProductRank
	TopPartners []PartnerRank
	Insights    []domain.Insight
}

func (s *Service) Dashboard(ctx context.Context, actor Actor) (Dashboard, error) {
	org, err := s.business(ctx, actor)
	if err != nil {
		return Dashboard{}, err
	}
	now := s.Clock.Now()
	scope := Scope{OrgID: org.ID, Zone: org.Zone, Period: domain.Window(partnershipdomain.LocalDate(now, org.Zone))}
	board := Dashboard{Side: org.Type, Zone: org.Zone, Period: scope.Period}
	if err := s.fillSales(ctx, scope, &board); err != nil {
		return Dashboard{}, fmt.Errorf("dashboard sales: %w", err)
	}
	open, err := s.openSettlements(ctx, scope.OrgID, now)
	if err != nil {
		return Dashboard{}, fmt.Errorf("dashboard settlements: %w", err)
	}
	board.Aging = domain.AgeSettlements(open)
	if board.NetProfit, err = s.netProfit(ctx, scope); err != nil {
		return Dashboard{}, fmt.Errorf("dashboard profit: %w", err)
	}
	stock, err := s.stockInsights(ctx, scope, now)
	if err != nil {
		return Dashboard{}, fmt.Errorf("dashboard stock insights: %w", err)
	}
	board.Insights = domain.Rank(append(stock, domain.SettlementInsights(open)...))
	return board, nil
}

func (s *Service) business(ctx context.Context, actor Actor) (Organization, error) {
	org, err := s.Repository.OwnedOrganization(ctx, actor.UserID)
	if err != nil {
		return Organization{}, err
	}
	if !businessTypes[orgdomain.Type(org.Type)] {
		return Organization{}, kernel.ErrNotFound
	}
	return org, nil
}

func (s *Service) fillSales(ctx context.Context, scope Scope, board *Dashboard) error {
	sales, err := s.Repository.SalesTotals(ctx, scope)
	if err != nil {
		return err
	}
	stock, err := s.Repository.PartnerStock(ctx, scope.OrgID)
	if err != nil {
		return err
	}
	daily, err := s.Repository.DailySales(ctx, scope)
	if err != nil {
		return err
	}
	top, err := s.Repository.TopSales(ctx, scope, topRowLimit)
	board.Totals = Totals{SalesTotals: sales, PartnerStock: stock}
	board.Daily = domain.FillDays(scope.Period, daily, func(day DailySale) time.Time { return day.Date })
	board.TopProducts, board.TopPartners = top.Products, top.Partners
	return err
}
