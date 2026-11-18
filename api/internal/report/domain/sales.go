package domain

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

type Figures struct {
	UnitsReceived, UnitsSold, UnitsReturned int64
	Gross, StoreShare, ConsignorShare       int64
	StoreFaultUnits, StoreFaultGross        int64
}

func (f Figures) Plus(other Figures) Figures {
	return Figures{
		UnitsReceived: f.UnitsReceived + other.UnitsReceived, UnitsSold: f.UnitsSold + other.UnitsSold,
		UnitsReturned: f.UnitsReturned + other.UnitsReturned, Gross: f.Gross + other.Gross,
		StoreShare: f.StoreShare + other.StoreShare, ConsignorShare: f.ConsignorShare + other.ConsignorShare,
		StoreFaultUnits: f.StoreFaultUnits + other.StoreFaultUnits, StoreFaultGross: f.StoreFaultGross + other.StoreFaultGross,
	}
}

func (f Figures) ReturnedBPS() int64 {
	return kernel.RoundHalfUp(f.UnitsReturned*kernel.BPSDenominator, f.UnitsReceived)
}

type SalesFact struct {
	PartnerID, PartnerName, ProductID, ProductName string
	Day                                            time.Time
	Figures
}

type PartnerPaid struct {
	PartnerID, PartnerName string
	Amount                 int64
}

type PartnerSales struct {
	PartnerID, PartnerName string
	Figures
	Paid int64
}

type ProductSales struct {
	ProductID, ProductName, PartnerName string
	Figures
}

type SalesBreakdown struct {
	Totals   Figures
	Paid     int64
	Partners []PartnerSales
	Products []ProductSales
	Days     []Day[Figures]
}

func BreakDownSales(period Period, facts []SalesFact, paid []PartnerPaid) SalesBreakdown {
	return SalesBreakdown{
		Totals: totalOf(facts), Paid: paidTotal(paid), Partners: partnersOf(facts, paid),
		Products: productsOf(facts), Days: daysOf(period, facts),
	}
}

func totalOf(facts []SalesFact) Figures {
	total := Figures{}
	for _, fact := range facts {
		total = total.Plus(fact.Figures)
	}
	return total
}

func paidTotal(paid []PartnerPaid) int64 {
	var total int64
	for _, partner := range paid {
		total += partner.Amount
	}
	return total
}

func partnersOf(facts []SalesFact, paid []PartnerPaid) []PartnerSales {
	byID := map[string]PartnerSales{}
	for _, fact := range facts {
		row := byID[fact.PartnerID]
		row.PartnerID, row.PartnerName, row.Figures = fact.PartnerID, fact.PartnerName, row.Plus(fact.Figures)
		byID[fact.PartnerID] = row
	}
	for _, partner := range paid {
		row := byID[partner.PartnerID]
		row.PartnerID, row.PartnerName, row.Paid = partner.PartnerID, partner.PartnerName, row.Paid+partner.Amount
		byID[partner.PartnerID] = row
	}
	partners := slices.Collect(maps.Values(byID))
	slices.SortStableFunc(partners, func(a, b PartnerSales) int {
		return byGrossThenName(a.Figures, b.Figures, a.PartnerName, b.PartnerName)
	})
	return partners
}

type productTally struct {
	ProductSales
	partnerID string
	isMixed   bool
}

func productsOf(facts []SalesFact) []ProductSales {
	byID := map[string]productTally{}
	for _, fact := range facts {
		tally, seen := byID[fact.ProductID]
		if !seen {
			tally = productTally{ProductSales: ProductSales{ProductID: fact.ProductID, ProductName: fact.ProductName}, partnerID: fact.PartnerID}
			tally.PartnerName = fact.PartnerName
		}
		tally.isMixed = tally.isMixed || tally.partnerID != fact.PartnerID
		tally.Figures = tally.Plus(fact.Figures)
		byID[fact.ProductID] = tally
	}
	products := make([]ProductSales, 0, len(byID))
	for _, tally := range byID {
		if tally.isMixed {
			tally.PartnerName = ""
		}
		products = append(products, tally.ProductSales)
	}
	slices.SortStableFunc(products, func(a, b ProductSales) int {
		return byGrossThenName(a.Figures, b.Figures, a.ProductName, b.ProductName)
	})
	return products
}

type dayFigures struct {
	Date time.Time
	Figures
}

func daysOf(period Period, facts []SalesFact) []Day[Figures] {
	byDate := map[string]dayFigures{}
	for _, fact := range facts {
		key := fact.Day.Format(time.DateOnly)
		row := byDate[key]
		row.Date, row.Figures = fact.Day, row.Plus(fact.Figures)
		byDate[key] = row
	}
	filled := FillDays(period, slices.Collect(maps.Values(byDate)), func(row dayFigures) time.Time { return row.Date })
	days := make([]Day[Figures], 0, len(filled))
	for _, day := range filled {
		days = append(days, Day[Figures]{Date: day.Date, Value: day.Value.Figures})
	}
	return days
}

func byGrossThenName(a, b Figures, nameA, nameB string) int {
	return cmp.Or(cmp.Compare(b.Gross, a.Gross), cmp.Compare(nameA, nameB))
}
