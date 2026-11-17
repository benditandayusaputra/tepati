package documents

import (
	"context"

	"github.com/google/uuid"

	documentdomain "github.com/benditandayusaputra/tepati/api/internal/document/domain"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const ledgerType = "LEDGER"

type Publisher struct {
	Service *documentusecase.Service
}

func (p Publisher) Publish(ctx context.Context, request usecase.StatementRequest) (uuid.UUID, error) {
	sections := make([]documentdomain.Section, 0, len(request.Sections))
	for _, section := range request.Sections {
		sections = append(sections, documentdomain.Section{Heading: section.Heading, Paragraphs: section.Lines})
	}
	signer := request.Signer
	return p.Service.Issue(ctx, documentusecase.OfferInput{
		Actor: documentusecase.Actor{
			UserID: signer.UserID, IsVerified: signer.IsVerified, HasFreshStepUp: signer.HasFreshStepUp,
			StepUpMethod: signer.StepUpMethod, IP: signer.IP, UserAgent: signer.UserAgent,
		},
		OffererOrgID: request.OrgID, Kind: documentdomain.KindFinancialStatement, LedgerType: ledgerType, LedgerID: request.OrgID,
		Title: request.Title, Summary: request.Summary, Sections: sections,
	})
}
