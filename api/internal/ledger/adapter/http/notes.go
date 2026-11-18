package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

type notesGeneralView struct {
	Name      string `json:"name"`
	FormLabel string `json:"form_label"`
	Address   string `json:"address"`
	Activity  string `json:"activity"`
	StartedOn string `json:"started_on"`
}

type inventoryRowView struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Amount   int64  `json:"amount"`
}

type assetCostRowView struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Opening   int64  `json:"opening"`
	Additions int64  `json:"additions"`
	Disposals int64  `json:"disposals"`
	Closing   int64  `json:"closing"`
}

type accumulatedView struct {
	Opening      int64 `json:"opening"`
	Depreciation int64 `json:"depreciation"`
	Released     int64 `json:"released"`
	Closing      int64 `json:"closing"`
}

type fixedAssetsView struct {
	Rows        []assetCostRowView `json:"rows"`
	Accumulated accumulatedView    `json:"accumulated"`
	BookValue   int64              `json:"book_value"`
}

type sessionAmountView struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	Amount int64  `json:"amount"`
}

type consignedView struct {
	ConsignorName string `json:"consignor_name"`
	Units         int64  `json:"units"`
	RetailValue   int64  `json:"retail_value"`
}

type notesView struct {
	Period         periodRangeView     `json:"period"`
	General        notesGeneralView    `json:"general"`
	Statement      string              `json:"statement"`
	Basis          string              `json:"basis"`
	Policies       []string            `json:"policies"`
	Cash           []rowView           `json:"cash"`
	Receivables    []agingAccountView  `json:"receivables"`
	Inventory      []inventoryRowView  `json:"inventory"`
	FixedAssets    fixedAssetsView     `json:"fixed_assets"`
	Payables       []agingAccountView  `json:"payables"`
	BucketDays     []int64             `json:"bucket_days"`
	Deposits       []sessionAmountView `json:"deposits"`
	Consigned      []consignedView     `json:"consigned"`
	ConfirmedRatio int64               `json:"confirmed_ratio_permil"`
}

func (h *Handler) notes(c fiber.Ctx) error {
	period, err := periodOf(c)
	if err != nil {
		return h.responder.Error(c, h.logger, err)
	}
	notes, err := h.service.Notes(c.Context(), actorOf(c), period)
	return h.responder.Result(c, h.logger, notesViewOf(period, notes), err)
}

func notesViewOf(period usecase.Period, notes domain.Notes) notesView {
	general := notes.General
	view := notesView{
		Period: periodRangeOf(period), Statement: notes.Statement, Basis: notes.Basis, Policies: append([]string{}, notes.Policies...),
		General: notesGeneralView{
			Name: general.Name, FormLabel: general.FormLabel, Address: general.Address, Activity: general.Activity,
			StartedOn: general.StartedOn.Format(dateLayout),
		},
		Cash: rowsOf(notes.Cash), Receivables: agingAccountsOf(notes.Receivables), Payables: agingAccountsOf(notes.Payables),
		FixedAssets: fixedAssetsViewOf(notes.FixedAssets), BucketDays: domain.AgingBucketDays(),
		Inventory: make([]inventoryRowView, 0, len(notes.Inventory)), Deposits: make([]sessionAmountView, 0, len(notes.Deposits)),
		Consigned: make([]consignedView, 0, len(notes.Consigned)), ConfirmedRatio: notes.ConfirmedRatio,
	}
	for _, row := range notes.Inventory {
		view.Inventory = append(view.Inventory, inventoryRowView(row))
	}
	for _, session := range notes.Deposits {
		view.Deposits = append(view.Deposits, sessionAmountView(session))
	}
	for _, goods := range notes.Consigned {
		view.Consigned = append(view.Consigned, consignedView(goods))
	}
	return view
}

func fixedAssetsViewOf(movement domain.FixedAssetMovement) fixedAssetsView {
	view := fixedAssetsView{Rows: make([]assetCostRowView, 0, len(movement.Rows)), Accumulated: accumulatedView(movement.Accumulated), BookValue: movement.BookValue}
	for _, row := range movement.Rows {
		view.Rows = append(view.Rows, assetCostRowView(row))
	}
	return view
}
