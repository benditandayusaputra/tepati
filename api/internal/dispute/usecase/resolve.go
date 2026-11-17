package usecase

import (
	"context"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
)

func (s *Service) awaitTurn(ctx context.Context, repo Repository, record *Record) error {
	now := s.Clock.Now()
	respondBy := now.Add(domain.RespondWindow)
	record.RespondBy = &respondBy
	if err := repo.ScheduleDeadline(ctx, DeadlineRespond, record.ID, respondBy); err != nil {
		return err
	}
	turnSide := record.SideOf(record.State.Turn())
	return repo.Notify(ctx, record.Parties.OrgOf(turnSide), Notice{
		Type: "DISPUTE_TURN", Title: "Sanggahan " + record.Number + " menunggu tanggapan Anda", Link: disputeLink + record.ID.String(), At: now,
	})
}

func (s *Service) escalate(ctx context.Context, repo Repository, record *Record, previous domain.State) error {
	now := s.Clock.Now()
	notice := Notice{Type: "DISPUTE_ESCALATED", Title: "Sanggahan " + record.Number + " butuh penyelesaian", Link: disputeLink + record.ID.String(), At: now}
	if previous.Status == domain.StatusEscalated {
		notice.Type, notice.Title = "DISPUTE_PROPOSAL", "Usulan baru di sanggahan "+record.Number
		proposer := record.SideOf(record.State.LastProposalBy)
		return repo.Notify(ctx, record.Parties.OrgOf(oppositeOf(proposer)), notice)
	}
	record.EscalatedAt, record.RespondBy = &now, nil
	if err := repo.CancelDeadlines(ctx, record.ID, now); err != nil {
		return err
	}
	if err := repo.ScheduleDeadline(ctx, DeadlineEscalation, record.ID, now.Add(domain.EscalationWindow)); err != nil {
		return err
	}
	return s.notifyBoth(ctx, repo, *record, notice)
}

func (s *Service) resolve(ctx context.Context, repo Repository, record *Record) error {
	now := s.Clock.Now()
	record.ResolvedAt, record.RespondBy = &now, nil
	if err := repo.CancelDeadlines(ctx, record.ID, now); err != nil {
		return err
	}
	if err := s.applyOutcome(ctx, repo, *record); err != nil {
		return err
	}
	sealID, err := repo.SealResolution(ctx, *record)
	if err != nil {
		return err
	}
	record.SealID = &sealID
	return s.notifyBoth(ctx, repo, *record, Notice{
		Type: "DISPUTE_RESOLVED", Title: "Sanggahan " + record.Number + " selesai", Link: disputeLink + record.ID.String(), At: now,
	})
}

func (s *Service) applyOutcome(ctx context.Context, repo Repository, record Record) error {
	subject, err := s.subjectOf(record)
	if err != nil {
		return err
	}
	outcome := Outcome{
		DisputeID: record.ID, Number: record.Number, SubjectID: record.SubjectID, Reason: record.Reason,
		ClaimantSide: record.ClaimantSide, Proposal: record.Proposal, At: *record.ResolvedAt,
	}
	if !record.State.IsResolvedWithChange() {
		return subject.Release(ctx, outcome)
	}
	content, err := subject.Apply(ctx, outcome)
	if err != nil || len(content) == 0 {
		return err
	}
	return repo.InsertCorrection(ctx, CorrectionRecord{
		ID: s.IDs.NewID(), DisputeID: record.ID, PartnershipID: record.Parties.PartnershipID, StoreID: record.Parties.StoreID,
		Content: content, At: outcome.At,
	})
}

func (s *Service) notifyBoth(ctx context.Context, repo Repository, record Record, notice Notice) error {
	if err := repo.Notify(ctx, record.Parties.StoreID, notice); err != nil {
		return err
	}
	return repo.Notify(ctx, record.Parties.ConsignorID, notice)
}

func oppositeOf(side string) string {
	if side == SideStore {
		return SideConsignor
	}
	return SideStore
}
