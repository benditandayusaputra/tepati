package http

import (
	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

type dashboardView struct {
	Side        string        `json:"side"`
	Timezone    string        `json:"timezone"`
	Period      PeriodView    `json:"period"`
	Totals      totalsView    `json:"totals"`
	Settlements agingView     `json:"settlements"`
	NetProfit   *int64        `json:"net_profit"`
	Daily       []dayView     `json:"daily"`
	TopProducts []productView `json:"top_products"`
	TopPartners []partnerView `json:"top_partners"`
	Insights    []InsightView `json:"insights"`
}

type totalsView struct {
	ActivePartners       int64 `json:"active_partners"`
	UnitsOnHand          int64 `json:"units_on_hand"`
	UnitsSold            int64 `json:"units_sold"`
	GrossAmount          int64 `json:"gross_amount"`
	StoreShareAmount     int64 `json:"store_share_amount"`
	ConsignorShareAmount int64 `json:"consignor_share_amount"`
}

type countAmountView struct {
	Count  int   `json:"count"`
	Amount int64 `json:"amount"`
}

type agingView struct {
	Unpaid  countAmountView `json:"unpaid"`
	Overdue countAmountView `json:"overdue"`
	DueSoon countAmountView `json:"due_soon"`
}

type dayView struct {
	Date           string `json:"date"`
	UnitsSold      int64  `json:"units_sold"`
	GrossAmount    int64  `json:"gross_amount"`
	OwnShareAmount int64  `json:"own_share_amount"`
}

type productView struct {
	ProductID      uuid.UUID `json:"product_id"`
	ProductName    string    `json:"product_name"`
	UnitsSold      int64     `json:"units_sold"`
	GrossAmount    int64     `json:"gross_amount"`
	OwnShareAmount int64     `json:"own_share_amount"`
}

type partnerView struct {
	PartnerOrgID   uuid.UUID `json:"partner_org_id"`
	PartnerName    string    `json:"partner_name"`
	UnitsSold      int64     `json:"units_sold"`
	GrossAmount    int64     `json:"gross_amount"`
	OwnShareAmount int64     `json:"own_share_amount"`
}

func dashboardViewOf(board usecase.Dashboard) dashboardView {
	totals := board.Totals
	return dashboardView{
		Side: board.Side, Timezone: board.Zone.String(), Period: PeriodViewOf(board.Period),
		Totals: totalsView{
			ActivePartners: totals.ActivePartners, UnitsOnHand: totals.UnitsOnHand, UnitsSold: totals.UnitsSold,
			GrossAmount: totals.Gross, StoreShareAmount: totals.StoreShare, ConsignorShareAmount: totals.ConsignorShare,
		},
		Settlements: agingViewOf(board.Aging), NetProfit: board.NetProfit, Daily: dayViewsOf(board.Daily),
		TopProducts: productViewsOf(board.TopProducts), TopPartners: partnerViewsOf(board.TopPartners),
		Insights: InsightViewsOf(board.Insights),
	}
}

func agingViewOf(aging domain.Aging) agingView {
	return agingView{
		Unpaid: countAmountView(aging.Unpaid), Overdue: countAmountView(aging.Overdue),
		DueSoon: countAmountView(aging.DueSoon),
	}
}

func dayViewsOf(days []domain.Day[usecase.DailySale]) []dayView {
	views := make([]dayView, 0, len(days))
	for _, day := range days {
		views = append(views, dayView{
			Date: day.Date.Format(dateLayout), UnitsSold: day.Value.UnitsSold,
			GrossAmount: day.Value.Gross, OwnShareAmount: day.Value.OwnShare,
		})
	}
	return views
}

func productViewsOf(products []usecase.ProductRank) []productView {
	views := make([]productView, 0, len(products))
	for _, product := range products {
		views = append(views, productView{
			ProductID: product.ProductID, ProductName: product.ProductName,
			UnitsSold: product.UnitsSold, GrossAmount: product.Gross, OwnShareAmount: product.OwnShare,
		})
	}
	return views
}

func partnerViewsOf(partners []usecase.PartnerRank) []partnerView {
	views := make([]partnerView, 0, len(partners))
	for _, partner := range partners {
		views = append(views, partnerView{
			PartnerOrgID: partner.PartnerOrgID, PartnerName: partner.PartnerName,
			UnitsSold: partner.UnitsSold, GrossAmount: partner.Gross, OwnShareAmount: partner.OwnShare,
		})
	}
	return views
}
