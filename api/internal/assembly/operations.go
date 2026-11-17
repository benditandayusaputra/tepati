package assembly

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	countstore "github.com/benditandayusaputra/tepati/api/internal/count/adapter/store"
	countdomain "github.com/benditandayusaputra/tepati/api/internal/count/domain"
	countusecase "github.com/benditandayusaputra/tepati/api/internal/count/usecase"
	deliverystore "github.com/benditandayusaputra/tepati/api/internal/delivery/adapter/store"
	deliveryusecase "github.com/benditandayusaputra/tepati/api/internal/delivery/usecase"
	disputestore "github.com/benditandayusaputra/tepati/api/internal/dispute/adapter/store"
	disputeusecase "github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	dropstore "github.com/benditandayusaputra/tepati/api/internal/drop/adapter/store"
	dropusecase "github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	klgusecase "github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
	settlementstore "github.com/benditandayusaputra/tepati/api/internal/settlement/adapter/store"
	settlementusecase "github.com/benditandayusaputra/tepati/api/internal/settlement/usecase"
)

const (
	subjectCount      = "COUNT"
	subjectDrop       = "DROP"
	subjectSettlement = "SETTLEMENT"
	subjectFailed     = "FAILED_DELIVERY"
	amountKey         = "amount"
	settlementLink    = "/app/setoran/"
	valueMeasure      = "Perubahan nilai Setoran (rupiah)"
	valueLabel        = "Nilai Setoran"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type OperationsDeps struct {
	Pool     *pgxpool.Pool
	InPerson *klgusecase.Service
	Sealer   seal.Writer
	Schedule *scheduleusecase.Service
	Clock    Clock
	IDs      IDGenerator
}

type Operations struct {
	Disputes    *disputeusecase.Service
	Drops       *dropusecase.Service
	Counts      *countusecase.Service
	Settlements *settlementusecase.Service
	Deliveries  *deliveryusecase.Service
	Schedule    *scheduleusecase.Service
	Ledger      *ledgerusecase.Service
	Jastip      *jastipusecase.Service
}

func NewOperations(deps OperationsDeps) (Operations, error) {
	disputes, err := disputestore.New(deps.Pool, deps.Sealer, deps.IDs)
	if err != nil {
		return Operations{}, err
	}
	ops := Operations{Schedule: deps.Schedule, Disputes: &disputeusecase.Service{Store: disputes, Subjects: map[string]disputeusecase.Subject{}, Clock: deps.Clock, IDs: deps.IDs}}
	drops, err := dropstore.New(deps.Pool, deps.Sealer, deps.IDs)
	if err != nil {
		return Operations{}, err
	}
	ops.Drops = &dropusecase.Service{Store: drops, Calendar: deps.Schedule, Disputes: dropOpener{disputes: ops.Disputes}, InPerson: inPersonVerifier{klg: deps.InPerson}, Clock: deps.Clock, IDs: deps.IDs}
	ops.Settlements = &settlementusecase.Service{
		Store: settlementstore.New(deps.Pool, deps.IDs), Disputes: settlementOpener{disputes: ops.Disputes}, Clock: deps.Clock, IDs: deps.IDs,
	}
	counts, err := countstore.New(deps.Pool, deps.IDs)
	if err != nil {
		return Operations{}, err
	}
	ops.Counts = &countusecase.Service{
		Store: counts, Settlements: ops.Settlements, Disputes: countOpener{disputes: ops.Disputes}, Clock: deps.Clock, IDs: deps.IDs,
	}
	ops.Deliveries = &deliveryusecase.Service{
		Store: deliverystore.New(deps.Pool, deps.Sealer, deps.IDs), Calendar: deps.Schedule,
		Disputes: deliveryOpener{disputes: ops.Disputes}, Clock: deps.Clock, IDs: deps.IDs,
	}
	ops.Drops.Deliveries = arrivalRecorder{deliveries: ops.Deliveries}
	ops.wireLedger(deps)
	deps.Schedule.Followers = closureFollower{deliveries: ops.Deliveries}
	ops.Disputes.Subjects[subjectFailed] = failedSubject{deliveries: ops.Deliveries}
	ops.Disputes.Subjects[subjectCount] = countSubject{counts: ops.Counts}
	ops.Disputes.Subjects[subjectDrop] = dropSubject{drops: ops.Drops}
	ops.Disputes.Subjects[subjectSettlement] = settlementSubject{settlements: ops.Settlements}
	return ops, nil
}

type countOpener struct{ disputes *disputeusecase.Service }

func (o countOpener) Open(ctx context.Context, r countusecase.DisputeRequest) (uuid.UUID, error) {
	return o.disputes.Open(ctx, disputeusecase.OpenInput{
		SubjectType: subjectCount, SubjectID: r.SubjectID, SubjectNumber: r.SubjectNumber, PartnershipID: r.PartnershipID,
		ClaimantSide: r.ClaimantSide, Reason: r.Reason, Note: r.Note, Proposal: r.Proposal, IsBounded: r.IsBounded,
		EvidenceFileIDs: r.EvidenceFileIDs, OpenedBy: r.OpenedBy,
	})
}

func (o countOpener) SupersedeRemaining(ctx context.Context, partnershipID uuid.UUID) error {
	return o.disputes.SupersedeRemaining(ctx, partnershipID, countdomain.RejectRemainingQty)
}

type dropOpener struct{ disputes *disputeusecase.Service }

func (o dropOpener) Open(ctx context.Context, r dropusecase.DisputeRequest) (uuid.UUID, error) {
	return o.disputes.Open(ctx, disputeusecase.OpenInput{
		SubjectType: subjectDrop, SubjectID: r.SubjectID, SubjectNumber: r.SubjectNumber, PartnershipID: r.PartnershipID,
		ClaimantSide: r.ClaimantSide, Reason: r.Reason, Note: r.Note, Proposal: r.Proposal, IsBounded: r.IsBounded,
		EvidenceFileIDs: r.EvidenceFileIDs, OpenedBy: r.OpenedBy,
	})
}

type settlementOpener struct{ disputes *disputeusecase.Service }

func (o settlementOpener) Open(ctx context.Context, r settlementusecase.DisputeRequest) (uuid.UUID, error) {
	return o.disputes.Open(ctx, disputeusecase.OpenInput{
		SubjectType: subjectSettlement, SubjectID: r.SubjectID, SubjectNumber: r.SubjectNumber, PartnershipID: r.PartnershipID,
		ClaimantSide: r.ClaimantSide, Reason: r.Reason, Note: r.Note, Proposal: map[string]int64{amountKey: r.Amount},
		EvidenceFileIDs: r.EvidenceFileIDs, OpenedBy: r.OpenedBy,
	})
}

type countSubject struct{ counts *countusecase.Service }

func (s countSubject) Describe(ctx context.Context, claim disputeusecase.Claim) (disputeusecase.Description, error) {
	subject, err := s.counts.DescribeForDispute(ctx, claim.SubjectID, claim.Reason)
	lines := make([]disputeusecase.DescribedLine, 0, len(subject.Lines))
	for _, line := range subject.Lines {
		lines = append(lines, disputeusecase.DescribedLine{Key: line.Key, Label: line.Label, Recorded: int64(line.Recorded)})
	}
	return disputeusecase.Description{Number: subject.Number, Link: subject.Link, Measure: subject.Measure, Lines: lines}, err
}

func (s countSubject) Assess(ctx context.Context, claim disputeusecase.Claim) (bool, error) {
	return s.counts.AssessProposal(ctx, claim.SubjectID, claim.Reason, claim.Proposal)
}

func (s countSubject) Apply(ctx context.Context, outcome disputeusecase.Outcome) (map[string]any, error) {
	changes, err := s.counts.ApplyCorrection(ctx, countusecase.CorrectionInput{
		DisputeID: outcome.DisputeID, DisputeNumber: outcome.Number, CountID: outcome.SubjectID, Reason: outcome.Reason,
		Proposal: outcome.Proposal, At: outcome.At,
	})
	if err != nil || len(changes) == 0 {
		return nil, err
	}
	lines := make([]any, 0, len(changes))
	for _, change := range changes {
		lines = append(lines, map[string]any{"product": change.ProductName, "before": change.Before, "after": change.After, "moved": change.Moved})
	}
	return map[string]any{"dispute": outcome.Number, "reason": outcome.Reason, "lines": lines}, nil
}

func (s countSubject) Release(ctx context.Context, outcome disputeusecase.Outcome) error {
	return s.counts.ReleaseDispute(ctx, outcome.SubjectID, outcome.DisputeID)
}

type dropSubject struct{ drops *dropusecase.Service }

func (s dropSubject) Describe(ctx context.Context, claim disputeusecase.Claim) (disputeusecase.Description, error) {
	subject, err := s.drops.DescribeForDispute(ctx, claim.SubjectID)
	lines := make([]disputeusecase.DescribedLine, 0, len(subject.Lines))
	for _, line := range subject.Lines {
		lines = append(lines, disputeusecase.DescribedLine{Key: line.Key, Label: line.Label, Recorded: int64(line.Recorded)})
	}
	return disputeusecase.Description{Number: subject.Number, Link: subject.Link, Measure: subject.Measure, Lines: lines}, err
}

func (s dropSubject) Assess(ctx context.Context, claim disputeusecase.Claim) (bool, error) {
	return s.drops.AssessProposal(ctx, claim.SubjectID, claim.Proposal)
}

func (s dropSubject) Apply(ctx context.Context, outcome disputeusecase.Outcome) (map[string]any, error) {
	changes, err := s.drops.ApplyCorrection(ctx, outcome.SubjectID, outcome.Proposal)
	if err != nil || len(changes) == 0 {
		return nil, err
	}
	lines := make([]any, 0, len(changes))
	for _, change := range changes {
		lines = append(lines, map[string]any{"product": change.ProductName, "before": change.Before, "after": change.After})
	}
	return map[string]any{"dispute": outcome.Number, "reason": outcome.Reason, "lines": lines}, nil
}

func (s dropSubject) Release(ctx context.Context, outcome disputeusecase.Outcome) error {
	return s.drops.ReleaseDispute(ctx, outcome.SubjectID)
}

type settlementSubject struct {
	settlements *settlementusecase.Service
}

func (s settlementSubject) Describe(ctx context.Context, claim disputeusecase.Claim) (disputeusecase.Description, error) {
	subject, err := s.settlements.DescribeValue(ctx, claim.SubjectID)
	return disputeusecase.Description{
		Number: subject.Number, Link: settlementLink + claim.SubjectID.String(), Measure: valueMeasure,
		Lines: []disputeusecase.DescribedLine{{Key: amountKey, Label: valueLabel, Recorded: subject.AmountDue}},
	}, err
}

func (s settlementSubject) Assess(_ context.Context, claim disputeusecase.Claim) (bool, error) {
	return settlementusecase.AssessValue(claim.Proposal)
}

func (s settlementSubject) Apply(ctx context.Context, outcome disputeusecase.Outcome) (map[string]any, error) {
	change, err := s.settlements.ApplyValueCorrection(ctx, settlementusecase.ValueOutcome{
		DisputeID: outcome.DisputeID, SettlementID: outcome.SubjectID, ClaimantSide: outcome.ClaimantSide, Amount: outcome.Proposal[amountKey],
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"dispute": outcome.Number, "reason": outcome.Reason, "amount_change": change}, nil
}

func (s settlementSubject) Release(ctx context.Context, outcome disputeusecase.Outcome) error {
	return s.settlements.ReleaseValueDispute(ctx, outcome.SubjectID, outcome.ClaimantSide)
}

type inPersonVerifier struct{ klg *klgusecase.Service }

func (v inPersonVerifier) ApproverOf(ctx context.Context, check dropusecase.InPersonCheck) (*uuid.UUID, error) {
	_, hash, err := canonical.Hash(check.Payload)
	if err != nil {
		return nil, err
	}
	member, err := v.klg.ApproverOf(ctx, klgusecase.Check{OrgID: check.OrgID, PayloadHash: hash, Code: check.Code, RecordedAt: check.RecordedAt})
	if err != nil || member == nil {
		return nil, err
	}
	return &member.UserID, nil
}
