package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/adapter/store/proposaldb"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

func (r repository) InsertProposal(ctx context.Context, proposal usecase.ProposalRecord) error {
	err := r.queries.InsertProposal(ctx, proposaldb.InsertProposalParams{
		ID: proposal.ID, Number: proposal.Number, Kind: proposal.Kind, ConsignorOrgID: proposal.ConsignorID,
		StoreOrgID: proposal.StoreID, FromOrgID: proposal.FromOrgID, AwaitingOrgID: proposal.AwaitingOrgID,
		PartnershipID: proposal.PartnershipID, LedgerID: proposal.LedgerID, ExpiresAt: proposal.ExpiresAt, CreatedAt: proposal.UpdatedAt,
	})
	if database.IsUniqueViolation(err, openProposalIndex) {
		return domain.ErrAlreadyOpen
	}
	if err != nil {
		return fmt.Errorf("insert proposal: %w", err)
	}
	return nil
}

type identityJSON struct {
	OrgName   string `json:"org_name"`
	Address   string `json:"address"`
	OwnerName string `json:"owner_name"`
	Email     string `json:"email"`
	WhatsApp  string `json:"whatsapp"`
}

func (r repository) InsertRevision(ctx context.Context, revision usecase.RevisionRecord) error {
	params, err := revisionParams(revision)
	if err != nil {
		return err
	}
	if err := r.queries.InsertRevision(ctx, params); err != nil {
		return fmt.Errorf("insert revision: %w", err)
	}
	for _, item := range revision.Items {
		bps, err := database.OptionalInt32(item.Item.CommissionBPS)
		if err != nil {
			return err
		}
		err = r.queries.InsertProposalItem(ctx, proposaldb.InsertProposalItemParams{
			ID: r.ids.NewID(), RevisionID: revision.ID, ProductID: item.ProductID, PricingModel: item.Item.PricingModel,
			RetailPrice: item.Item.RetailPrice, DepositPrice: item.Item.DepositPrice, CommissionBps: bps,
		})
		if err != nil {
			return fmt.Errorf("insert proposal item: %w", err)
		}
	}
	return nil
}

func revisionParams(revision usecase.RevisionRecord) (proposaldb.InsertRevisionParams, error) {
	terms, err := termColumnsOf(revision.Terms)
	if err != nil {
		return proposaldb.InsertRevisionParams{}, err
	}
	author, err := json.Marshal(identityJSON(revision.AuthorIdentity))
	if err != nil {
		return proposaldb.InsertRevisionParams{}, fmt.Errorf("encode author identity: %w", err)
	}
	target, err := json.Marshal(identityJSON(revision.TargetIdentity))
	if err != nil {
		return proposaldb.InsertRevisionParams{}, fmt.Errorf("encode target identity: %w", err)
	}
	number, err := database.Int32(revision.No)
	if err != nil {
		return proposaldb.InsertRevisionParams{}, err
	}
	return proposaldb.InsertRevisionParams{
		ID: revision.ID, ProposalID: revision.ProposalID, RevisionNo: number, AuthorOrgID: revision.AuthorOrgID,
		AuthorUserID: revision.AuthorUserID, SettlementSchedule: terms.schedule, SettlementCutoffMinute: terms.cutoff,
		PaymentTermDays: terms.paymentTerm,
		CountRhythm:     terms.rhythm, StandingWeekdays: terms.weekdays, StandingWindowStart: terms.windowStart,
		StandingWindowEnd: terms.windowEnd, NoticeCutoffDays: terms.cutoffDays, NoticeCutoffTime: terms.cutoffMinutes,
		FailedDeliveryFee: terms.failedFee, Note: terms.note, Message: revision.Message, AuthorIdentity: author,
		TargetIdentity: target, OfferDocumentID: revision.OfferDocumentID, CreatedAt: revision.CreatedAt,
	}, nil
}

func (r repository) LockProposal(ctx context.Context, id uuid.UUID) (usecase.ProposalRecord, error) {
	row, err := r.queries.LockProposal(ctx, id)
	if err != nil {
		return usecase.ProposalRecord{}, notFoundOr(err, "lock proposal")
	}
	return proposalOf(row), nil
}

func proposalOf(row proposaldb.Proposal) usecase.ProposalRecord {
	return usecase.ProposalRecord{
		ID: row.ID, Number: row.Number, Kind: row.Kind, ConsignorID: row.ConsignorOrgID, StoreID: row.StoreOrgID,
		FromOrgID: row.FromOrgID, AwaitingOrgID: row.AwaitingOrgID, PartnershipID: row.PartnershipID, LedgerID: row.LedgerID,
		Status: row.Status, RevisionNo: int(row.CurrentRevisionNo), ExpiresAt: row.ExpiresAt, DecisionReason: row.DecisionReason,
		DecidedAt: row.DecidedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (r repository) UpdateTurn(ctx context.Context, proposal usecase.ProposalRecord) error {
	number, err := database.Int32(proposal.RevisionNo)
	if err != nil {
		return err
	}
	err = r.queries.UpdateProposalTurn(ctx, proposaldb.UpdateProposalTurnParams{
		FromOrgID: proposal.FromOrgID, AwaitingOrgID: proposal.AwaitingOrgID, CurrentRevisionNo: number,
		ExpiresAt: proposal.ExpiresAt, UpdatedAt: proposal.UpdatedAt, ID: proposal.ID,
	})
	if err != nil {
		return fmt.Errorf("update proposal turn: %w", err)
	}
	return nil
}

func (r repository) Decide(ctx context.Context, decision usecase.Decision) error {
	err := r.queries.DecideProposal(ctx, proposaldb.DecideProposalParams{
		Status: decision.Status, DecisionReason: decision.Reason, DecidedAt: &decision.At,
		PartnershipID: decision.PartnershipID, ID: decision.ProposalID,
	})
	if err != nil {
		return fmt.Errorf("decide proposal: %w", err)
	}
	return nil
}

func (r repository) Proposal(ctx context.Context, id, orgID uuid.UUID) (usecase.ProposalRecord, error) {
	row, err := r.queries.GetProposal(ctx, proposaldb.GetProposalParams{ID: id, OrgID: orgID})
	if err != nil {
		return usecase.ProposalRecord{}, notFoundOr(err, "get proposal")
	}
	proposal := proposalOf(proposaldb.Proposal{
		ID: row.ID, Number: row.Number, Kind: row.Kind, ConsignorOrgID: row.ConsignorOrgID, StoreOrgID: row.StoreOrgID,
		FromOrgID: row.FromOrgID, AwaitingOrgID: row.AwaitingOrgID, PartnershipID: row.PartnershipID, LedgerID: row.LedgerID,
		Status: row.Status, CurrentRevisionNo: row.CurrentRevisionNo, ExpiresAt: row.ExpiresAt, DecisionReason: row.DecisionReason,
		DecidedAt: row.DecidedAt, UpdatedAt: row.UpdatedAt,
	})
	proposal.ConsignorName, proposal.StoreName = row.ConsignorName, row.StoreName
	return proposal, nil
}

func (r repository) ProposalsOf(ctx context.Context, orgID uuid.UUID) ([]usecase.ProposalRecord, error) {
	rows, err := r.queries.ListProposalsForOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("list proposals: %w", err)
	}
	proposals := make([]usecase.ProposalRecord, 0, len(rows))
	for _, row := range rows {
		proposals = append(proposals, usecase.ProposalRecord{
			ID: row.ID, Number: row.Number, Kind: row.Kind, Status: row.Status, ConsignorID: row.ConsignorOrgID,
			StoreID: row.StoreOrgID, AwaitingOrgID: row.AwaitingOrgID, ExpiresAt: row.ExpiresAt,
			RevisionNo: int(row.CurrentRevisionNo), UpdatedAt: row.UpdatedAt, ConsignorName: row.ConsignorName, StoreName: row.StoreName,
			InitiatorOrgID: row.InitiatorOrgID,
		})
	}
	return proposals, nil
}

func (r repository) Revisions(ctx context.Context, proposalID uuid.UUID) ([]usecase.RevisionRecord, error) {
	rows, err := r.queries.ListRevisions(ctx, proposalID)
	if err != nil {
		return nil, fmt.Errorf("list revisions: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	items, err := r.queries.ListRevisionItems(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list revision items: %w", err)
	}
	revisions := make([]usecase.RevisionRecord, 0, len(rows))
	for _, row := range rows {
		revision, err := revisionOf(row)
		if err != nil {
			return nil, err
		}
		revision.Items = itemsOf(items, row.ID)
		revisions = append(revisions, revision)
	}
	return revisions, nil
}

func revisionOf(row proposaldb.ProposalRevision) (usecase.RevisionRecord, error) {
	var author, target identityJSON
	if err := json.Unmarshal(row.AuthorIdentity, &author); err != nil {
		return usecase.RevisionRecord{}, fmt.Errorf("decode author identity: %w", err)
	}
	if err := json.Unmarshal(row.TargetIdentity, &target); err != nil {
		return usecase.RevisionRecord{}, fmt.Errorf("decode target identity: %w", err)
	}
	return usecase.RevisionRecord{
		ID: row.ID, ProposalID: row.ProposalID, No: int(row.RevisionNo), AuthorOrgID: row.AuthorOrgID, AuthorUserID: row.AuthorUserID,
		Terms: termsOf(termColumns{
			schedule: row.SettlementSchedule, cutoff: row.SettlementCutoffMinute, paymentTerm: row.PaymentTermDays, rhythm: row.CountRhythm, weekdays: row.StandingWeekdays,
			windowStart: row.StandingWindowStart, windowEnd: row.StandingWindowEnd, cutoffDays: row.NoticeCutoffDays,
			cutoffMinutes: row.NoticeCutoffTime, failedFee: row.FailedDeliveryFee, note: row.Note,
		}),
		Message: row.Message, AuthorIdentity: usecase.Identity(author), TargetIdentity: usecase.Identity(target),
		OfferDocumentID: row.OfferDocumentID, CreatedAt: row.CreatedAt,
	}, nil
}

func itemsOf(rows []proposaldb.ListRevisionItemsRow, revisionID uuid.UUID) []usecase.ItemRecord {
	items := []usecase.ItemRecord{}
	for _, row := range rows {
		if row.RevisionID != revisionID {
			continue
		}
		items = append(items, usecase.ItemRecord{ProductID: row.ProductID, Item: domain.Item{
			ProductKey: row.ProductID.String(), ProductName: row.ProductName, SKU: row.Sku, Unit: row.Unit,
			ShelfLifeDays: database.OptionalInt(row.ShelfLifeDays), PricingModel: row.PricingModel, RetailPrice: row.RetailPrice,
			DepositPrice: row.DepositPrice, CommissionBPS: database.OptionalInt(row.CommissionBps),
		}})
	}
	return items
}
