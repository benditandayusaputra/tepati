package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/adapter/store/disputedb"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal"
)

const (
	disputePrefix    = "SG"
	disputeDigits    = 5
	correctionPrefix = "KR"
	correctionDigits = 4
	globalZone       = "Asia/Jakarta"
	chainType        = "PARTNERSHIP"
	subjectType      = "DISPUTE"
)

type IDGenerator interface {
	NewID() uuid.UUID
}

type Store struct {
	pool   *pgxpool.Pool
	sealer seal.Writer
	ids    IDGenerator
	zone   *time.Location
}

func New(pool *pgxpool.Pool, sealer seal.Writer, ids IDGenerator) (*Store, error) {
	zone, err := time.LoadLocation(globalZone)
	if err != nil {
		return nil, fmt.Errorf("load numbering zone: %w", err)
	}
	return &Store{pool: pool, sealer: sealer, ids: ids, zone: zone}, nil
}

func (s *Store) InTx(ctx context.Context, fn func(context.Context, usecase.Repository) error) error {
	return database.InTx(ctx, s.pool, func(txCtx context.Context, tx pgx.Tx) error {
		return fn(txCtx, s.repository(tx))
	})
}

func (s *Store) Reader() usecase.Repository {
	return s.repository(s.pool)
}

func (s *Store) repository(db disputedb.DBTX) repository {
	return repository{db: db, queries: disputedb.New(db), sealer: s.sealer, ids: s.ids, zone: s.zone}
}

type repository struct {
	db      disputedb.DBTX
	queries *disputedb.Queries
	sealer  seal.Writer
	ids     IDGenerator
	zone    *time.Location
}

func notFoundOr(err error, action string) error {
	if database.IsNoRows(err) {
		return kernel.ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func (r repository) OwnedOrganization(ctx context.Context, userID uuid.UUID) (usecase.Organization, error) {
	row, err := r.queries.GetOwnedOrganization(ctx, userID)
	if err != nil {
		return usecase.Organization{}, notFoundOr(err, "get owned organization")
	}
	return usecase.Organization{ID: row.ID, Name: row.Name}, nil
}

func (r repository) DisputePartnership(ctx context.Context, disputeID uuid.UUID) (uuid.UUID, error) {
	id, err := r.queries.GetDisputePartnership(ctx, disputeID)
	if err != nil {
		return uuid.Nil, notFoundOr(err, "get dispute partnership")
	}
	return id, nil
}

func (r repository) LockPartnership(ctx context.Context, partnershipID uuid.UUID) (usecase.Parties, error) {
	row, err := r.queries.LockPartnership(ctx, partnershipID)
	if err != nil {
		return usecase.Parties{}, notFoundOr(err, "lock partnership")
	}
	return partiesOf(row.ID, partyRow{
		storeID: row.StoreOrgID, consignorID: row.ConsignorOrgID, storeName: row.StoreName, consignorName: row.ConsignorName, zone: row.StoreTimezone,
	})
}

type partyRow struct {
	storeID, consignorID     uuid.UUID
	storeName, consignorName string
	zone                     string
}

func partiesOf(partnershipID uuid.UUID, row partyRow) (usecase.Parties, error) {
	zone, err := time.LoadLocation(row.zone)
	if err != nil {
		return usecase.Parties{}, fmt.Errorf("load store zone: %w", err)
	}
	return usecase.Parties{
		PartnershipID: partnershipID, StoreID: row.storeID, ConsignorID: row.consignorID,
		StoreName: row.storeName, ConsignorName: row.consignorName, StoreZone: zone,
	}, nil
}

func (r repository) NextNumber(ctx context.Context, at time.Time) (string, error) {
	return numbering.Next(ctx, r.db, numbering.Request{ScopeID: numbering.GlobalScope, Prefix: disputePrefix, At: at, Zone: r.zone, Digits: disputeDigits})
}

func (r repository) Insert(ctx context.Context, dispute usecase.Record) error {
	proposal, err := json.Marshal(dispute.Proposal)
	if err != nil {
		return fmt.Errorf("encode dispute proposal: %w", err)
	}
	proposedBy := dispute.ProposedBySide
	claimantProposals, respondentProposals, err := proposalCounts(dispute.State)
	if err != nil {
		return err
	}
	err = r.queries.InsertDispute(ctx, disputedb.InsertDisputeParams{
		ID: dispute.ID, Number: dispute.Number, SubjectType: dispute.SubjectType, SubjectID: dispute.SubjectID,
		SubjectNumber: dispute.SubjectNumber, PartnershipID: dispute.Parties.PartnershipID, ClaimantSide: dispute.ClaimantSide,
		RespondentSide: dispute.RespondentSide, Reason: dispute.Reason, Note: dispute.Note, Proposal: proposal, ProposedBySide: &proposedBy,
		IsBounded: dispute.State.IsLastBounded, Status: dispute.State.Status, ClaimantProposals: claimantProposals,
		RespondentProposals: respondentProposals, RespondBy: dispute.RespondBy, OpenedBy: &dispute.OpenedBy,
		CreatedAt: dispute.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert dispute: %w", err)
	}
	return nil
}

func (r repository) Lock(ctx context.Context, disputeID uuid.UUID) (usecase.Record, error) {
	row, err := r.queries.LockDispute(ctx, disputeID)
	if err != nil {
		return usecase.Record{}, notFoundOr(err, "lock dispute")
	}
	parties, err := r.LockPartnership(ctx, row.PartnershipID)
	if err != nil {
		return usecase.Record{}, err
	}
	return recordOf(row, parties, "")
}

func (r repository) Update(ctx context.Context, dispute usecase.Record) error {
	proposal, err := json.Marshal(dispute.Proposal)
	if err != nil {
		return fmt.Errorf("encode dispute proposal: %w", err)
	}
	proposedBy, updatedAt := dispute.ProposedBySide, dispute.UpdatedAt
	claimantProposals, respondentProposals, err := proposalCounts(dispute.State)
	if err != nil {
		return err
	}
	err = r.queries.UpdateDispute(ctx, disputedb.UpdateDisputeParams{
		ID: dispute.ID, Status: dispute.State.Status, Proposal: proposal, ProposedBySide: &proposedBy, IsBounded: dispute.State.IsLastBounded,
		ClaimantProposals: claimantProposals, RespondentProposals: respondentProposals,
		RespondBy: dispute.RespondBy, EscalatedAt: dispute.EscalatedAt, ResolvedAt: dispute.ResolvedAt, ResolutionSealID: dispute.SealID,
		UpdatedAt: &updatedAt,
	})
	if err != nil {
		return fmt.Errorf("update dispute: %w", err)
	}
	return nil
}

func proposalCounts(state domain.State) (int32, int32, error) {
	claimant, err := database.Int32(state.ClaimantProposals)
	if err != nil {
		return 0, 0, err
	}
	respondent, err := database.Int32(state.RespondentProposals)
	return claimant, respondent, err
}

func (r repository) AppendRound(ctx context.Context, round usecase.Round) error {
	proposal, err := json.Marshal(nonNil(round.Proposal))
	if err != nil {
		return fmt.Errorf("encode round proposal: %w", err)
	}
	var side *string
	if round.Side != "" {
		side = &round.Side
	}
	evidence := round.EvidenceFileIDs
	if evidence == nil {
		evidence = []uuid.UUID{}
	}
	err = r.queries.InsertRound(ctx, disputedb.InsertRoundParams{
		ID: round.ID, DisputeID: round.DisputeID, Side: side, Action: string(round.Action), Proposal: proposal, Note: round.Note,
		EvidenceFileIds: evidence, ByUser: round.ByUser, CreatedAt: round.At,
	})
	if err != nil {
		return fmt.Errorf("insert dispute round: %w", err)
	}
	return nil
}

func nonNil(proposal map[string]int64) map[string]int64 {
	if proposal == nil {
		return map[string]int64{}
	}
	return proposal
}

func (r repository) ActiveByReason(ctx context.Context, partnershipID uuid.UUID, reason string) ([]uuid.UUID, error) {
	ids, err := r.queries.ListActiveByReason(ctx, disputedb.ListActiveByReasonParams{PartnershipID: partnershipID, Reason: reason})
	if err != nil {
		return nil, fmt.Errorf("list active disputes: %w", err)
	}
	return ids, nil
}

func (r repository) IsOwnEvidence(ctx context.Context, fileIDs []uuid.UUID, userID uuid.UUID) (bool, error) {
	count, err := r.queries.CountOwnEvidence(ctx, disputedb.CountOwnEvidenceParams{Ids: fileIDs, OwnerUserID: userID})
	if err != nil {
		return false, fmt.Errorf("count own evidence: %w", err)
	}
	return int(count) == len(fileIDs), nil
}

func recordOf(row disputedb.Dispute, parties usecase.Parties, sealCode string) (usecase.Record, error) {
	proposal := map[string]int64{}
	if err := json.Unmarshal(row.Proposal, &proposal); err != nil {
		return usecase.Record{}, fmt.Errorf("decode dispute proposal: %w", err)
	}
	record := usecase.Record{
		ID: row.ID, Number: row.Number, SubjectType: row.SubjectType, SubjectID: row.SubjectID, SubjectNumber: row.SubjectNumber,
		Parties: parties, ClaimantSide: row.ClaimantSide, RespondentSide: row.RespondentSide, Reason: row.Reason, Note: row.Note,
		Proposal: proposal, RespondBy: row.RespondBy, EscalatedAt: row.EscalatedAt, CreatedAt: row.CreatedAt, ResolvedAt: row.ResolvedAt,
		SealID: row.ResolutionSealID, SealCode: sealCode,
		State: domain.State{
			Status: row.Status, ClaimantProposals: int(row.ClaimantProposals), RespondentProposals: int(row.RespondentProposals),
			IsLastBounded: row.IsBounded,
		},
	}
	if row.OpenedBy != nil {
		record.OpenedBy = *row.OpenedBy
	}
	if row.ProposedBySide != nil {
		record.ProposedBySide = *row.ProposedBySide
		record.State.LastProposalBy = record.RoleOf(*row.ProposedBySide)
	}
	return record, nil
}
