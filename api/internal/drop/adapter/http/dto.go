package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/drop/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const dateLayout = "2006-01-02"

type lineRequest struct {
	ProductID  uuid.UUID `json:"product_id"`
	Qty        int       `json:"qty"`
	ExpiryDate string    `json:"expiry_date"`
}

func linesOf(requests []lineRequest) ([]usecase.LineInput, error) {
	lines := make([]usecase.LineInput, 0, len(requests))
	for _, request := range requests {
		line := usecase.LineInput{ProductID: request.ProductID, Qty: request.Qty}
		if request.ExpiryDate != "" {
			expiry, err := time.Parse(dateLayout, request.ExpiryDate)
			if err != nil {
				return nil, kernel.Invalid("expiry_date", "REQUIRED")
			}
			line.ExpiresOn = &expiry
		}
		lines = append(lines, line)
	}
	return lines, nil
}

type recordRequest struct {
	PartnershipID  uuid.UUID     `json:"partnership_id"`
	OccurredAt     *time.Time    `json:"occurred_at"`
	Lines          []lineRequest `json:"lines"`
	PhotoFileIDs   []uuid.UUID   `json:"photo_file_ids"`
	IdempotencyKey string        `json:"idempotency_key"`
	InPersonCode   string        `json:"in_person_code"`
}

func (r recordRequest) input() (usecase.StoreRecordInput, error) {
	lines, err := linesOf(r.Lines)
	return usecase.StoreRecordInput{
		PartnershipID: r.PartnershipID, OccurredAt: r.OccurredAt, Lines: lines, PhotoFileIDs: r.PhotoFileIDs, IdempotencyKey: r.IdempotencyKey,
		InPersonCode: r.InPersonCode,
	}, err
}

type courierRequest struct {
	Name    string `json:"name"`
	Service string `json:"service"`
	Ref     string `json:"ref"`
}

type waybillRequest struct {
	PartnershipID  uuid.UUID      `json:"partnership_id"`
	Lines          []lineRequest  `json:"lines"`
	DeliveryMethod string         `json:"delivery_method"`
	Courier        courierRequest `json:"courier"`
	PhotoFileIDs   []uuid.UUID    `json:"photo_file_ids"`
	IdempotencyKey string         `json:"idempotency_key"`
}

func (r waybillRequest) input() (usecase.WaybillInput, error) {
	lines, err := linesOf(r.Lines)
	return usecase.WaybillInput{
		PartnershipID: r.PartnershipID, Lines: lines, DeliveryMethod: r.DeliveryMethod, Courier: usecase.Courier(r.Courier),
		PhotoFileIDs: r.PhotoFileIDs, IdempotencyKey: r.IdempotencyKey,
	}, err
}

type summaryView struct {
	ID             uuid.UUID `json:"id"`
	Number         string    `json:"number"`
	Status         string    `json:"status"`
	RecorderSide   string    `json:"recorder_side"`
	OccurredAt     time.Time `json:"occurred_at"`
	PartnershipID  uuid.UUID `json:"partnership_id"`
	PartnerName    string    `json:"partner_name"`
	DeliveryMethod string    `json:"delivery_method"`
	QtyDeclared    int       `json:"qty_declared"`
}

func summaryViewOf(drop usecase.DropRecord, orgID uuid.UUID) summaryView {
	partner := drop.ConsignorName
	if orgID == drop.ConsignorID {
		partner = drop.StoreName
	}
	return summaryView{
		ID: drop.ID, Number: drop.Number, Status: drop.Status, RecorderSide: drop.RecorderSide, OccurredAt: drop.OccurredAt,
		PartnershipID: drop.PartnershipID, PartnerName: partner, DeliveryMethod: drop.DeliveryMethod, QtyDeclared: drop.QtyDeclared,
	}
}

type termView struct {
	ProductID     uuid.UUID `json:"product_id"`
	ProductName   string    `json:"product_name"`
	ShelfLifeDays *int      `json:"shelf_life_days"`
	PricingModel  string    `json:"pricing_model"`
	RetailPrice   int64     `json:"retail_price"`
	DepositPrice  *int64    `json:"deposit_price"`
	CommissionBPS *int      `json:"commission_bps"`
}

type formView struct {
	PartnershipID uuid.UUID  `json:"partnership_id"`
	Status        string     `json:"status"`
	ConsignorName string     `json:"consignor_name"`
	StoreName     string     `json:"store_name"`
	StoreTimezone string     `json:"store_timezone"`
	Terms         []termView `json:"terms"`
}

func formViewOf(sheet usecase.Sheet) formView {
	terms := make([]termView, 0, len(sheet.Terms))
	for _, term := range sheet.Terms {
		if term.IsDiscontinued {
			continue
		}
		terms = append(terms, termView{
			ProductID: term.ProductID, ProductName: term.ProductName, ShelfLifeDays: term.ShelfLifeDays, PricingModel: term.PricingModel,
			RetailPrice: term.RetailPrice, DepositPrice: term.DepositPrice, CommissionBPS: term.CommissionBPS,
		})
	}
	view := formView{
		PartnershipID: sheet.Partnership.ID, Status: sheet.Partnership.Status, ConsignorName: sheet.Partnership.ConsignorName,
		StoreName: sheet.Partnership.StoreName, Terms: terms,
	}
	if sheet.Partnership.StoreZone != nil {
		view.StoreTimezone = sheet.Partnership.StoreZone.String()
	}
	return view
}

type itemView struct {
	ProductID   uuid.UUID  `json:"product_id"`
	ProductName string     `json:"product_name"`
	SKU         string     `json:"sku"`
	Unit        string     `json:"unit"`
	ExpiresOn   *time.Time `json:"expiry_date"`
	QtyDeclared int        `json:"qty_declared"`
	QtyReceived *int       `json:"qty_received"`
	Condition   string     `json:"condition"`
	RetailPrice int64      `json:"retail_price"`
}

type eventView struct {
	Kind     string         `json:"kind"`
	At       time.Time      `json:"at"`
	Payload  map[string]any `json:"payload"`
	SealCode string         `json:"seal_code"`
}

type evidenceView struct {
	Stage          string    `json:"stage"`
	FileID         uuid.UUID `json:"file_id"`
	At             time.Time `json:"at"`
	DistanceBucket string    `json:"distance_bucket"`
}

type detailView struct {
	summaryView
	MySide          string         `json:"my_side"`
	ConsignorName   string         `json:"consignor_name"`
	StoreName       string         `json:"store_name"`
	StoreTimezone   string         `json:"store_timezone"`
	Courier         courierRequest `json:"courier"`
	DispatchedAt    *time.Time     `json:"dispatched_at"`
	ArrivedAt       *time.Time     `json:"arrived_at"`
	ArrivalMethod   string         `json:"arrival_method"`
	DistanceBucket  string         `json:"distance_bucket"`
	ConfirmMethod   string         `json:"confirm_method"`
	ConfirmedAt     *time.Time     `json:"confirmed_at"`
	ConfirmedByName string         `json:"confirmed_by_name"`
	ReceivedAt      time.Time      `json:"received_at"`
	Items           []itemView     `json:"items"`
	Events          []eventView    `json:"events"`
	Evidence        []evidenceView `json:"evidence"`
	CanConfirm      bool           `json:"can_confirm"`
	CanCancel       bool           `json:"can_cancel"`
	CanReceive      bool           `json:"can_receive"`
	CanMarkArrived  bool           `json:"can_mark_arrived"`
	DeemedAt        *time.Time     `json:"deemed_at"`
	TransitTaskAt   *time.Time     `json:"transit_task_at"`
	PartnerOrgCheck uuid.UUID      `json:"consignor_org_id"`
}

func detailViewOf(detail usecase.Detail) detailView {
	drop := detail.Drop
	view := detailView{
		summaryView: summaryViewOf(drop, drop.StoreID), MySide: detail.MySide, ConsignorName: drop.ConsignorName,
		StoreName: drop.StoreName, Courier: courierRequest(drop.Courier), DispatchedAt: drop.DispatchedAt, ArrivedAt: drop.ArrivedAt,
		ArrivalMethod: drop.ArrivalMethod, DistanceBucket: drop.DistanceBucket, ConfirmMethod: drop.ConfirmMethod,
		ConfirmedAt: drop.ConfirmedAt, ConfirmedByName: drop.ConfirmedByName, ReceivedAt: drop.ReceivedAt,
		CanConfirm: detail.CanConfirm, CanCancel: detail.CanCancel, CanReceive: detail.CanReceive, CanMarkArrived: detail.CanMarkArrive,
		DeemedAt: detail.DeemedAt, TransitTaskAt: detail.TransitTaskAt, PartnerOrgCheck: drop.ConsignorID,
		Items: []itemView{}, Events: []eventView{}, Evidence: []evidenceView{},
	}
	if drop.StoreZone != nil {
		view.StoreTimezone = drop.StoreZone.String()
	}
	for _, item := range detail.Items {
		view.Items = append(view.Items, itemView{
			ProductID: item.ProductID, ProductName: item.ProductName, SKU: item.SKU, Unit: item.Unit, ExpiresOn: item.ExpiresOn,
			QtyDeclared: item.QtyDeclared, QtyReceived: item.QtyReceived, Condition: item.Condition, RetailPrice: item.Term.RetailPrice,
		})
	}
	for _, event := range detail.Events {
		view.Events = append(view.Events, eventView(event))
	}
	for _, evidence := range detail.Evidence {
		view.Evidence = append(view.Evidence, evidenceView{Stage: evidence.Stage, FileID: evidence.FileID, At: evidence.At, DistanceBucket: evidence.DistanceBucket})
	}
	return view
}
