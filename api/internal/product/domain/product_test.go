package domain

import (
	"testing"
)

func TestBR_PRD_01_SKUFromName(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Roti Manis", "ROT"},
		{"  ke ripik pedas", "KER"},
		{"77 Es", "PRD"},
		{"Es Jeruk", "ESJ"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SKUPrefix(tc.name); got != tc.want {
				t.Fatalf("SKUPrefix(%q) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
	if got := FormatSKU("ROT", 1); got != "ROT-0001" {
		t.Fatalf("FormatSKU = %q, want ROT-0001", got)
	}
}

func TestBR_PRD_05_PerishableFoodWithShortShelfLife(t *testing.T) {
	three, four := 3, 4
	cases := []struct {
		name      string
		isFood    bool
		shelfLife *int
		want      bool
	}{
		{"pangan tiga hari mudah basi", true, &three, true},
		{"pangan empat hari tidak", true, &four, false},
		{"bukan pangan tidak", false, &three, false},
		{"tanpa masa simpan tidak", true, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPerishable(tc.isFood, tc.shelfLife); got != tc.want {
				t.Fatalf("IsPerishable = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFR_PRD_01_DraftValidation(t *testing.T) {
	retail, deposit := int64(2000), int64(2500)
	_, errors := NormalizeDraft(Draft{
		Name: "R", SKU: "x", Unit: "", SuggestedRetail: &retail, SuggestedDeposit: &deposit,
	})
	codes := map[string]string{}
	for _, field := range errors {
		codes[field.Field] = field.Code
	}
	want := map[string]string{
		"name": "NAME_INVALID", "sku": "SKU_FORMAT", "category_code": "REQUIRED", "unit": "REQUIRED",
		"suggested_deposit_price": "DEPOSIT_ABOVE_RETAIL",
	}
	for field, code := range want {
		if codes[field] != code {
			t.Errorf("field %s = %q, want %q", field, codes[field], code)
		}
	}
}
