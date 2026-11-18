package domain

import (
	"strings"
	"testing"
)

func validAddress() DeliveryAddress {
	return DeliveryAddress{
		Label: " Rumah ", Recipient: "  Anton   Wijaya ", Phone: "0812 3456 7891",
		Address: "Jl. Pandanaran 12, RT 02 RW 05", CityCode: "33.74", PostalCode: "50134",
	}
}

func TestFR_AUTH_07_NormalizeDeliveryAddress(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*DeliveryAddress)
		want   []FieldError
	}{
		{"alamat lengkap sah dan nomor menjadi 62", func(*DeliveryAddress) {}, []FieldError{}},
		{"kode pos boleh kosong", func(a *DeliveryAddress) { a.PostalCode = "" }, []FieldError{}},
		{"kode pos 4 angka ditolak POSTAL_CODE_INVALID", func(a *DeliveryAddress) { a.PostalCode = "5013" }, []FieldError{{"postal_code", CodePostalCodeInvalid}}},
		{"label kosong ditolak REQUIRED", func(a *DeliveryAddress) { a.Label = "  " }, []FieldError{{"label", CodeRequired}}},
		{"label lebih dari 30 karakter ditolak TEXT_TOO_LONG", func(a *DeliveryAddress) { a.Label = strings.Repeat("a", 31) }, []FieldError{{"label", CodeTextTooLong}}},
		{"alamat lebih dari 200 karakter ditolak TEXT_TOO_LONG", func(a *DeliveryAddress) { a.Address = strings.Repeat("a", 201) }, []FieldError{{"address", CodeTextTooLong}}},
		{"nomor penerima bukan Indonesia ditolak WHATSAPP_INVALID", func(a *DeliveryAddress) { a.Phone = "+1 202 555 0100" }, []FieldError{{"phone", CodeWhatsAppInvalid}}},
		{"nama penerima satu huruf ditolak NAME_INVALID", func(a *DeliveryAddress) { a.Recipient = "A" }, []FieldError{{"recipient", CodeNameInvalid}}},
		{"kota kosong ditolak REQUIRED", func(a *DeliveryAddress) { a.CityCode = "" }, []FieldError{{"city_code", CodeRequired}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := validAddress()
			tc.mutate(&raw)
			_, fields := NormalizeDeliveryAddress(raw)
			assertFields(t, fields, tc.want)
		})
	}
}

func TestFR_AUTH_07_DeliveryAddressNormalized(t *testing.T) {
	address, fields := NormalizeDeliveryAddress(validAddress())
	want := DeliveryAddress{
		Label: "Rumah", Recipient: "Anton Wijaya", Phone: "6281234567891",
		Address: "Jl. Pandanaran 12, RT 02 RW 05", CityCode: "33.74", PostalCode: "50134",
	}
	if len(fields) != 0 || address != want {
		t.Fatalf("want %+v, got %+v %v", want, address, fields)
	}
}
