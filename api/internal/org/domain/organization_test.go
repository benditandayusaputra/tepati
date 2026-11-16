package domain

import (
	"math"
	"testing"
	"time"
)

func TestBR_ORG_02_SlugFromName(t *testing.T) {
	cases := map[string]string{
		"Warung Bu Sri":            "warung-bu-sri",
		"  Roti Mas Anton!! ":      "roti-mas-anton",
		"Kue & Bolu Dewi (Malang)": "kue-bolu-dewi-malang",
		"Kafé Ñoño":                "kaf-o-o",
		"!!!":                      "usaha",
	}
	for name, want := range cases {
		if got := Slugify(name); got != want {
			t.Errorf("%q: want %q, got %q", name, want, got)
		}
	}
}

func TestBR_ORG_02_ClashingSlugGetsSuffix(t *testing.T) {
	cases := []struct {
		taken []string
		want  string
	}{
		{nil, "warung-sri"},
		{[]string{"warung-sri"}, "warung-sri-2"},
		{[]string{"warung-sri", "warung-sri-2", "warung-sri-3"}, "warung-sri-4"},
		{[]string{"warung-sri-2"}, "warung-sri"},
	}
	for _, tc := range cases {
		if got := AvailableSlug("warung-sri", tc.taken); got != tc.want {
			t.Errorf("%v: want %q, got %q", tc.taken, tc.want, got)
		}
	}
}

func TestBR_ORG_03_PublicLocation(t *testing.T) {
	exact := Coordinates{Latitude: -7.966612, Longitude: 112.632632}
	if PublicLocation(TypeStore, exact) != exact {
		t.Fatal("want store public location equal to exact")
	}
	for _, orgType := range []Type{TypeConsignor, TypeJastiper} {
		public := PublicLocation(orgType, exact)
		if public == exact {
			t.Fatalf("%s: want rounded location", orgType)
		}
		if distanceMeters(exact, public) > 400 {
			t.Fatalf("%s: rounded too far, %.0f m", orgType, distanceMeters(exact, public))
		}
		if PublicLocation(orgType, Coordinates{-7.9667, 112.6327}) != public {
			t.Fatalf("%s: nearby points must share one grid cell", orgType)
		}
	}
}

func distanceMeters(a, b Coordinates) float64 {
	const metersPerDegree = 111_320
	dy := (a.Latitude - b.Latitude) * metersPerDegree
	dx := (a.Longitude - b.Longitude) * metersPerDegree * math.Cos(a.Latitude*math.Pi/180)
	return math.Hypot(dx, dy)
}

func TestFR_ORG_03_CoordinatesMustBeInIndonesia(t *testing.T) {
	if !(Coordinates{-2.5337, 140.7181}).IsInIndonesia() || (Coordinates{1.3521, 103.8198 + 40}).IsInIndonesia() {
		t.Fatal("unexpected bounds result")
	}
}

func TestFR_ORG_01_BaseProfileValidation(t *testing.T) {
	valid := BaseProfile{Name: " Warung  Bu Sri ", WhatsApp: "0812-3456-7890", Address: "Jl. Kawi 3", ProvinceCode: "35", CityCode: "35.73", District: "Klojen"}
	normalized, errors := NormalizeBaseProfile(valid)
	if len(errors) != 0 || normalized.Name != "Warung Bu Sri" || normalized.WhatsApp != "6281234567890" {
		t.Fatalf("unexpected %+v %v", normalized, errors)
	}
	invalid := valid
	invalid.CityCode = "36.01"
	invalid.Name = "W"
	if _, errors := NormalizeBaseProfile(invalid); len(errors) != 2 {
		t.Fatalf("want name and city errors, got %v", errors)
	}
}

func TestBR_ORG_05_ListingBlockersPerType(t *testing.T) {
	ready := ProfileFacts{IsOwnerVerified: true, HasName: true, HasCity: true, HasLocation: true}
	store := ready
	store.Type = TypeStore
	if got := ListingBlockers(store); len(got) != 2 {
		t.Fatalf("want store kind and category blockers, got %v", got)
	}
	store.HasStoreKind, store.AcceptedCategories = true, 1
	if got := ListingBlockers(store); len(got) != 0 {
		t.Fatalf("want listable store, got %v", got)
	}
	consignor := ready
	consignor.Type = TypeConsignor
	if got := ListingBlockers(consignor); len(got) != 1 || got[0] != "satu produk aktif" {
		t.Fatalf("want product blocker, got %v", got)
	}
	jastiper := ready
	jastiper.Type, jastiper.IsOwnerVerified, jastiper.PaymentMethods = TypeJastiper, false, 1
	if got := ListingBlockers(jastiper); len(got) != 1 || got[0] != "verifikasi email" {
		t.Fatalf("want verification blocker, got %v", got)
	}
}

func TestFR_ORG_10_CompletenessMeter(t *testing.T) {
	facts := ProfileFacts{Type: TypeJastiper, HasName: true, HasCity: true, PaymentMethods: 1}
	got := ProfileCompleteness(facts)
	if got.Total != 8 || got.Done != 3 || len(got.Missing) != 5 {
		t.Fatalf("unexpected completeness %+v", got)
	}
}

func TestEC_29_AND_BR_ORG_09_CoolingPeriodAfterAccountChange(t *testing.T) {
	changedAt := time.Date(2026, 12, 9, 7, 0, 0, 0, time.UTC)
	until := CoolingUntil(PaymentBankTransfer, changedAt)
	if !IsCooling(until, changedAt.Add(2*time.Hour)) {
		t.Fatal("EC-29: want cooling warning 2 hours after change")
	}
	if IsCooling(until, changedAt.Add(24*time.Hour)) {
		t.Fatal("want cooling to end after 24 hours")
	}
	if CoolingUntil(PaymentCash, changedAt) != nil {
		t.Fatal("cash has no account to cool down")
	}
}

func TestFR_ORG_08_PaymentMethodValidation(t *testing.T) {
	bank, errors := NormalizePaymentMethod(PaymentMethodInput{Kind: PaymentBankTransfer, BankName: "BRI", AccountNumber: "0123-4567-89", AccountHolder: " Anton  Wijaya "})
	if len(errors) != 0 || bank.AccountNumber != "0123456789" || bank.AccountHolder != "Anton Wijaya" {
		t.Fatalf("unexpected %+v %v", bank, errors)
	}
	if _, errors := NormalizePaymentMethod(PaymentMethodInput{Kind: PaymentQRIS}); len(errors) != 2 {
		t.Fatalf("want qris image and holder errors, got %v", errors)
	}
	if _, errors := NormalizePaymentMethod(PaymentMethodInput{Kind: "CEK"}); len(errors) != 1 {
		t.Fatalf("want unknown method, got %v", errors)
	}
}

func TestBR_ORG_10_AND_11_HolderNameAndMasking(t *testing.T) {
	if HolderDiffersFromBusiness("anton wijaya", "Roti Mas Anton", "Anton Wijaya") {
		t.Fatal("holder equal to owner must not warn")
	}
	if !HolderDiffersFromBusiness("Budi", "Roti Mas Anton", "Anton Wijaya") {
		t.Fatal("different holder must warn")
	}
	if MaskAccountNumber("0123456789") != "•••• 6789" {
		t.Fatalf("got %q", MaskAccountNumber("0123456789"))
	}
}

func TestFR_ORG_05_TO_07_TypeProfiles(t *testing.T) {
	minimum, maximum := 1000, 2500
	store := StoreProfile{StoreKind: "WARUNG", AcceptedModels: []string{"COMMISSION"}, CommissionMinBPS: &minimum, CommissionMaxBPS: &maximum, AcceptedCategoryCodes: []string{"ROTI_KUE_BASAH"}}
	if errors := ValidateStoreProfile(store, []string{"ROTI_KUE_BASAH"}); len(errors) != 0 {
		t.Fatalf("unexpected %v", errors)
	}
	maximum = 6000
	store.StoreKind = "MALL"
	if errors := ValidateStoreProfile(store, []string{"ROTI_KUE_BASAH"}); len(errors) != 2 {
		t.Fatalf("want kind and commission errors, got %v", errors)
	}
	radius := 150
	if errors := ValidateConsignorProfile(ConsignorProfile{DeliveryRadiusKm: &radius, DeliveryWeekdays: []int{1, 7}}); len(errors) != 2 {
		t.Fatalf("want radius and weekday errors, got %v", errors)
	}
	if errors := ValidateJastiperProfile(JastiperProfile{Categories: []string{"X"}}, []string{"MINUMAN"}); len(errors) != 2 {
		t.Fatalf("want home city and category errors, got %v", errors)
	}
}
