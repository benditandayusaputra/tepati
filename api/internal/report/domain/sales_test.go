package domain

import (
	"testing"
	"time"
)

var salesPeriod = Period{From: date(2026, time.November, 15), To: date(2026, time.November, 17)}

func fact(partner, product string, day int, figures Figures) SalesFact {
	return SalesFact{
		PartnerID: "p-" + partner, PartnerName: partner, ProductID: "x-" + product, ProductName: product,
		Day: date(2026, time.November, day), Figures: figures,
	}
}

func sold(units, gross int64) Figures {
	return Figures{UnitsReceived: units, UnitsSold: units, Gross: gross, StoreShare: gross / 4, ConsignorShare: gross - gross/4}
}

func sumPartners(rows []PartnerSales) Figures {
	total := Figures{}
	for _, row := range rows {
		total = total.Plus(row.Figures)
	}
	return total
}

func sumProducts(rows []ProductSales) Figures {
	total := Figures{}
	for _, row := range rows {
		total = total.Plus(row.Figures)
	}
	return total
}

func sumDays(rows []Day[Figures]) Figures {
	total := Figures{}
	for _, row := range rows {
		total = total.Plus(row.Value)
	}
	return total
}

func TestFR_RPT_02_BreakDownSalesByPartnerProductAndDay(t *testing.T) {
	facts := []SalesFact{
		fact("Roti Mas", "Roti", 15, sold(2, 4000)),
		fact("Kue Rina", "Kue", 15, sold(5, 15000)),
		fact("Roti Mas", "Roti", 17, sold(1, 2000)),
	}
	report := BreakDownSales(salesPeriod, facts, nil)
	if len(report.Partners) != 2 || report.Partners[0].PartnerName != "Kue Rina" || report.Partners[1].Gross != 6000 {
		t.Fatalf("partners = %+v", report.Partners)
	}
	if len(report.Products) != 2 || report.Products[0].ProductName != "Kue" || report.Products[1].UnitsSold != 3 {
		t.Fatalf("products = %+v", report.Products)
	}
	if len(report.Days) != 3 || report.Days[1].Value != (Figures{}) || report.Days[0].Value.Gross != 19000 {
		t.Fatalf("days = %+v", report.Days)
	}
	for name, sum := range map[string]Figures{
		"mitra": sumPartners(report.Partners), "produk": sumProducts(report.Products), "hari": sumDays(report.Days),
	} {
		if sum != report.Totals {
			t.Errorf("%s sum %+v != totals %+v", name, sum, report.Totals)
		}
	}
}

func TestBR_RPT_03_ValueAdjustmentRowKeepsProductTotalsEqual(t *testing.T) {
	adjustment := SalesFact{PartnerID: "p-a", PartnerName: "A", Day: date(2026, time.November, 16), Figures: Figures{StoreShare: 1750, ConsignorShare: -1750}}
	report := BreakDownSales(salesPeriod, []SalesFact{fact("A", "Roti", 16, sold(4, 8000)), adjustment}, nil)
	if report.Totals.Gross != 8000 {
		t.Fatalf("gross = %d, want 8000", report.Totals.Gross)
	}
	var found bool
	for _, product := range report.Products {
		found = found || (product.ProductID == "" && product.StoreShare == 1750)
	}
	if !found || sumProducts(report.Products) != report.Totals {
		t.Fatalf("products = %+v", report.Products)
	}
}

func TestFR_RPT_04_ReturnedPercentRoundsHalfUp(t *testing.T) {
	cases := []struct{ returned, received, want int64 }{{1, 3, 3333}, {2, 3, 6667}, {1, 0, 0}, {12, 10, 12000}}
	for _, tc := range cases {
		if got := (Figures{UnitsReturned: tc.returned, UnitsReceived: tc.received}).ReturnedBPS(); got != tc.want {
			t.Errorf("%d of %d = %d, want %d", tc.returned, tc.received, got, tc.want)
		}
	}
}

func TestFR_RPT_01_PaidPartnerWithoutSalesIsListed(t *testing.T) {
	paid := []PartnerPaid{{PartnerID: "p-B", PartnerName: "B", Amount: 5000}, {PartnerID: "p-A", PartnerName: "A", Amount: 2000}}
	report := BreakDownSales(salesPeriod, []SalesFact{fact("A", "Roti", 15, sold(1, 2000))}, paid)
	if report.Paid != 7000 || len(report.Partners) != 2 {
		t.Fatalf("report = %+v", report)
	}
	last := report.Partners[1]
	if last.PartnerName != "B" || last.Paid != 5000 || last.Figures != (Figures{}) || report.Partners[0].Paid != 2000 {
		t.Fatalf("partners = %+v", report.Partners)
	}
}

func TestBR_CNT_15_StoreFaultSalesCountedSeparately(t *testing.T) {
	fault := sold(2, 4000)
	fault.StoreFaultUnits, fault.StoreFaultGross = 2, 4000
	report := BreakDownSales(salesPeriod, []SalesFact{fact("A", "Roti", 15, sold(3, 6000)), fact("A", "Roti", 16, fault)}, nil)
	totals := report.Totals
	if totals.StoreFaultUnits != 2 || totals.StoreFaultGross != 4000 || totals.UnitsSold != 5 || totals.Gross != 10000 {
		t.Fatalf("totals = %+v", totals)
	}
}

func TestFR_RPT_03_ProductPartnerNameOnlyWhenSinglePartner(t *testing.T) {
	facts := []SalesFact{fact("A", "Roti", 15, sold(1, 2000)), fact("B", "Roti", 15, sold(1, 2000)), fact("A", "Kue", 16, sold(1, 1000))}
	facts[1].ProductID = facts[0].ProductID
	report := BreakDownSales(salesPeriod, facts, nil)
	names := map[string]string{}
	for _, product := range report.Products {
		names[product.ProductName] = product.PartnerName
	}
	if names["Roti"] != "" || names["Kue"] != "A" {
		t.Fatalf("partner names = %v", names)
	}
}
