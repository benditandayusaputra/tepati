package documents

import (
	"context"

	"github.com/google/uuid"

	documentdomain "github.com/benditandayusaputra/tepati/api/internal/document/domain"
	documentusecase "github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

const ledgerPartnership = "PARTNERSHIP"

type Signer struct {
	Service *documentusecase.Service
}

func actorOf(actor usecase.Actor) documentusecase.Actor {
	return documentusecase.Actor{
		UserID: actor.UserID, IsVerified: actor.IsVerified, HasFreshStepUp: actor.HasFreshStepUp,
		StepUpMethod: actor.StepUpMethod, IP: actor.IP, UserAgent: actor.UserAgent,
	}
}

func (s Signer) Offer(ctx context.Context, offer usecase.AgreementOffer) (uuid.UUID, error) {
	kind := documentdomain.Kind(offer.Kind)
	sections := make([]documentdomain.Section, 0, len(offer.Text.Clauses))
	for _, clause := range offer.Text.Clauses {
		sections = append(sections, documentdomain.Section{Heading: clause.Heading, Paragraphs: clause.Paragraphs})
	}
	acceptor := offer.AcceptorOrgID
	return s.Service.Offer(ctx, documentusecase.OfferInput{
		Actor: actorOf(offer.Actor), OffererOrgID: offer.OffererOrgID, AcceptorOrgID: &acceptor, Kind: kind,
		LedgerType: ledgerPartnership, LedgerID: offer.LedgerID, Title: kind.Label(), Summary: offer.Text.Summary, Sections: sections,
	})
}

func (s Signer) Accept(ctx context.Context, actor usecase.Actor, documentID uuid.UUID) error {
	return s.Service.Accept(ctx, actorOf(actor), documentID, true)
}

func (s Signer) Void(ctx context.Context, documentID uuid.UUID) error {
	return s.Service.Void(ctx, documentID)
}
