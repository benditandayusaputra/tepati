package domain

import (
	"testing"
	"time"
)

func monthOf(year int, month time.Month) time.Time {
	return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
}

func revenuesOf(year int, amounts map[time.Month]int64) []MonthAmount {
	revenues := []MonthAmount{}
	for month, amount := range amounts {
		revenues = append(revenues, MonthAmount{Month: monthOf(year, month), Amount: amount})
	}
	return revenues
}

func TestAK_10_AND_EC_109_TaxYearIndividualCrossesThreshold(t *testing.T) {
	amounts := map[time.Month]int64{time.December: 45_000_000}
	for month := time.January; month <= time.November; month++ {
		amounts[month] = 470_000_000 / 11
	}
	amounts[time.January] += 470_000_000 % 11
	year := TaxYearOf(TaxYearInput{Form: TaxpayerIndividual, Year: 2026, CurrentMonth: monthOf(2027, time.January), Revenues: revenuesOf(2026, amounts)})
	december := year.Months[11]
	if december.CumulativeBefore != 470_000_000 || december.TaxableBase != 15_000_000 || december.Tax != 75_000 {
		t.Fatalf("december = %+v", december)
	}
	if year.Months[10].Tax != 0 || year.Months[10].Status != TaxStatusNoTax {
		t.Fatalf("november = %+v", year.Months[10])
	}
	if year.TotalTax != 75_000 || year.UnpaidTax != 75_000 || year.Cumulative != 515_000_000 {
		t.Fatalf("year = %+v", year)
	}
}

func TestBR_AKT_42_CumulativeExactlyAtThreshold(t *testing.T) {
	if base, tax := MonthTax(TaxpayerIndividual, 400_000_000, 100_000_000); base != 0 || tax != 0 {
		t.Fatalf("exactly at threshold = %d %d", base, tax)
	}
	if base, tax := MonthTax(TaxpayerIndividual, 500_000_000, 1_000_000); base != 1_000_000 || tax != 5_000 {
		t.Fatalf("after threshold = %d %d", base, tax)
	}
	if base, tax := MonthTax(TaxpayerSoleCompany, 0, 680_000); base != 680_000 || tax != 3_400 {
		t.Fatalf("sole company = %d %d", base, tax)
	}
	if base, tax := MonthTax(TaxpayerCooperative, 0, -5_000); base != 0 || tax != 0 {
		t.Fatalf("negative revenue = %d %d", base, tax)
	}
}

func TestEC_110_OtherFormNotEligible(t *testing.T) {
	year := TaxYearOf(TaxYearInput{Form: TaxpayerOther, Year: 2026, CurrentMonth: monthOf(2026, time.November), Revenues: revenuesOf(2026, map[time.Month]int64{time.October: 680_000})})
	if year.IsEligible || year.Notice != TaxNoticeNotEligible || len(year.Months) != 0 || year.TotalTax != 0 {
		t.Fatalf("year = %+v", year)
	}
	if base, tax := MonthTax(TaxpayerOther, 0, 680_000); base != 0 || tax != 0 {
		t.Fatalf("other = %d %d", base, tax)
	}
	cooperative := TaxYearOf(TaxYearInput{Form: TaxpayerCooperative, Year: 2026, CurrentMonth: monthOf(2026, time.March)})
	if cooperative.Notice != TaxNoticeCooperative || len(cooperative.Months) != 3 {
		t.Fatalf("cooperative = %+v", cooperative)
	}
}

func TestBR_AKT_43_RevenueLimitWarnings(t *testing.T) {
	cases := []struct {
		revenue    int64
		wantLimit  string
		wantPermil int64
	}{
		{3_835_000_000, LimitNone, 798},
		{3_840_000_000, LimitNear, 800},
		{4_800_000_000, LimitOver, 1000},
	}
	for _, testCase := range cases {
		year := TaxYearOf(TaxYearInput{Form: TaxpayerSoleCompany, Year: 2026, CurrentMonth: monthOf(2026, time.December), Revenues: revenuesOf(2026, map[time.Month]int64{time.March: testCase.revenue})})
		if year.Limit != testCase.wantLimit || year.LimitPermil != testCase.wantPermil {
			t.Errorf("%d = %s %d", testCase.revenue, year.Limit, year.LimitPermil)
		}
	}
}

func TestFR_AKT_21_MonthStatuses(t *testing.T) {
	paidOn := time.Date(2026, 9, 12, 0, 0, 0, 0, time.UTC)
	year := TaxYearOf(TaxYearInput{
		Form: TaxpayerSoleCompany, Year: 2026, CurrentMonth: monthOf(2026, time.November),
		Revenues: revenuesOf(2026, map[time.Month]int64{time.August: 100_000, time.September: 200_000, time.October: 680_000, time.November: 50_000}),
		Records: []TaxRecord{
			{Month: monthOf(2026, time.August), Tax: 500, IsPaid: true, PaidOn: &paidOn, PaidAmount: 500, NTPN: "0123456789ABCDEF"},
			{Month: monthOf(2026, time.September), Tax: 1_000},
		},
	})
	want := map[time.Month]string{
		time.July: TaxStatusNoTax, time.August: TaxStatusPaid, time.September: TaxStatusRecorded,
		time.October: TaxStatusUnrecorded, time.November: TaxStatusRunning,
	}
	for _, month := range year.Months {
		if expected, found := want[month.Month.Month()]; found && month.Status != expected {
			t.Errorf("%s = %s, want %s", month.Month.Month(), month.Status, expected)
		}
	}
	if len(year.Months) != 11 || year.Months[9].DueOn != time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("months = %d due %v", len(year.Months), year.Months[9].DueOn)
	}
	if year.TotalTax != 500+1_000+3_400 || year.UnpaidTax != 1_000+3_400 {
		t.Fatalf("totals = %d %d", year.TotalTax, year.UnpaidTax)
	}
}

func TestAK_16_TaxPaymentTrueUp(t *testing.T) {
	cases := []struct {
		name          string
		accrued, paid int64
		want          map[string]int64
	}{
		{"setor lebih", 3_400, 3_500, map[string]int64{TaxPayable: 3_400, IncomeTaxExpense: 100, Cash: -3_500}},
		{"setor kurang", 3_400, 3_300, map[string]int64{TaxPayable: 3_400, IncomeTaxExpense: -100, Cash: -3_300}},
		{"perkiraan dibalik", 0, 3_400, map[string]int64{IncomeTaxExpense: 3_400, Cash: -3_400}},
	}
	for _, testCase := range cases {
		lines := TaxPaymentJournal(testCase.accrued, testCase.paid, Cash).Lines()
		if err := Validate(lines); err != nil {
			t.Fatalf("%s: %v", testCase.name, err)
		}
		expectTotals(t, totals(lines), testCase.want)
	}
	expectTotals(t, totals(TaxEstimateJournal(3_400).Lines()), map[string]int64{IncomeTaxExpense: 3_400, TaxPayable: -3_400})
}

func TestBR_AKT_44_NTPNFormat(t *testing.T) {
	if ntpn, err := NTPNOf(" 0123456789abcdef "); err != nil || ntpn != "0123456789ABCDEF" {
		t.Fatalf("ntpn = %q %v", ntpn, err)
	}
	for _, raw := range []string{"0123456789ABCDE", "0123456789ABCDEFG", "0123456789ABCDE-"} {
		if _, err := NTPNOf(raw); !isInvalid(err, "NTPN_INVALID") {
			t.Errorf("%q err = %v", raw, err)
		}
	}
}

func TestBR_AKT_44_PaidOnAfterMonthAndNotFuture(t *testing.T) {
	month := monthOf(2026, time.October)
	today := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	cases := map[string]bool{"2026-10-31": false, "2026-11-01": true, "2026-11-18": true, "2026-11-19": false}
	for raw, want := range cases {
		paidOn, _ := time.Parse(time.DateOnly, raw)
		if got := PaidOnInRange(month, paidOn, today); got != want {
			t.Errorf("%s = %v, want %v", raw, got, want)
		}
	}
}
