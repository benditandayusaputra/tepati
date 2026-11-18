package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func line(gross, store int64) Totals {
	return Totals{Gross: gross, Store: store, Consignor: gross - store}
}

func TestBR_STL_04_Table14_5(t *testing.T) {
	keripik := line(405000, kernel.CommissionOf(405000, 2000))
	kueBawang := line(67500, kernel.CommissionOf(67500, 1750))
	sambal := line(350000, 350000-280000)
	roti := line(36000, 36000-31500)
	if kueBawang.Store != 11813 || kueBawang.Consignor != 55687 {
		t.Fatalf("kue bawang = %+v", kueBawang)
	}
	total := Sum([]Totals{keripik, kueBawang, sambal, roti})
	want := Totals{Gross: 858500, Store: 167313, Consignor: 691187}
	if total != want {
		t.Fatalf("total = %+v, want %+v", total, want)
	}
}

func TestBR_STL_06_08_09_CashRoundingCases(t *testing.T) {
	const due = 55687
	overpaid, err := CheckPayment(Payment{Remaining: due, Amount: 55700, Method: MethodCash})
	if err != nil || overpaid.Overpaid != 13 {
		t.Fatalf("cash 55.700: overpaid %d err %v", overpaid.Overpaid, err)
	}
	if status := StatusFor(55700, due); status != StatusPaid {
		t.Fatalf("status = %s", status)
	}
	if _, err := CheckPayment(Payment{Remaining: due, Amount: 55500, Method: MethodCash}); err != nil {
		t.Fatal(err)
	}
	if !CanWriteOff(due-55500) || StatusFor(55500+187, due) != StatusPaid {
		t.Fatal("sisa Rp187 harus bisa ditutup")
	}
	_, err = CheckPayment(Payment{Remaining: due, Amount: 55700, Method: "BANK_TRANSFER", HasProof: true})
	var rule kernel.RuleError
	if !errors.As(err, &rule) || rule.Code != "PAYMENT_EXCEEDS_REMAINING" || rule.Params["Rp"] != "Rp55.687" {
		t.Fatalf("transfer 55.700 err = %v", err)
	}
}

func TestBR_STL_05_CreditNeverMakesBillNegative(t *testing.T) {
	bill := BillOf(Totals{Gross: 2000, Store: 250, Consignor: 1750}, 0, 5000)
	if bill.AmountDue != 0 || bill.CreditApplied != 1750 {
		t.Fatalf("bill = %+v", bill)
	}
	partial := BillOf(Totals{Gross: 36000, Store: 4500, Consignor: 31500}, 10000, 13)
	if partial.AmountDue != 41487 {
		t.Fatalf("bill with charges and credit = %+v", partial)
	}
}

func TestBR_STL_06_TransferNeedsProof(t *testing.T) {
	_, err := CheckPayment(Payment{Remaining: 1000, Amount: 1000, Method: "BANK_TRANSFER", NeedProof: true})
	if !errors.Is(err, ErrProofRequired) {
		t.Fatalf("err = %v", err)
	}
	if _, err := CheckPayment(Payment{Remaining: 1000, Amount: 0, Method: MethodCash}); err == nil {
		t.Fatal("zero payment must fail")
	}
	if _, err := CheckPayment(Payment{Remaining: -13, Amount: 1, Method: MethodCash}); !errors.Is(err, ErrExceedsRemaining) {
		t.Fatalf("cash tolerance must not apply when nothing remains, err = %v", err)
	}
}

func TestBR_STL_14_PeriodBoundariesPerZone(t *testing.T) {
	zones := []string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"}
	for _, name := range zones {
		zone, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal(err)
		}
		monday := time.Date(2026, 12, 7, 0, 10, 0, 0, zone)
		period, isClosed := ClosedPeriod(PeriodRule{Schedule: ScheduleWeekly}, monday, zone)
		if !isClosed || !period.Start.Equal(time.Date(2026, 11, 30, 0, 0, 0, 0, zone)) || period.End.After(time.Date(2026, 12, 7, 0, 0, 0, 0, zone)) {
			t.Fatalf("%s weekly period = %+v", name, period)
		}
		if _, isClosed := ClosedPeriod(PeriodRule{Schedule: ScheduleWeekly}, monday.Add(-time.Hour), zone); isClosed {
			t.Fatalf("%s Sunday night must not close the week", name)
		}
		first := time.Date(2027, 1, 1, 0, 10, 0, 0, zone)
		month, isClosed := ClosedPeriod(PeriodRule{Schedule: ScheduleMonthly}, first, zone)
		if !isClosed || !month.Start.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, zone)) {
			t.Fatalf("%s monthly period = %+v", name, month)
		}
	}
}

func TestBR_STL_14_WeeklyClosesOnlyInMidnightRun(t *testing.T) {
	zone, _ := time.LoadLocation("Asia/Makassar")
	mondayMorning := time.Date(2026, 12, 7, 7, 10, 0, 0, zone)
	if _, isClosed := ClosedPeriod(PeriodRule{Schedule: ScheduleWeekly}, mondayMorning, zone); isClosed {
		t.Fatal("hourly run after midnight must not close the week again")
	}
}

func TestBR_STL_14_DailyClosesAtCutoffHour(t *testing.T) {
	cases := []struct {
		name     string
		zone     string
		cutoff   int
		now      time.Time
		isClosed bool
		start    time.Time
	}{
		{"tutup buku pukul 07.00 WIB", "Asia/Jakarta", 7 * 60, time.Date(2026, 12, 7, 7, 10, 0, 0, time.FixedZone("WIB", 7*3600)), true, time.Date(2026, 12, 6, 7, 0, 0, 0, time.FixedZone("WIB", 7*3600))},
		{"tengah malam WIT", "Asia/Jayapura", 0, time.Date(2026, 12, 7, 0, 10, 0, 0, time.FixedZone("WIT", 9*3600)), true, time.Date(2026, 12, 6, 0, 0, 0, 0, time.FixedZone("WIT", 9*3600))},
		{"jam lain tidak menutup", "Asia/Jakarta", 7 * 60, time.Date(2026, 12, 7, 8, 10, 0, 0, time.FixedZone("WIB", 7*3600)), false, time.Time{}},
		{"jam UTC yang sama bukan jam lokal", "Asia/Makassar", 7 * 60, time.Date(2026, 12, 7, 7, 10, 0, 0, time.UTC), false, time.Time{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			zone, err := time.LoadLocation(c.zone)
			if err != nil {
				t.Fatal(err)
			}
			period, isClosed := ClosedPeriod(PeriodRule{Schedule: ScheduleDaily, CutoffMinute: c.cutoff}, c.now, zone)
			if isClosed != c.isClosed {
				t.Fatalf("isClosed = %v", isClosed)
			}
			if c.isClosed && (!period.Start.Equal(c.start) || !period.End.Equal(c.start.AddDate(0, 0, 1))) {
				t.Fatalf("period = %+v", period)
			}
		})
	}
}

func TestFR_STL_03_DueDateAndOverdue(t *testing.T) {
	zone, _ := time.LoadLocation("Asia/Jayapura")
	issued := time.Date(2026, 12, 7, 15, 30, 0, 0, time.UTC)
	due := DueDate(issued, zone, 3)
	if !due.Equal(time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("due = %v", due)
	}
	if IsOverdue(StatusIssued, due, time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC), zone) {
		t.Fatal("due day itself is not overdue")
	}
	if !IsOverdue(StatusIssued, due, time.Date(2026, 12, 11, 16, 0, 0, 0, time.UTC), zone) {
		t.Fatal("next local day is overdue")
	}
}
