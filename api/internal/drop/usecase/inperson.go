package usecase

import (
	"context"
	"sort"

	"github.com/benditandayusaputra/tepati/api/internal/drop/domain"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	payloadVersion = 1
	payloadDrop    = "DROP"
	codeLength     = 8
)

type inPersonRecord struct {
	scope scope
	drop  DropRecord
	input StoreRecordInput
}

func (s *Service) confirmInPerson(ctx context.Context, repo Repository, record inPersonRecord) error {
	if len(record.input.InPersonCode) != codeLength {
		return kernel.Invalid("in_person_code", "IN_PERSON_CODE_FORMAT")
	}
	now := s.Clock.Now()
	approver, err := s.InPerson.ApproverOf(ctx, InPersonCheck{
		OrgID: record.scope.partnership.ConsignorID, Payload: dropPayload(record), Code: record.input.InPersonCode,
		RecordedAt: kernel.InPersonRecordedAt(record.drop.OccurredAt, now),
	})
	if err != nil {
		return err
	}
	if approver == nil {
		return s.rejectCode(ctx, repo, record)
	}
	return s.confirm(ctx, repo, record.drop, confirmation{
		method: domain.ConfirmInPerson, byUser: approver, byOrg: record.scope.partnership.ConsignorID,
	})
}

func (s *Service) rejectCode(ctx context.Context, repo Repository, record inPersonRecord) error {
	title := "Kode Konfirmasi Langsung untuk Titipan " + record.drop.Number + " tidak cocok. Titipan menunggu persetujuan biasa."
	notice := s.notice(record.drop, "IN_PERSON_CODE_INVALID", title)
	if err := repo.Notify(ctx, record.scope.partnership.StoreID, notice); err != nil {
		return err
	}
	return repo.Notify(ctx, record.scope.partnership.ConsignorID, notice)
}

func dropPayload(record inPersonRecord) map[string]any {
	lines := make([]LineInput, len(record.input.Lines))
	copy(lines, record.input.Lines)
	sort.Slice(lines, func(i, j int) bool { return lines[i].ProductID.String() < lines[j].ProductID.String() })
	encoded := make([]any, 0, len(lines))
	for _, line := range lines {
		encoded = append(encoded, map[string]any{"product_id": line.ProductID.String(), "qty": line.Qty})
	}
	return map[string]any{
		"v": payloadVersion, "type": payloadDrop, "client_id": record.input.IdempotencyKey,
		"partnership_id": record.scope.partnership.ID.String(), "lines": encoded,
	}
}
