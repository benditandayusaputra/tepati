package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/count/domain"
)

var disputeMeasures = map[string]string{
	domain.RejectReturnedQty:  "Jumlah dikembalikan",
	domain.RejectReturnReason: "Jumlah yang seharusnya dibayar",
	domain.RejectRemainingQty: "Sisa fisik",
}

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

func (s *Service) DescribeForDispute(ctx context.Context, countID uuid.UUID, reason string) (DisputeSubject, error) {
	repo := s.Store.Reader()
	_, storeID, err := repo.CountOwners(ctx, countID)
	if err != nil {
		return DisputeSubject{}, err
	}
	count, err := repo.Count(ctx, countID, storeID)
	if err != nil {
		return DisputeSubject{}, err
	}
	lines, err := repo.Lines(ctx, countID)
	if err != nil {
		return DisputeSubject{}, err
	}
	subject := DisputeSubject{Number: count.Number, Link: countLink + countID.String(), Measure: disputeMeasures[reason], Lines: []DisputeLine{}}
	for _, line := range lines {
		subject.Lines = append(subject.Lines, DisputeLine{Key: line.ProductID.String(), Label: line.ProductName, Recorded: recordedFor(reason, line)})
	}
	return subject, nil
}

func recordedFor(reason string, line LineView) int {
	switch reason {
	case domain.RejectRemainingQty:
		return line.Remaining
	case domain.RejectReturnReason:
		return 0
	default:
		return line.Returned
	}
}

func (s *Service) AssessProposal(ctx context.Context, countID uuid.UUID, reason string, proposal map[string]int64) (bool, error) {
	lines, err := s.Store.Reader().Lines(ctx, countID)
	if err != nil {
		return false, err
	}
	return domain.ClassifyRejection(reason, rejectionLines(lines), proposal)
}
