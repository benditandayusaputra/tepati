package http

import (
	"github.com/benditandayusaputra/tepati/api/internal/report/domain"
	"github.com/benditandayusaputra/tepati/api/internal/report/usecase"
)

type salesReportView struct {
	Side     string             `json:"side"`
	Timezone string             `json:"timezone"`
	Period   PeriodView         `json:"period"`
	Totals   salesTotalsView    `json:"totals"`
	Partners []partnerSalesView `json:"partners"`
	Products []productSalesView `json:"products"`
	Days     []daySalesView     `json:"days"`
}

type figuresView struct {
	UnitsReceived        int64 `json:"units_received"`
	UnitsSold            int64 `json:"units_sold"`
	UnitsReturned        int64 `json:"units_returned"`
	ReturnedBPS          int64 `json:"returned_bps"`
	GrossAmount          int64 `json:"gross_amount"`
	StoreShareAmount     int64 `json:"store_share_amount"`
	ConsignorShareAmount int64 `json:"consignor_share_amount"`
	StoreFaultUnits      int64 `json:"store_fault_units"`
	StoreFaultAmount     int64 `json:"store_fault_amount"`
}

type salesTotalsView struct {
	figuresView
	PaidAmount int64 `json:"paid_amount"`
}

type partnerSalesView struct {
	PartnerOrgID string `json:"partner_org_id"`
	PartnerName  string `json:"partner_name"`
	figuresView
	PaidAmount int64 `json:"paid_amount"`
}

type productSalesView struct {
	ProductID   *string `json:"product_id"`
	ProductName string  `json:"product_name"`
	PartnerName string  `json:"partner_name"`
	figuresView
}

type daySalesView struct {
	Date string `json:"date"`
	figuresView
}

func figuresViewOf(figures domain.Figures) figuresView {
	return figuresView{
		UnitsReceived: figures.UnitsReceived, UnitsSold: figures.UnitsSold, UnitsReturned: figures.UnitsReturned,
		ReturnedBPS: figures.ReturnedBPS(), GrossAmount: figures.Gross, StoreShareAmount: figures.StoreShare,
		ConsignorShareAmount: figures.ConsignorShare, StoreFaultUnits: figures.StoreFaultUnits,
		StoreFaultAmount: figures.StoreFaultGross,
	}
}

func salesReportViewOf(report usecase.SalesReport) salesReportView {
	view := salesReportView{
		Side: report.Side, Timezone: report.Zone.String(), Period: PeriodViewOf(report.Period),
		Totals:   salesTotalsView{figuresView: figuresViewOf(report.Totals), PaidAmount: report.Paid},
		Partners: make([]partnerSalesView, 0, len(report.Partners)),
		Products: make([]productSalesView, 0, len(report.Products)),
		Days:     make([]daySalesView, 0, len(report.Days)),
	}
	for _, partner := range report.Partners {
		view.Partners = append(view.Partners, partnerSalesView{
			PartnerOrgID: partner.PartnerID, PartnerName: partner.PartnerName,
			figuresView: figuresViewOf(partner.Figures), PaidAmount: partner.Paid,
		})
	}
	for _, product := range report.Products {
		view.Products = append(view.Products, productSalesViewOf(product))
	}
	for _, day := range report.Days {
		view.Days = append(view.Days, daySalesView{Date: day.Date.Format(dateLayout), figuresView: figuresViewOf(day.Value)})
	}
	return view
}

func productSalesViewOf(product domain.ProductSales) productSalesView {
	view := productSalesView{
		ProductName: product.ProductName, PartnerName: product.PartnerName, figuresView: figuresViewOf(product.Figures),
	}
	if product.ProductID != "" {
		productID := product.ProductID
		view.ProductID = &productID
	}
	return view
}
