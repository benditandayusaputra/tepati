//go:build testhooks

package testhooks

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
)

const factoryLedgerType = "PARTNERSHIP"

type documentRequest struct {
	OffererUserID uuid.UUID `json:"offerer_user_id"`
	OffererOrgID  uuid.UUID `json:"offerer_org_id"`
	AcceptorOrgID uuid.UUID `json:"acceptor_org_id"`
	PartnershipID uuid.UUID `json:"partnership_id"`
}

var sampleSummary = []string{
	"Toko menjual barang titipan penitip di etalase toko.",
	"Komisi toko 20 persen dari harga jual setiap barang terjual.",
	"Penyelesaian hitung dilakukan setiap hari Sabtu.",
	"Barang tidak laku boleh diambil kembali kapan saja.",
	"Kemitraan dapat diakhiri dengan pemberitahuan tujuh hari.",
}

var sampleSections = []domain.Section{
	{Heading: "Pasal 1 Barang titipan", Paragraphs: []string{"Penitip menitipkan barang dagangan untuk dijual oleh toko."}},
	{Heading: "Pasal 2 Komisi", Paragraphs: []string{"Toko menerima komisi 20 persen dari harga jual setiap barang terjual."}},
}

func (r routes) createDocument(c fiber.Ctx) error {
	var request documentRequest
	if err := decodeBody(c, &request); err != nil {
		return badRequest(c, err)
	}
	acceptor := request.AcceptorOrgID
	id, err := r.deps.Documents.Offer(c.Context(), usecase.OfferInput{
		Actor: usecase.Actor{
			UserID: request.OffererUserID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: "PASSWORD",
			IP: c.IP(), UserAgent: c.Get(fiber.HeaderUserAgent),
		},
		OffererOrgID: request.OffererOrgID, AcceptorOrgID: &acceptor, Kind: domain.KindConsignmentAgreement,
		LedgerType: factoryLedgerType, LedgerID: request.PartnershipID, Title: domain.KindConsignmentAgreement.Label(),
		Summary: sampleSummary, Sections: sampleSections,
	})
	if err != nil {
		return fmt.Errorf("factory document: %w", err)
	}
	return c.JSON(fiber.Map{"id": id.String()})
}
