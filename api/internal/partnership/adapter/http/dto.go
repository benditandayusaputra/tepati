package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/partnership/usecase"
	proposaldomain "github.com/benditandayusaputra/tepati/api/internal/proposal/domain"
)

type summaryView struct {
	ID            uuid.UUID  `json:"id"`
	Status        string     `json:"status"`
	PartnerName   string     `json:"partner_name"`
	PartnerOrgID  uuid.UUID  `json:"partner_org_id"`
	PartnerImage  *uuid.UUID `json:"partner_image_file_id"`
	ConsignorID   uuid.UUID  `json:"consignor_org_id"`
	StoreID       uuid.UUID  `json:"store_org_id"`
	StoreTimezone string     `json:"store_timezone"`
	StartedAt     time.Time  `json:"started_at"`
	IsShown       bool       `json:"show_on_public"`
	EndingOn      *time.Time `json:"ending_effective_on"`
	StockUnits    int64      `json:"stock_units"`
	UnpaidAmount  int64      `json:"unpaid_amount"`
	CreditBalance int64      `json:"credit_balance"`
	OpenDisputes  int64      `json:"open_disputes"`
}

func summaryViewOf(summary usecase.Summary) summaryView {
	partner := summary.ConsignorID
	if summary.MyOrgID == summary.ConsignorID {
		partner = summary.StoreID
	}
	return summaryView{
		ID: summary.ID, Status: summary.Status, PartnerName: summary.PartnerName(summary.MyOrgID), PartnerOrgID: partner,
		PartnerImage: summary.PartnerImage(summary.MyOrgID),
		ConsignorID:  summary.ConsignorID, StoreID: summary.StoreID, StoreTimezone: summary.StoreZone.String(),
		StartedAt: summary.StartedAt, IsShown: summary.IsShown, EndingOn: summary.EndingOn,
		StockUnits: summary.Balances.StockUnits, UnpaidAmount: summary.Balances.UnpaidAmount,
		CreditBalance: summary.Balances.CreditBalance, OpenDisputes: summary.Balances.OpenDisputes,
	}
}

type lineView struct {
	ProductID      uuid.UUID `json:"product_id"`
	ProductName    string    `json:"product_name"`
	SKU            string    `json:"sku"`
	Unit           string    `json:"unit"`
	PricingModel   string    `json:"pricing_model"`
	ModelLabel     string    `json:"model_label"`
	RetailPrice    int64     `json:"retail_price"`
	ConsignorUnit  int64     `json:"consignor_per_unit"`
	StoreUnit      int64     `json:"store_per_unit"`
	IsDiscontinued bool      `json:"is_discontinued"`
}

type agreementView struct {
	ID              uuid.UUID  `json:"id"`
	Version         int        `json:"version"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	DocumentID      *uuid.UUID `json:"document_id"`
	DocumentNumber  string     `json:"document_number"`
	Schedule        string     `json:"settlement_schedule"`
	Cutoff          *int       `json:"settlement_cutoff_minute"`
	PaymentTermDays int        `json:"payment_term_days"`
	CountRhythm     string     `json:"count_rhythm"`
	StandingLabel   string     `json:"standing_label"`
	CutoffLabel     string     `json:"cutoff_label"`
	FailedFee       int64      `json:"failed_delivery_fee"`
	FailedFeeLabel  string     `json:"failed_delivery_fee_label"`
	Note            string     `json:"note"`
	Lines           []lineView `json:"lines"`
}

func agreementViewOf(version usecase.AgreementVersion) agreementView {
	lines := make([]lineView, 0, len(version.Lines))
	for _, line := range version.Lines {
		unit := proposaldomain.SharesOf(line.Item, 1)
		lines = append(lines, lineView{
			ProductID: line.ProductID, ProductName: line.Item.ProductName, SKU: line.Item.SKU, Unit: line.Item.Unit,
			PricingModel: line.Item.PricingModel, ModelLabel: proposaldomain.ModelLabel(line.Item), RetailPrice: line.Item.RetailPrice,
			ConsignorUnit: unit.Consignor, StoreUnit: unit.Store, IsDiscontinued: line.IsDiscontinued,
		})
	}
	terms := version.Terms
	return agreementView{
		ID: version.ID, Version: version.Version, Status: version.Status, CreatedAt: version.CreatedAt, DocumentID: version.DocumentID,
		DocumentNumber: version.DocumentNumber, Schedule: terms.SettlementSchedule, Cutoff: terms.SettlementCutoff,
		PaymentTermDays: terms.PaymentTermDays,
		CountRhythm:     terms.CountRhythm, StandingLabel: proposaldomain.StandingLabel(terms), CutoffLabel: proposaldomain.CutoffLabel(terms),
		FailedFee: terms.FailedDeliveryFee, FailedFeeLabel: kernel.FormatRupiah(terms.FailedDeliveryFee), Note: terms.Note, Lines: lines,
	}
}

type documentView struct {
	ID          uuid.UUID  `json:"id"`
	Number      string     `json:"number"`
	Kind        string     `json:"kind"`
	Status      string     `json:"status"`
	EffectiveAt *time.Time `json:"effective_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type blockerView struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

type detailView struct {
	summaryView
	MyType     string          `json:"my_type"`
	Agreements []agreementView `json:"agreements"`
	Documents  []documentView  `json:"documents"`
	Blockers   []blockerView   `json:"blockers"`
}

func detailViewOf(detail usecase.Detail) detailView {
	agreements := make([]agreementView, 0, len(detail.Agreements))
	for _, version := range detail.Agreements {
		agreements = append(agreements, agreementViewOf(version))
	}
	documents := make([]documentView, 0, len(detail.Documents))
	for _, document := range detail.Documents {
		documents = append(documents, documentView(document))
	}
	blockers := make([]blockerView, 0, len(detail.Blockers))
	for _, blocker := range detail.Blockers {
		blockers = append(blockers, blockerView(blocker))
	}
	view := detailView{MyType: detail.MyType, Agreements: agreements, Documents: documents, Blockers: blockers}
	if detail.StoreZone != nil {
		view.summaryView = summaryViewOf(detail.Summary)
	}
	return view
}
