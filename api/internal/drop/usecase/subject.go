package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
)

const (
	receivedMeasure = "Jumlah diterima"
)

type DisputeLine struct {
	Key      string
	Label    string
	Recorded int
}

type DisputeSubject struct {
	Number  string
	Link    string
	Measure string
	Lines   []DisputeLine
}

func (s *Service) DescribeForDispute(ctx context.Context, dropID uuid.UUID) (DisputeSubject, error) {
	repo := s.Store.Reader()
	_, storeID, err := repo.DropOwners(ctx, dropID)
	if err != nil {
		return DisputeSubject{}, err
	}
	drop, err := repo.Drop(ctx, dropID, storeID)
	if err != nil {
		return DisputeSubject{}, err
	}
	items, err := repo.Items(ctx, dropID)
	if err != nil {
		return DisputeSubject{}, err
	}
	subject := DisputeSubject{Number: drop.Number, Link: dropLink + dropID.String(), Measure: receivedMeasure, Lines: []DisputeLine{}}
	for _, item := range items {
		subject.Lines = append(subject.Lines, DisputeLine{Key: item.ProductID.String(), Label: item.ProductName, Recorded: recordedOf(drop, item)})
	}
	return subject, nil
}

func recordedOf(drop DropRecord, item ItemRecord) int {
	if drop.RecorderSide == domain.SideConsignor || item.QtyReceived == nil {
		return item.QtyDeclared
	}
	return *item.QtyReceived
}

func (s *Service) AssessProposal(ctx context.Context, dropID uuid.UUID, proposal map[string]int64) (bool, error) {
	repo := s.Store.Reader()
	_, storeID, err := repo.DropOwners(ctx, dropID)
	if err != nil {
		return false, err
	}
	drop, err := repo.Drop(ctx, dropID, storeID)
	if err != nil {
		return false, err
	}
	return s.assess(ctx, repo, drop, proposal)
}

func (s *Service) assess(ctx context.Context, repo Repository, drop DropRecord, proposal map[string]int64) (bool, error) {
	items, err := repo.Items(ctx, drop.ID)
	if err != nil {
		return false, err
	}
	lines := make([]domain.QtyLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, domain.QtyLine{ProductKey: item.ProductID.String(), Recorded: recordedOf(drop, item)})
	}
	return domain.ClassifyQtyProposal(lines, proposal)
}

type QtyChange struct {
	ProductName string
	Before      int
	After       int
}

func (s *Service) ApplyCorrection(ctx context.Context, dropID uuid.UUID, proposal map[string]int64) ([]QtyChange, error) {
	var changes []QtyChange
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		drop, err := s.lockForSystem(ctx, repo, dropID)
		if err != nil {
			return err
		}
		changes, err = s.settleQuantities(ctx, repo, drop, func(item ItemRecord) int {
			if value, found := proposal[item.ProductID.String()]; found {
				return int(value)
			}
			return received(item)
		})
		if err != nil {
			return err
		}
		return s.closeDispute(ctx, repo, drop, "CORRECTED")
	})
	return changes, err
}

func (s *Service) ReleaseDispute(ctx context.Context, dropID uuid.UUID) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		drop, err := s.lockForSystem(ctx, repo, dropID)
		if err != nil {
			return err
		}
		if _, err := s.settleQuantities(ctx, repo, drop, func(item ItemRecord) int { return recordedOf(drop, item) }); err != nil {
			return err
		}
		return s.closeDispute(ctx, repo, drop, "RESOLVED")
	})
}

func received(item ItemRecord) int {
	if item.QtyReceived == nil {
		return 0
	}
	return *item.QtyReceived
}

func (s *Service) settleQuantities(ctx context.Context, repo Repository, drop DropRecord, target func(ItemRecord) int) ([]QtyChange, error) {
	items, err := repo.Items(ctx, drop.ID)
	if err != nil {
		return nil, err
	}
	now := s.Clock.Now()
	changes := []QtyChange{}
	for _, item := range items {
		before, after := received(item), target(item)
		if before == after {
			continue
		}
		err := repo.StockIn(ctx, Movement{
			PartnershipID: drop.PartnershipID, ProductID: item.ProductID, DropItemID: item.ID, Qty: after - before, At: now,
			DropID: drop.ID, DropNumber: drop.Number,
		})
		if err != nil {
			return nil, err
		}
		changes = append(changes, QtyChange{ProductName: item.ProductName, Before: before, After: after})
	}
	return changes, nil
}

func (s *Service) closeDispute(ctx context.Context, repo Repository, drop DropRecord, kind string) error {
	if err := repo.UpdateStatus(ctx, StatusChange{DropID: drop.ID, Status: domain.StatusResolved, At: s.Clock.Now()}); err != nil {
		return err
	}
	return s.record(ctx, repo, drop, Event{Kind: kind, ByOrg: drop.StoreID})
}
