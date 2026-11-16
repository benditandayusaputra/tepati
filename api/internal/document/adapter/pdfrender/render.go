package pdfrender

import (
	"github.com/benditandayusaputra/tepati/api/internal/document/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/pdf"
)

type Renderer struct{}

func (Renderer) Render(input usecase.RenderInput) ([]byte, error) {
	return pdf.Render(pdf.Document{
		Title: input.Title, Number: input.Number, VerifyCode: input.VerifyCode, CheckURL: input.CheckURL,
		EffectiveAt: input.EffectiveAt, Summary: input.Summary, Parties: input.Parties, Sections: sections(input),
		Signatures: signatures(input), OfferHash: input.OfferHash, AcceptanceHash: input.AcceptanceHash,
		DocumentHash: input.DocumentHash, Notice: input.Notice,
	})
}

func sections(input usecase.RenderInput) []pdf.Section {
	converted := make([]pdf.Section, 0, len(input.Sections))
	for _, section := range input.Sections {
		converted = append(converted, pdf.Section{Heading: section.Heading, Paragraphs: section.Paragraphs})
	}
	return converted
}

func signatures(input usecase.RenderInput) []pdf.Signature {
	converted := make([]pdf.Signature, 0, len(input.Signatures))
	for _, signature := range input.Signatures {
		converted = append(converted, pdf.Signature(signature))
	}
	return converted
}
