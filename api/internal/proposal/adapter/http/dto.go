package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
	"github.com/benditandayusaputra/tepati/api/internal/proposal/usecase"
)

type windowJSON struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type termsJSON struct {
	SettlementSchedule  string      `json:"settlement_schedule"`
	SettlementCutoff    *int        `json:"settlement_cutoff_minute"`
	PaymentTermDays     int         `json:"payment_term_days"`
	CountRhythm         string      `json:"count_rhythm"`
	StandingWeekdays    []int       `json:"standing_weekdays"`
	StandingWindow      *windowJSON `json:"standing_window"`
	NoticeCutoffDays    int         `json:"notice_cutoff_days"`
	NoticeCutoffMinutes int         `json:"notice_cutoff_minutes"`
	FailedDeliveryFee   int64       `json:"failed_delivery_fee"`
	Note                string      `json:"note"`
}

func (t termsJSON) terms() domain.Terms {
	terms := domain.Terms{
		SettlementSchedule: t.SettlementSchedule, SettlementCutoff: t.SettlementCutoff, PaymentTermDays: t.PaymentTermDays, CountRhythm: t.CountRhythm,
		StandingWeekdays: t.StandingWeekdays, NoticeCutoffDays: t.NoticeCutoffDays, NoticeCutoffMinutes: t.NoticeCutoffMinutes,
		FailedDeliveryFee: t.FailedDeliveryFee, Note: t.Note,
	}
	if terms.StandingWeekdays == nil {
		terms.StandingWeekdays = []int{}
	}
	if t.StandingWindow != nil {
		terms.StandingWindow = &domain.Window{Start: t.StandingWindow.Start, End: t.StandingWindow.End}
	}
	return terms
}

func termsJSONOf(terms domain.Terms) termsJSON {
	view := termsJSON{
		SettlementSchedule: terms.SettlementSchedule, SettlementCutoff: terms.SettlementCutoff, PaymentTermDays: terms.PaymentTermDays, CountRhythm: terms.CountRhythm,
		StandingWeekdays: terms.StandingWeekdays, NoticeCutoffDays: terms.NoticeCutoffDays, NoticeCutoffMinutes: terms.NoticeCutoffMinutes,
		FailedDeliveryFee: terms.FailedDeliveryFee, Note: terms.Note,
	}
	if terms.StandingWindow != nil {
		view.StandingWindow = &windowJSON{Start: terms.StandingWindow.Start, End: terms.StandingWindow.End}
	}
	return view
}

type itemJSON struct {
	ProductID     uuid.UUID `json:"product_id"`
	PricingModel  string    `json:"pricing_model"`
	RetailPrice   int64     `json:"retail_price"`
	DepositPrice  *int64    `json:"deposit_price"`
	CommissionBPS *int      `json:"commission_bps"`
}

type offerRequest struct {
	Terms   termsJSON  `json:"terms"`
	Items   []itemJSON `json:"items"`
	Message string     `json:"message"`
}

func (r offerRequest) input() usecase.OfferInput {
	items := make([]usecase.ItemInput, 0, len(r.Items))
	for _, item := range r.Items {
		items = append(items, usecase.ItemInput(item))
	}
	return usecase.OfferInput{Terms: r.Terms.terms(), Items: items, Message: r.Message}
}

type submitRequest struct {
	TargetOrgID uuid.UUID    `json:"target_org_id"`
	Kind        string       `json:"kind"`
	Offer       offerRequest `json:"offer"`
}

type summaryView struct {
	ID          uuid.UUID `json:"id"`
	Number      string    `json:"number"`
	Kind        string    `json:"kind"`
	Status      string    `json:"status"`
	OtherName   string    `json:"other_name"`
	IsMyTurn    bool      `json:"is_my_turn"`
	IsIncoming  bool      `json:"is_incoming"`
	RevisionNo  int       `json:"revision_no"`
	ExpiresAt   time.Time `json:"expires_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ConsignorID uuid.UUID `json:"consignor_org_id"`
	StoreID     uuid.UUID `json:"store_org_id"`
}

func summaryViewOf(summary usecase.Summary) summaryView {
	return summaryView{
		ID: summary.ID, Number: summary.Number, Kind: summary.Kind, Status: summary.Status, OtherName: summary.OtherName,
		IsMyTurn: summary.IsMyTurn, RevisionNo: summary.RevisionNo, ExpiresAt: summary.ExpiresAt, UpdatedAt: summary.UpdatedAt,
		IsIncoming:  summary.IsIncoming,
		ConsignorID: summary.ConsignorID, StoreID: summary.StoreID,
	}
}

type clauseView struct {
	Heading    string   `json:"heading"`
	Paragraphs []string `json:"paragraphs"`
}

type textView struct {
	Summary []string     `json:"summary"`
	Clauses []clauseView `json:"clauses"`
}

func textViewOf(text domain.AgreementText) textView {
	clauses := make([]clauseView, 0, len(text.Clauses))
	for _, clause := range text.Clauses {
		clauses = append(clauses, clauseView(clause))
	}
	summary := text.Summary
	if summary == nil {
		summary = []string{}
	}
	return textView{Summary: summary, Clauses: clauses}
}

type itemView struct {
	ProductID     string   `json:"product_id"`
	ProductName   string   `json:"product_name"`
	SKU           string   `json:"sku"`
	Unit          string   `json:"unit"`
	PricingModel  string   `json:"pricing_model"`
	ModelLabel    string   `json:"model_label"`
	RetailPrice   int64    `json:"retail_price"`
	DepositPrice  *int64   `json:"deposit_price"`
	CommissionBPS *int     `json:"commission_bps"`
	ConsignorUnit int64    `json:"consignor_per_unit"`
	StoreUnit     int64    `json:"store_per_unit"`
	ChangedFields []string `json:"changed_fields"`
	IsNew         bool     `json:"is_new"`
}

type revisionView struct {
	No              int        `json:"no"`
	AuthorOrgID     uuid.UUID  `json:"author_org_id"`
	AuthorName      string     `json:"author_name"`
	Terms           termsJSON  `json:"terms"`
	Message         string     `json:"message"`
	OfferDocumentID uuid.UUID  `json:"offer_document_id"`
	CreatedAt       time.Time  `json:"created_at"`
	ChangedTerms    []string   `json:"changed_terms"`
	Items           []itemView `json:"items"`
}

type detailView struct {
	summaryView
	MySide         string         `json:"my_side"`
	DecisionReason string         `json:"decision_reason"`
	PartnershipID  *uuid.UUID     `json:"partnership_id"`
	Revisions      []revisionView `json:"revisions"`
	Text           textView       `json:"text"`
}

func detailViewOf(detail usecase.Detail) detailView {
	revisions := make([]revisionView, 0, len(detail.Revisions))
	for _, revision := range detail.Revisions {
		revisions = append(revisions, revisionViewOf(revision))
	}
	return detailView{
		summaryView: summaryViewOf(detail.Summary), MySide: detail.MySide, DecisionReason: detail.DecisionReason,
		PartnershipID: detail.PartnershipID, Revisions: revisions, Text: textViewOf(detail.Text),
	}
}

func revisionViewOf(revision usecase.RevisionView) revisionView {
	items := make([]itemView, 0, len(revision.Items))
	for _, record := range revision.Items {
		items = append(items, itemViewOf(record.Item, revision.ChangedItems))
	}
	return revisionView{
		No: revision.No, AuthorOrgID: revision.AuthorOrgID, AuthorName: revision.AuthorIdentity.OrgName,
		Terms: termsJSONOf(revision.Terms), Message: revision.Message, OfferDocumentID: revision.OfferDocumentID,
		CreatedAt: revision.CreatedAt, ChangedTerms: revision.ChangedTerms, Items: items,
	}
}

func itemViewOf(item domain.Item, changes []domain.ItemChange) itemView {
	unit := domain.SharesOf(item, 1)
	view := itemView{
		ProductID: item.ProductKey, ProductName: item.ProductName, SKU: item.SKU, Unit: item.Unit,
		PricingModel: item.PricingModel, ModelLabel: domain.ModelLabel(item), RetailPrice: item.RetailPrice,
		DepositPrice: item.DepositPrice, CommissionBPS: item.CommissionBPS, ConsignorUnit: unit.Consignor, StoreUnit: unit.Store,
		ChangedFields: []string{},
	}
	for _, change := range changes {
		if change.ProductKey == item.ProductKey {
			view.ChangedFields, view.IsNew = change.Fields, change.IsNew
		}
	}
	return view
}
