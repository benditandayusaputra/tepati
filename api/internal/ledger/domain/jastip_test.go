package domain

import "testing"

func TestAK_5_JastipPercentFeeLeavesOnlyFeeAsRevenue(t *testing.T) {
	var lines []Line
	for _, journal := range []*Builder{
		JastipPaymentReceived(127_000, Bank, "o1"), JastipPaymentReceived(86_000, Bank, "o1"),
		JastipPurchase(78_000, false, Cash, "o1"), JastipPurchase(72_000, false, Cash, "o1"),
		JastipShippingPaid(48_000, "ACTUAL_CAPPED", Cash, "o1"),
		JastipReceived(JastipBill{Goods: 150_000, Fee: 15_000, Shipping: 48_000, ShippingModel: "ACTUAL_CAPPED"}, "o1"),
	} {
		lines = append(lines, journal.Lines()...)
	}
	nets := totals(lines)
	expectTotals(t, nets, map[string]int64{"2104": 0, "1202": 0, "4104": -15_000})
	if nets["1101"]+nets["1102"] != 15_000 {
		t.Fatalf("net cash = %d, want 15000", nets["1101"]+nets["1102"])
	}
}

func Test18A_4_JastipLateCancelKeepsGoods(t *testing.T) {
	expectTotals(t, totals(JastipGoodsKept(150_000, "o1").Lines()), map[string]int64{"1306": 150_000, "1202": -150_000})
	if !JastipGoodsKept(0, "o1").IsEmpty() {
		t.Fatal("no goods bought must post nothing")
	}
}

func TestAK_6_JastipBuyerDefault(t *testing.T) {
	journal := JastipBuyerDefault(JastipDefault{Goods: 150_000, Fee: 15_000, Compensation: 15_000}, "o1").Lines()
	journal = append(journal, JastipRefundPaid(97_000, Cash, "o1").Lines()...)
	expectTotals(t, totals(journal), map[string]int64{"1306": 150_000, "1202": -150_000, "2104": 127_000, "4104": -15_000, "7101": -15_000, "1101": -97_000})
}
