package domain

import (
	"reflect"
	"testing"
	"time"
)

var agingAsOf = time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

func on(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
}

func akFifteenLines(account string, isDebit bool) []OpenItemLine {
	side := func(party string, date time.Time, increase int64) OpenItemLine {
		kind := PartyPartner
		if party == "" {
			kind = PartyNone
		}
		line := OpenItemLine{Account: account, PartyKey: party, PartyKind: kind, Date: date}
		if (increase > 0) == isDebit {
			line.Debit = abs(increase)
		} else {
			line.Credit = abs(increase)
		}
		return line
	}
	return []OpenItemLine{
		side("", on(time.August, 31), 12_000),
		side("sri", on(time.September, 1), 31_500),
		side("sri", on(time.September, 15), 20_000),
		side("sri", on(time.September, 20), -31_500),
		side("darto", on(time.October, 1), 5_000),
		side("darto", on(time.October, 10), -10_000),
		side("sri", on(time.November, 5), 10_000),
	}
}

func abs(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func TestAK_15_ReceivableAgingFirstInFirstOut(t *testing.T) {
	accounts := AgeOpenItems(akFifteenLines(StoreReceivable, true), agingAsOf)
	if len(accounts) != 1 || accounts[0].Code != StoreReceivable || accounts[0].Total != 37_000 {
		t.Fatalf("accounts = %+v", accounts)
	}
	if want := []int64{5_000, 0, 20_000, 12_000}; !reflect.DeepEqual(accounts[0].Buckets, want) {
		t.Fatalf("buckets = %v, want %v", accounts[0].Buckets, want)
	}
	parties := accounts[0].Parties
	if parties[0].Key != "sri" || parties[0].Total != 30_000 || !reflect.DeepEqual(parties[0].Buckets, []int64{10_000, 0, 20_000, 0}) {
		t.Fatalf("sri = %+v", parties[0])
	}
	if parties[0].OldestDate == nil || !parties[0].OldestDate.Equal(on(time.September, 15)) {
		t.Fatalf("oldest = %v", parties[0].OldestDate)
	}
	darto := parties[2]
	if darto.Key != "darto" || darto.Total != -5_000 || darto.Buckets[0] != -5_000 || darto.OldestDate != nil {
		t.Fatalf("darto = %+v", darto)
	}
}

func TestAK_15_PayableAgingMirrorsCreditSide(t *testing.T) {
	receivable := AgeOpenItems(akFifteenLines(StoreReceivable, true), agingAsOf)
	payable := AgeOpenItems(akFifteenLines(PayableToConsignor, false), agingAsOf)
	if len(payable) != 1 || payable[0].Total != receivable[0].Total || !reflect.DeepEqual(payable[0].Buckets, receivable[0].Buckets) {
		t.Fatalf("payable = %+v", payable)
	}
}

func TestAK_15_BucketTotalsEqualBalance(t *testing.T) {
	accounts := AgeOpenItems(akFifteenLines(StoreReceivable, true), agingAsOf)
	var bucketSum int64
	for _, amount := range accounts[0].Buckets {
		bucketSum += amount
	}
	if bucketSum != accounts[0].Total {
		t.Fatalf("buckets %d != total %d", bucketSum, accounts[0].Total)
	}
	totals := AgingTotalsOf(accounts, []AgingAccount{})
	if totals.Receivables != 37_000 || totals.ReceivablesOverSecond != 32_000 || totals.Payables != 0 {
		t.Fatalf("totals = %+v", totals)
	}
	closed := AgeOpenItems([]OpenItemLine{
		{Account: StoreReceivable, PartyKey: "a", Date: on(time.October, 1), Debit: 100},
		{Account: StoreReceivable, PartyKey: "a", Date: on(time.October, 2), Credit: 100},
	}, agingAsOf)
	if len(closed) != 0 {
		t.Fatalf("closed = %+v", closed)
	}
}

func TestAK_15_PartyKeyByPartnershipOrOrder(t *testing.T) {
	cases := []struct {
		source            PartySource
		wantKey, wantKind string
	}{
		{PartySource{Account: StoreReceivable, PartnershipID: "p1"}, "p1", PartyPartner},
		{PartySource{Account: PayableToConsignor, PartnershipID: "p2"}, "p2", PartyPartner},
		{PartySource{Account: StoreReceivable}, "", PartyNone},
		{PartySource{Account: BuyerDeposits, SourceType: "JASTIP_PAYMENT", SourceNumber: "SBY-1124-01"}, "SBY-1124-01", PartyOrder},
		{PartySource{Account: BuyerReceivable, SourceType: "MANUAL", SourceNumber: "X"}, "", PartyNone},
		{PartySource{Account: AccountsPayable, PartnershipID: "p3"}, "", PartyNone},
	}
	for _, testCase := range cases {
		key, kind := PartyOf(testCase.source)
		if key != testCase.wantKey || kind != testCase.wantKind {
			t.Errorf("%+v = %s %s", testCase.source, key, kind)
		}
	}
	if !reflect.DeepEqual(ReceivableAccounts(RoleStore), []string{CreditAtConsignor}) {
		t.Fatalf("store receivables = %v", ReceivableAccounts(RoleStore))
	}
	if got := PayableAccounts(RoleJastiper); !reflect.DeepEqual(got, []string{"2101", "2104", "2105", "2106"}) {
		t.Fatalf("jastiper payables = %v", got)
	}
}
