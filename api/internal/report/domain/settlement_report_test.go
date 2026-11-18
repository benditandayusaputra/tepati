package domain

import "testing"

func issued(partner, status string, due, paid int64, isOverdue bool) IssuedSettlement {
	return IssuedSettlement{
		PartnerID: "p-" + partner, PartnerName: partner, Status: status, AmountDue: due, Paid: paid,
		IsOverdue: isOverdue, IsDisputed: status == "DISPUTED",
	}
}

func TestFR_RPT_06_SummarizeSettlementsByStatusAndPartner(t *testing.T) {
	summary := SummarizeSettlements([]IssuedSettlement{
		issued("A", "ISSUED", 100, 0, true),
		issued("B", "PARTIALLY_PAID", 100, 40, false),
		issued("B", "PAID", 50, 50, false),
		issued("A", "DISPUTED", 70, 0, true),
	})
	if summary.Totals != (SettlementFigures{Count: 4, AmountDue: 320, Paid: 90}) || summary.Totals.Unpaid() != 230 {
		t.Fatalf("totals = %+v", summary.Totals)
	}
	if summary.Overdue != (SettlementFigures{Count: 1, AmountDue: 100}) {
		t.Fatalf("overdue = %+v", summary.Overdue)
	}
	if summary.ByStatus["PARTIALLY_PAID"].Unpaid() != 60 || summary.ByStatus["PAID"].Count != 1 {
		t.Fatalf("by status = %+v", summary.ByStatus)
	}
	partners := summary.Partners
	if len(partners) != 2 || partners[0].PartnerName != "A" || partners[0].Unpaid() != 170 || partners[0].Overdue != 100 {
		t.Fatalf("partners = %+v", partners)
	}
	if partners[1].Unpaid() != 60 || partners[1].Overdue != 0 {
		t.Fatalf("partner B = %+v", partners[1])
	}
}

func TestBR_STL_24_CompensationSummedApartFromAmounts(t *testing.T) {
	charged := issued("A", "PAID", 7000, 7000, false)
	charged.Compensation = 5000
	summary := SummarizeSettlements([]IssuedSettlement{charged, issued("A", "ISSUED", 3000, 0, false)})
	if summary.Totals.Compensation != 5000 || summary.Totals.AmountDue != 10000 || summary.Partners[0].Compensation != 5000 {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestFR_RPT_06_AgeBucketsByDaysLate(t *testing.T) {
	cases := []struct {
		daysToDue  int64
		isDisputed bool
		want       string
	}{
		{0, false, AgingNotDue},
		{-1, false, AgingWeek},
		{-7, false, AgingWeek},
		{-8, false, AgingMonth},
		{-30, false, AgingMonth},
		{-31, false, AgingOlder},
		{-40, true, AgingDisputed},
	}
	for _, tc := range cases {
		buckets := AgeBuckets([]OpenSettlement{{Unpaid: 100, DaysToDue: tc.daysToDue, IsDisputed: tc.isDisputed}})
		if len(buckets) != len(agingOrder) {
			t.Fatalf("buckets = %+v", buckets)
		}
		for index, bucket := range buckets {
			want := CountAmount{}
			if bucket.Bucket == tc.want {
				want = CountAmount{Count: 1, Amount: 100}
			}
			if bucket.Bucket != agingOrder[index] || bucket.CountAmount != want {
				t.Errorf("days %d: bucket %+v", tc.daysToDue, bucket)
			}
		}
	}
}
