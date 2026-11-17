package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func rotiManisRecipe() Recipe {
	stock := func(qty, value int64) Stock { return Stock{Qty: qty, Value: value} }
	return Recipe{Yield: 40, Conversion: 4000, Ingredients: []Ingredient{
		{Key: "tepung", Name: "Tepung terigu", Qty: 1000, Stock: stock(25000, 312500)},
		{Key: "gula", Name: "Gula pasir", Qty: 150, Stock: stock(1000, 18000)},
		{Key: "margarin", Name: "Margarin", Qty: 100, Stock: stock(1000, 40000)},
		{Key: "telur", Name: "Telur", Qty: 2, Stock: stock(16, 30400)},
		{Key: "ragi", Name: "Ragi instan", Qty: 11, Stock: stock(500, 45000)},
		{Key: "susu", Name: "Susu bubuk", Qty: 30, Stock: stock(1000, 120000)},
		{Key: "garam", Name: "Garam", Qty: 5, Stock: stock(1000, 10000)},
		{Key: "selai", Name: "Selai", Qty: 400, Stock: stock(1000, 35000)},
		{Key: "plastik", Name: "Kemasan plastik", Qty: 1, IsPerUnit: true, IsPackage: true, Stock: stock(100, 15000)},
	}}
}

func TestAK_1_RecipeStandardCost(t *testing.T) {
	recipe := rotiManisRecipe()
	if got := recipe.BatchCost(); got != 51640 {
		t.Fatalf("batch cost = %d, want 51640", got)
	}
	if got := recipe.StandardUnitCost(); got != 1291 {
		t.Fatalf("unit cost = %d, want 1291", got)
	}
	if got := recipe.StandardUnitCostCents(); got != 129100 {
		t.Fatalf("unit cost cents = %d, want 129100", got)
	}
}

func TestAK_9_MovingAverageAndRounding(t *testing.T) {
	flour := Stock{}.Put(25000, 312500).Put(25000, 337500)
	if got := flour.OutValue(1000); got != 13000 {
		t.Fatalf("1000 g = %d, want 13000", got)
	}
	three := Stock{Qty: 3, Value: 100}
	var values []int64
	for range 3 {
		var value int64
		three, value = three.Take(1)
		values = append(values, value)
	}
	if values[0] != 33 || values[1] != 34 || values[2] != 33 || three.Value != 0 {
		t.Fatalf("values = %v, left %d, want 33 34 33 and 0", values, three.Value)
	}
}

func akTwoFacts() CountFacts {
	sales := []Sale{{Batch: "b1", Qty: 18, Gross: 36000, StoreShare: 4500, ConsignorShare: 31500}}
	returns := []UnitMove{{Batch: "b1", Deltas: map[Pool]int64{ReturnPoolOf("UNSOLD", true): 2}}}
	return CountFacts{Tag: "p1", Sales: sales, Moves: SaleMoves(sales, returns)}
}

func totals(lines []Line) map[string]int64 {
	result := map[string]int64{}
	for _, line := range lines {
		result[line.Account] += line.Debit - line.Credit
	}
	return result
}

func expectTotals(t *testing.T, got map[string]int64, want map[string]int64) {
	t.Helper()
	for account, amount := range want {
		if got[account] != amount {
			t.Errorf("%s = %d, want %d", account, got[account], amount)
		}
	}
}

func TestAK_2_ConsignorAndStoreCountJournals(t *testing.T) {
	pools := map[string]Pools{"b1": {PoolStore: {Qty: 20, Value: 25820}}}
	consignor := ConsignorCountJournal(akTwoFacts(), pools).Lines()
	if err := Validate(consignor); err != nil {
		t.Fatal(err)
	}
	expectTotals(t, totals(consignor), map[string]int64{"1201": 31500, "6101": 4500, "4101": -36000, "5101": 23238, "6102": 2582, "1305": -25820})
	store := StoreCountJournal(akTwoFacts(), Cash).Lines()
	expectTotals(t, totals(store), map[string]int64{"1101": 36000, "2102": -31500, "4103": -4500})
	if pools["b1"][PoolStore].Qty != 0 || pools["b1"][PoolStore].Value != 0 {
		t.Fatalf("store pool not empty: %+v", pools["b1"][PoolStore])
	}
}

func TestAK_3_CorrectionPostsOnlyTheDifference(t *testing.T) {
	pools := map[string]Pools{"b1": {PoolStore: {Qty: 20, Value: 25820}}}
	ConsignorCountJournal(akTwoFacts(), pools)
	correction := CountFacts{
		Tag:   "p1",
		Sales: []Sale{{Batch: "b1", Qty: 1, Gross: 2000, StoreShare: 250, ConsignorShare: 1750}},
		Moves: []UnitMove{{Batch: "b1", Deltas: map[Pool]int64{PoolSold: 1, PoolDiscarded: -1}}},
	}
	consignor := ConsignorCountJournal(correction, pools).Lines()
	expectTotals(t, totals(consignor), map[string]int64{"1201": 1750, "6101": 250, "4101": -2000, "5101": 1291, "6102": -1291})
	store := StoreCountJournal(correction, Cash).Lines()
	expectTotals(t, totals(store), map[string]int64{"1101": 2000, "2102": -1750, "4103": -250})
}

func TestAK_4_StoreHasCommissionOnlyAndNoConsignedInventory(t *testing.T) {
	report := IncomeStatementOf(balancesOf(StoreCountJournal(akTwoFacts(), Cash).Lines()))
	if report.TotalRevenue != 4500 {
		t.Fatalf("store revenue = %d, want 4500", report.TotalRevenue)
	}
	for _, line := range StoreCountJournal(akTwoFacts(), Cash).Lines() {
		if line.Account == GoodsAtStores || line.Account == Merchandise {
			t.Fatalf("store journal touches inventory %s", line.Account)
		}
	}
}

func balancesOf(lines []Line) []AccountBalance {
	byCode := map[string]*AccountBalance{}
	order := []string{}
	for _, line := range lines {
		if byCode[line.Account] == nil {
			byCode[line.Account] = &AccountBalance{Code: line.Account}
			order = append(order, line.Account)
		}
		byCode[line.Account].Debit += line.Debit
		byCode[line.Account].Credit += line.Credit
	}
	balances := make([]AccountBalance, 0, len(order))
	for _, code := range order {
		balances = append(balances, *byCode[code])
	}
	return balances
}

func TestAK_7_StraightLine(t *testing.T) {
	oven := Asset{Account: "1503", Cost: 6_000_000, UsefulMonths: 48, Method: MethodStraightLine, AcquiredOn: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)}
	if got := oven.Charge(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)); got != 125_000 {
		t.Fatalf("november = %d", got)
	}
	if got := oven.Cost - oven.AccumulatedThrough(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); got != 5_750_000 {
		t.Fatalf("book value = %d, want 5750000", got)
	}
	fridge := Asset{Account: "1505", Cost: 4_500_000, UsefulMonths: 96, AcquiredOn: oven.AcquiredOn}
	if got := fridge.Charge(oven.AcquiredOn); got != 46_875 {
		t.Fatalf("fridge = %d, want 46875", got)
	}
	if got := oven.AccumulatedThrough(time.Date(2031, 1, 1, 0, 0, 0, 0, time.UTC)); got != oven.Cost {
		t.Fatalf("total = %d, want full cost", got)
	}
}

func TestAK_8_DecliningBalance(t *testing.T) {
	motor := Asset{Account: "1504", Cost: 18_000_000, UsefulMonths: 48, Method: MethodDeclining, AcquiredOn: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	cases := map[int]int64{1: 750_000, 13: 375_000, 25: 187_500, 37: 187_500, 48: 187_500}
	for k, want := range cases {
		if got := motor.Charge(motor.AcquiredOn.AddDate(0, k-1, 0)); got != want {
			t.Errorf("month %d = %d, want %d", k, got, want)
		}
	}
	if got := motor.AccumulatedThrough(time.Date(2030, 12, 1, 0, 0, 0, 0, time.UTC)); got != 18_000_000 {
		t.Fatalf("total = %d", got)
	}
	if err := ValidateAsset(Asset{Account: "1504", Cost: 1_000_000, UsefulMonths: 30, Method: MethodDeclining}, DefaultCapitalizationRule); !isInvalid(err, "DECLINING_NEEDS_WHOLE_YEARS") {
		t.Fatalf("err = %v", err)
	}
}

func TestBR_AKT_31_BelowCapitalizationRejected(t *testing.T) {
	err := ValidateAsset(Asset{Account: "1503", Cost: 400_000, UsefulMonths: 48}, DefaultCapitalizationRule)
	if !isInvalid(err, "BELOW_CAPITALIZATION") {
		t.Fatalf("err = %v", err)
	}
}

func TestAK_10_FinalTaxIndividual(t *testing.T) {
	if got := FinalTaxIndividual(470_000_000, 45_000_000); got != 75_000 {
		t.Fatalf("december tax = %d, want 75000", got)
	}
	if got := FinalTaxIndividual(100_000_000, 45_000_000); got != 0 {
		t.Fatalf("below threshold = %d", got)
	}
}

func TestAK_11_SuggestedPrices(t *testing.T) {
	commission, err := SuggestedPrice(1291, 2000, 2500)
	if err != nil || commission != 2350 {
		t.Fatalf("commission = %d %v, want 2350", commission, err)
	}
	deposit, _ := SuggestedPrice(1291, 0, 2500)
	if deposit != 1750 {
		t.Fatalf("deposit = %d, want 1750", deposit)
	}
	large, _ := SuggestedPrice(9000, 0, 2500)
	if large != 12000 {
		t.Fatalf("large = %d, want 12000", large)
	}
	warning := CheckPrice(PriceCheck{Model: ModelDeposit, Price: 1750, UnitCost: 1291, TargetBPS: DefaultTargetMarginBPS})
	if warning.Kind != WarningNone || warning.MarginBPS != 2623 {
		t.Fatalf("warning = %+v", warning)
	}
	if _, err := SuggestedPrice(1291, 3000, 7000); err == nil {
		t.Fatal("margin plus commission 100% must fail")
	}
}

func TestBR_AKT_47_PriceWarnings(t *testing.T) {
	loss := CheckPrice(PriceCheck{Model: ModelDeposit, Price: 1200, UnitCost: 1291, TargetBPS: DefaultTargetMarginBPS})
	if loss.Kind != WarningLoss || loss.LossPerUnit != 91 {
		t.Fatalf("loss = %+v", loss)
	}
	low := CheckPrice(PriceCheck{Model: ModelCommission, Price: 2000, CommissionBPS: 2000, UnitCost: 1291, TargetBPS: DefaultTargetMarginBPS})
	if low.Kind != WarningMargin || low.MarginBPS != 1545 {
		t.Fatalf("low = %+v", low)
	}
}

func TestAK_12_TrialBalanceAndPositionBalance(t *testing.T) {
	pools := map[string]Pools{"b1": {PoolStore: {Qty: 20, Value: 25820}}}
	journal := NewBuilder().Move(Cash, OwnerCapital, 100_000, "").Move(FinishedGoods, Cash, 51_640, "").Move(GoodsAtStores, FinishedGoods, 25_820, "")
	lines := append(journal.Lines(), ConsignorCountJournal(akTwoFacts(), pools).Lines()...)
	lines = append(lines, NewBuilder().Move(Cash, StoreReceivable, 31_500, "").Lines()...)
	balances := balancesOf(lines)
	trial := TrialBalanceOf(balances)
	if trial.TotalDebit != trial.TotalCredit {
		t.Fatalf("trial %d != %d", trial.TotalDebit, trial.TotalCredit)
	}
	profit := IncomeStatementOf(balances).NetProfit
	if profit != 5680 {
		t.Fatalf("profit = %d, want 5680", profit)
	}
	position := FinancialPositionOf(balances, profit)
	if position.TotalAssets != position.TotalLiabilitiesEquity {
		t.Fatalf("assets %d != %d", position.TotalAssets, position.TotalLiabilitiesEquity)
	}
}

func TestBR_AKT_06_UnbalancedOrTwoSidedLinesRejected(t *testing.T) {
	cases := map[string][]Line{
		"tidak seimbang": {{Account: Cash, Debit: 100}, {Account: OwnerCapital, Credit: 90}},
		"dua sisi":       {{Account: Cash, Debit: 100, Credit: 100}, {Account: OwnerCapital, Credit: 0}},
		"satu baris":     {{Account: Cash, Debit: 100}},
	}
	for name, lines := range cases {
		if err := Validate(lines); !isRule(err, "JOURNAL_UNBALANCED") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestEC_101_NegativeFinishedGoodsSettlesToCOGS(t *testing.T) {
	product := ProductStock{}
	product, issued := product.Issue(5, 1000)
	if issued != 5000 || product.Stock.Qty != -5 {
		t.Fatalf("issued %d stock %+v", issued, product.Stock)
	}
	product, adjustment := product.Produce(40, 51640)
	if adjustment != 1455 || product.Stock.Qty != 35 || product.Stock.Value != 45185 {
		t.Fatalf("adjustment %d stock %+v", adjustment, product.Stock)
	}
}

func TestEC_103_AND_104_ProductionGuards(t *testing.T) {
	recipe := rotiManisRecipe()
	if _, err := Produce(ProductionInput{Recipe: recipe, Batches: 1, ActualYield: 0}); !isRule(err, "YIELD_ZERO") {
		t.Fatalf("yield err = %v", err)
	}
	_, err := Produce(ProductionInput{Recipe: recipe, Batches: 30, ActualYield: 1200})
	if !isRule(err, "MATERIAL_INSUFFICIENT") {
		t.Fatalf("material err = %v", err)
	}
	result, err := Produce(ProductionInput{Recipe: recipe, Batches: 1, ActualYield: 40, Conversion: 4000})
	if err != nil || result.Total != 51640 {
		t.Fatalf("total = %d %v", result.Total, err)
	}
}

func isRule(err error, code string) bool {
	var rule kernel.RuleError
	return errors.As(err, &rule) && rule.Code == code
}

func isInvalid(err error, code string) bool {
	var invalid kernel.ValidationError
	return errors.As(err, &invalid) && len(invalid.Fields) > 0 && invalid.Fields[0].Code == code
}
