package domain

import (
	"slices"
	"strings"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

func pointer[T any](value T) *T {
	return &value
}

func roti(deposit int64) Item {
	return Item{
		ProductKey: "roti", ProductName: "Roti Manis", SKU: "ROT-0001", Unit: "bungkus", ShelfLifeDays: pointer(2),
		PricingModel: ModelFixedDeposit, RetailPrice: 2000, DepositPrice: pointer(deposit),
	}
}

func baseTerms() Terms {
	return Terms{
		SettlementSchedule: ScheduleOnCount, CountRhythm: RhythmDaily, NoticeCutoffDays: 1,
		NoticeCutoffMinutes: DefaultCutoffMinute, FailedDeliveryFee: DefaultFailedFee,
		StandingWeekdays: []int{1, 2, 3, 4, 5, 6}, StandingWindow: &Window{Start: 390, End: 450},
	}
}

func TestFR_AGR_02_UnitSharesPerModel(t *testing.T) {
	keripik := Item{PricingModel: ModelCommission, RetailPrice: 22500, CommissionBPS: pointer(1750)}
	cases := []struct {
		name string
		item Item
		qty  int
		want Shares
	}{
		{"harga setor roti", roti(1750), 18, Shares{Gross: 36000, Store: 4500, Consignor: 31500}},
		{"komisi dibulatkan setengah ke atas", keripik, 3, Shares{Gross: 67500, Store: 11813, Consignor: 55687}},
		{"setor sama dengan harga jual", roti(2000), 1, Shares{Gross: 2000, Store: 0, Consignor: 2000}},
		{"jumlah nol", roti(1750), 0, Shares{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SharesOf(tc.item, tc.qty); got != tc.want {
				t.Fatalf("SharesOf = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestBR_AGR_01_ItemLimits(t *testing.T) {
	cases := []struct {
		name string
		item Item
		code string
	}{
		{"setor melebihi harga jual", roti(2500), "DEPOSIT_ABOVE_RETAIL"},
		{"komisi lebih dari 50 persen", Item{ProductKey: "k", PricingModel: ModelCommission, RetailPrice: 1000, CommissionBPS: pointer(5001)}, "COMMISSION_RANGE"},
		{"harga di atas seratus juta", Item{ProductKey: "k", PricingModel: ModelCommission, RetailPrice: 100_000_001, CommissionBPS: pointer(10)}, "PRICE_RANGE"},
		{"model tidak dikenal", Item{ProductKey: "k", PricingModel: "SEWA_RAK", RetailPrice: 1000}, "OPTION_UNKNOWN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errors := ValidateItems([]Item{tc.item})
			if !slices.ContainsFunc(errors, func(field kernel.FieldError) bool { return field.Code == tc.code }) {
				t.Fatalf("errors = %v, want code %s", errors, tc.code)
			}
		})
	}
}

func TestBR_AGR_TermsCutoffOptions(t *testing.T) {
	cases := []struct {
		name    string
		days    int
		minutes int
		isValid bool
	}{
		{"H-1 pukul 17.00", 1, 1020, true},
		{"H-1 pukul 12.00", 1, 720, true},
		{"H-1 pukul 20.00", 1, 1200, true},
		{"H-1 pukul 21.00 ditolak", 1, 1260, false},
		{"H-2 pukul 17.00", 2, 1020, true},
		{"H-2 pukul 12.00 ditolak", 2, 720, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			terms := baseTerms()
			terms.NoticeCutoffDays, terms.NoticeCutoffMinutes = tc.days, tc.minutes
			isValid := len(ValidateTerms(terms)) == 0
			if isValid != tc.isValid {
				t.Fatalf("valid = %v, want %v", isValid, tc.isValid)
			}
		})
	}
}

func TestFR_DOC_03_BR_AGR_06_SummaryShowsCutoffAndFailedFee(t *testing.T) {
	text := BuildAgreementText(baseTerms(), []Item{roti(1750)})
	joined := strings.Join(text.Summary, "\n")
	for _, want := range []string{"H-1 pukul 17.00", "Rp10.000 per kejadian", "Senin sampai Sabtu pukul 06.30 sampai 07.30", "Roti Manis Rp1.750"} {
		if !strings.Contains(joined, want) {
			t.Errorf("summary missing %q:\n%s", want, joined)
		}
	}
	if len(text.Summary) < 5 || len(text.Summary) > 8 {
		t.Fatalf("summary has %d points, want 5 to 8", len(text.Summary))
	}
	if len(text.Clauses) != 19 {
		t.Fatalf("clauses = %d, want 19", len(text.Clauses))
	}
	if !strings.Contains(strings.Join(text.Clauses[2].Paragraphs, " "), "Contoh bila terjual 10: omzet Rp20.000") {
		t.Fatalf("price clause misses the sold-10 example: %v", text.Clauses[2].Paragraphs)
	}
}

func TestFR_PRP_06_RevisionDiffMarksChangedRows(t *testing.T) {
	previous, next := baseTerms(), baseTerms()
	next.PaymentTermDays = 3
	changes := ChangedItems([]Item{roti(1800)}, []Item{roti(1750)})
	if len(changes) != 1 || !slices.Equal(changes[0].Fields, []string{"deposit_price"}) {
		t.Fatalf("item changes = %+v", changes)
	}
	if got := ChangedTerms(previous, next); !slices.Equal(got, []string{"payment_term_days"}) {
		t.Fatalf("term changes = %v", got)
	}
}

func TestBR_PRP_02_OnlyAwaitingPartyResponds(t *testing.T) {
	turn := Turn{Status: StatusOpen, AwaitingOrgKey: "toko", AuthorOrgKey: "penitip"}
	if err := turn.EnsureCanRespond("penitip"); err == nil {
		t.Fatal("author must not accept own revision")
	}
	if err := turn.EnsureCanRespond("toko"); err != nil {
		t.Fatalf("awaiting party should respond: %v", err)
	}
	decided := Turn{Status: StatusAccepted, AwaitingOrgKey: "toko"}
	if err := decided.EnsureCanRespond("toko"); err == nil {
		t.Fatal("decided proposal must reject responses")
	}
}

func TestBR_NED_02_MessageRejectsContacts(t *testing.T) {
	cases := map[string]bool{
		"Halo Bu, roti kami awet dua hari.": false,
		"Hubungi 0812 3456 7890 ya":         true,
		"lihat https://contoh.id":           true,
		"Harga Rp2.000 per bungkus":         false,
	}
	for message, want := range cases {
		if got := MessageHasContact(message); got != want {
			t.Errorf("MessageHasContact(%q) = %v, want %v", message, got, want)
		}
	}
}
