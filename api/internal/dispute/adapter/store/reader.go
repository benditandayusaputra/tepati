package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/dispute/adapter/store/disputedb"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/domain"
	"github.com/benditandayusaputra/tepati/api/internal/dispute/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
)

func (r repository) Get(ctx context.Context, disputeID, orgID uuid.UUID) (usecase.Record, error) {
	row, err := r.queries.GetDispute(ctx, disputedb.GetDisputeParams{ID: disputeID, OrgID: orgID})
	if err != nil {
		return usecase.Record{}, notFoundOr(err, "get dispute")
	}
	parties, err := partiesOf(row.Dispute.PartnershipID, partyRow{
		storeID: row.StoreOrgID, consignorID: row.ConsignorOrgID, storeName: row.StoreName, consignorName: row.ConsignorName, zone: row.StoreTimezone,
	})
	if err != nil {
		return usecase.Record{}, err
	}
	return recordOf(row.Dispute, parties, row.SealCode)
}

func (r repository) Rounds(ctx context.Context, disputeID uuid.UUID) ([]usecase.Round, error) {
	rows, err := r.queries.ListRounds(ctx, disputeID)
	if err != nil {
		return nil, fmt.Errorf("list dispute rounds: %w", err)
	}
	rounds := make([]usecase.Round, 0, len(rows))
	for _, row := range rows {
		proposal := map[string]int64{}
		if err := json.Unmarshal(row.Proposal, &proposal); err != nil {
			return nil, fmt.Errorf("decode round proposal: %w", err)
		}
		round := usecase.Round{
			ID: row.ID, DisputeID: row.DisputeID, Seq: int(row.Seq), Action: domain.Action(row.Action), Proposal: proposal,
			Note: row.Note, EvidenceFileIDs: row.EvidenceFileIds, ByUser: row.ByUser, At: row.CreatedAt,
		}
		if row.Side != nil {
			round.Side = *row.Side
		}
		rounds = append(rounds, round)
	}
	return rounds, nil
}

func (r repository) CorrectionOf(ctx context.Context, disputeID uuid.UUID) (*usecase.CorrectionRecord, error) {
	row, err := r.queries.GetCorrection(ctx, disputeID)
	if database.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get correction: %w", err)
	}
	content := map[string]any{}
	if err := json.Unmarshal(row.Content, &content); err != nil {
		return nil, fmt.Errorf("decode correction: %w", err)
	}
	return &usecase.CorrectionRecord{
		ID: row.ID, Number: row.Number, DisputeID: row.DisputeID, PartnershipID: row.PartnershipID, StoreID: row.StoreOrgID,
		Content: content, SealCode: row.SealCode, At: row.CreatedAt,
	}, nil
}

func (r repository) List(ctx context.Context, query usecase.DisputeQuery) ([]usecase.Record, error) {
	afterAt, afterID := database.AfterOf(query.After)
	rows, err := r.queries.ListDisputes(ctx, disputedb.ListDisputesParams{
		OrgID: query.OrgID, PartnershipID: query.PartnershipID, SubjectID: query.SubjectID, Statuses: query.Statuses, Query: query.Text,
		FromDate: query.FromDate, ToDate: query.ToDate, AfterAt: afterAt, AfterID: afterID, RowLimit: kernel.ListFetchLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("list disputes: %w", err)
	}
	records := make([]usecase.Record, 0, len(rows))
	for _, row := range rows {
		parties, err := partiesOf(row.Dispute.PartnershipID, partyRow{
			storeID: row.StoreOrgID, consignorID: row.ConsignorOrgID, storeName: row.StoreName, consignorName: row.ConsignorName, zone: row.StoreTimezone,
		})
		if err != nil {
			return nil, err
		}
		record, err := recordOf(row.Dispute, parties, row.SealCode)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}
