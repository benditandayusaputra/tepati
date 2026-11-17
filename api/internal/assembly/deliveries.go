package assembly

import (
	"context"

	"github.com/google/uuid"

	deliverydomain "github.com/benditandayusaputra/tepati/api/internal/delivery/domain"
	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

const (
	waiveKey       = "waive"
	failedMeasure  = "Batalkan catatan antar gagal"
	failedLabel    = "Catatan antar gagal"
	failedLinkPath = "/app/antar/gagal/"
)

type arrivalRecorder struct{ deliveries *deliveryusecase.Service }

func (r arrivalRecorder) RecordArrival(ctx context.Context, arrival dropusecase.Arrived) error {
	return r.deliveries.Fulfil(ctx, deliveryusecase.Arrival{PartnershipID: arrival.PartnershipID, DropID: arrival.DropID, At: arrival.At})
}

type closureFollower struct{ deliveries *deliveryusecase.Service }

func (f closureFollower) AfterClosure(ctx context.Context, event scheduleusecase.ClosureEvent) error {
	return f.deliveries.AfterClosure(ctx, deliveryusecase.ClosureNotice{
		StoreID: event.StoreID, StoreName: event.StoreName, ClosureID: event.ClosureID, Number: event.Number,
		Window: deliverydomain.Window{Start: event.StartsAt, End: event.EndsAt}, IsCancellation: event.IsCancellation,
	})
}

type deliveryOpener struct{ disputes *disputeusecase.Service }

func (o deliveryOpener) Open(ctx context.Context, r deliveryusecase.DisputeRequest) (uuid.UUID, error) {
	return o.disputes.Open(ctx, disputeusecase.OpenInput{
		SubjectType: subjectFailed, SubjectID: r.SubjectID, SubjectNumber: r.SubjectNumber, PartnershipID: r.PartnershipID,
		ClaimantSide: disputeusecase.SideStore, Reason: r.Reason, Note: r.Note, Proposal: map[string]int64{waiveKey: 1},
		IsBounded: true, EvidenceFileIDs: r.EvidenceFileIDs, OpenedBy: r.OpenedBy,
	})
}

type failedSubject struct{ deliveries *deliveryusecase.Service }

func (s failedSubject) Describe(_ context.Context, claim disputeusecase.Claim) (disputeusecase.Description, error) {
	return disputeusecase.Description{
		Number: "Antar gagal", Link: failedLinkPath + claim.SubjectID.String(), Measure: failedMeasure,
		Lines: []disputeusecase.DescribedLine{{Key: waiveKey, Label: failedLabel, Recorded: 0}},
	}, nil
}

func (s failedSubject) Assess(_ context.Context, claim disputeusecase.Claim) (bool, error) {
	return claim.Proposal[waiveKey] == 1, nil
}

func (s failedSubject) Apply(ctx context.Context, outcome disputeusecase.Outcome) (map[string]any, error) {
	if err := s.deliveries.WaiveFailed(ctx, outcome.SubjectID); err != nil {
		return nil, err
	}
	return map[string]any{"dispute": outcome.Number, "failed_delivery": outcome.SubjectID.String(), "result": "WAIVED"}, nil
}

func (s failedSubject) Release(ctx context.Context, outcome disputeusecase.Outcome) error {
	return s.deliveries.ChargeAfterDispute(ctx, outcome.SubjectID)
}
