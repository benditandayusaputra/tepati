package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const disputeLink = "/app/sanggahan/"

type Service struct {
	Store    Store
	Subjects map[string]Subject
	Clock    Clock
	IDs      IDGenerator
}

type OpenInput struct {
	SubjectType     string
	SubjectID       uuid.UUID
	SubjectNumber   string
	PartnershipID   uuid.UUID
	ClaimantSide    string
	Reason          string
	Note            string
	Proposal        map[string]int64
	IsBounded       bool
	EvidenceFileIDs []uuid.UUID
	OpenedBy        uuid.UUID
}

func (s *Service) Open(ctx context.Context, input OpenInput) (uuid.UUID, error) {
	var disputeID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		parties, err := repo.LockPartnership(ctx, input.PartnershipID)
		if err != nil {
			return err
		}
		if err := ensureOwnEvidence(ctx, repo, input.EvidenceFileIDs, input.OpenedBy); err != nil {
			return err
		}
		record, err := s.newRecord(ctx, repo, parties, input)
		if err != nil {
			return err
		}
		disputeID = record.ID
		if err := s.awaitTurn(ctx, repo, &record); err != nil {
			return err
		}
		if err := repo.Insert(ctx, record); err != nil {
			return err
		}
		opener := input.OpenedBy
		return repo.AppendRound(ctx, Round{
			ID: s.IDs.NewID(), DisputeID: record.ID, Side: input.ClaimantSide, Action: domain.ActionPropose, Proposal: input.Proposal,
			Note: input.Note, EvidenceFileIDs: input.EvidenceFileIDs, ByUser: &opener, At: record.CreatedAt,
		})
	})
	return disputeID, err
}

func (s *Service) newRecord(ctx context.Context, repo Repository, parties Parties, input OpenInput) (Record, error) {
	now := s.Clock.Now()
	number, err := repo.NextNumber(ctx, now)
	if err != nil {
		return Record{}, err
	}
	respondent := SideStore
	if input.ClaimantSide == SideStore {
		respondent = SideConsignor
	}
	return Record{
		ID: s.IDs.NewID(), Number: number, SubjectType: input.SubjectType, SubjectID: input.SubjectID, SubjectNumber: input.SubjectNumber,
		Parties: parties, ClaimantSide: input.ClaimantSide, RespondentSide: respondent, Reason: input.Reason, Note: input.Note,
		Proposal: input.Proposal, ProposedBySide: input.ClaimantSide, OpenedBy: input.OpenedBy, CreatedAt: now,
		State: domain.State{
			Status: domain.StatusOpen, ClaimantProposals: 1, LastProposalBy: domain.RoleClaimant, IsLastBounded: input.IsBounded,
		},
	}, nil
}

func ensureOwnEvidence(ctx context.Context, repo Repository, fileIDs []uuid.UUID, userID uuid.UUID) error {
	if len(fileIDs) == 0 {
		return nil
	}
	if len(fileIDs) > maxEvidence {
		return kernel.Invalid("evidence_file_ids", "EVIDENCE_LIMIT")
	}
	isOwn, err := repo.IsOwnEvidence(ctx, fileIDs, userID)
	if err != nil {
		return err
	}
	if !isOwn {
		return kernel.Invalid("evidence_file_ids", "FILE_NOT_ALLOWED")
	}
	return nil
}

func (s *Service) SupersedeRemaining(ctx context.Context, partnershipID uuid.UUID, reason string) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		ids, err := repo.ActiveByReason(ctx, partnershipID, reason)
		if err != nil {
			return err
		}
		for _, id := range ids {
			record, err := repo.Lock(ctx, id)
			if err != nil {
				return err
			}
			if record.State.Status != domain.StatusOpen {
				continue
			}
			if err := s.advance(ctx, repo, record, step{move: domain.Move{Action: domain.ActionSupersede, By: domain.RoleSystem}}); err != nil {
				return fmt.Errorf("supersede dispute %s: %w", record.Number, err)
			}
		}
		return nil
	})
}

func (s *Service) subjectOf(record Record) (Subject, error) {
	subject, found := s.Subjects[record.SubjectType]
	if !found {
		return nil, fmt.Errorf("dispute subject %s: %w", record.SubjectType, kernel.ErrNotFound)
	}
	return subject, nil
}
