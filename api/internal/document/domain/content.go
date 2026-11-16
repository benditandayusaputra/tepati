package domain

import (
	"strings"
	"time"
)

const TemplateVersion = 1

var forbiddenClauses = []string{
	"tidak dapat dikembalikan dengan alasan apa pun",
	"tidak bertanggung jawab atas kerusakan",
	"barang yang sudah dibeli tidak dapat dikembalikan",
	"dp tidak dapat dikembalikan",
}

type Party struct {
	Role      string
	OrgName   string
	Address   string
	OwnerName string
	Email     string
	WhatsApp  string
}

type Section struct {
	Heading    string
	Paragraphs []string
}

type OfferContent struct {
	Kind        Kind
	Number      string
	Title       string
	IssuedAt    time.Time
	DisplayZone string
	Offerer     Party
	Acceptor    *Party
	Summary     []string
	Sections    []Section
}

func ValidateOfferContent(content OfferContent) error {
	fields := []FieldError{}
	if len(content.Summary) < minSummaryPoints || len(content.Summary) > maxSummaryPoints {
		fields = append(fields, FieldError{"summary", "SUMMARY_POINTS"})
	}
	if len(content.Sections) == 0 || strings.TrimSpace(content.Title) == "" {
		fields = append(fields, FieldError{"sections", "REQUIRED"})
	}
	if len(fields) > 0 {
		return ValidationError{Fields: fields}
	}
	if containsForbiddenClause(content) {
		return ErrForbiddenClause
	}
	return nil
}

func containsForbiddenClause(content OfferContent) bool {
	texts := append([]string{}, content.Summary...)
	for _, section := range content.Sections {
		texts = append(texts, section.Paragraphs...)
	}
	for _, text := range texts {
		lower := strings.ToLower(text)
		for _, clause := range forbiddenClauses {
			if strings.Contains(lower, clause) {
				return true
			}
		}
	}
	return false
}

func (c OfferContent) Canonical() map[string]any {
	content := map[string]any{
		"kind": string(c.Kind), "number": c.Number, "title": c.Title,
		"template":  map[string]any{"code": string(c.Kind), "version": TemplateVersion},
		"issued_at": c.IssuedAt.UTC().Format(time.RFC3339), "display_zone": c.DisplayZone,
		"offerer": c.Offerer.canonical(), "summary": toAny(c.Summary), "sections": sectionsCanonical(c.Sections),
	}
	if c.Acceptor != nil {
		content["acceptor"] = c.Acceptor.canonical()
	}
	return content
}

func (p Party) canonical() map[string]any {
	return map[string]any{
		"role": p.Role, "org_name": p.OrgName, "address": p.Address, "owner_name": p.OwnerName,
		"email": p.Email, "whatsapp": p.WhatsApp,
	}
}

func sectionsCanonical(sections []Section) []any {
	items := make([]any, 0, len(sections))
	for _, section := range sections {
		items = append(items, map[string]any{"heading": section.Heading, "paragraphs": toAny(section.Paragraphs)})
	}
	return items
}

func toAny(texts []string) []any {
	items := make([]any, 0, len(texts))
	for _, text := range texts {
		items = append(items, text)
	}
	return items
}

type Acceptance struct {
	OfferHashHex string
	Acceptor     Party
	Statement    string
	AcceptedAt   time.Time
}

func (a Acceptance) Canonical() map[string]any {
	return map[string]any{
		"offer_hash": a.OfferHashHex, "acceptor": a.Acceptor.canonical(), "statement": a.Statement,
		"accepted_at": a.AcceptedAt.UTC().Format(time.RFC3339),
	}
}

var partyRoles = map[string]string{"STORE": "Toko", "CONSIGNOR": "Penitip", "JASTIPER": "Jastiper"}

func PartyRoleOf(organizationType string) string {
	return partyRoles[organizationType]
}
