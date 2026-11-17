package documents

import (
	"context"

	"github.com/google/uuid"

	documentdomain "github.com/benditandayusaputra/tepati/api/internal/document/domain"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
)

const ledgerSession = "JASTIP_SESSION"

type Publisher struct {
	Service *documentusecase.Service
}

func (p Publisher) PublishTerms(ctx context.Context, request usecase.TermsRequest) (uuid.UUID, error) {
	sections := make([]documentdomain.Section, 0, len(request.Sections))
	for _, section := range request.Sections {
		sections = append(sections, documentdomain.Section{Heading: section[0], Paragraphs: []string{section[1]}})
	}
	signer := request.Signer
	return p.Service.Issue(ctx, documentusecase.OfferInput{
		Actor: documentusecase.Actor{
			UserID: signer.UserID, IsVerified: signer.IsVerified, HasFreshStepUp: signer.HasFreshStepUp,
			StepUpMethod: signer.StepUpMethod, IP: signer.IP, UserAgent: signer.UserAgent,
		},
		OffererOrgID: request.OrgID, Kind: documentdomain.KindJastipSessionTerms, LedgerType: ledgerSession, LedgerID: request.SessionID,
		Title: request.Title, Summary: request.Summary, Sections: sections,
	})
}
