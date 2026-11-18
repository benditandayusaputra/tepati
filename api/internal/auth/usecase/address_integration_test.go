//go:build integration

package usecase_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
)

const maxDeliveryAddresses = 5

func homeAddress(label string) domain.DeliveryAddress {
	return domain.DeliveryAddress{
		Label: label, Recipient: "Anton Wijaya", Phone: "0812 3456 7891",
		Address: "Jl. Pandanaran 12, RT 02 RW 05", CityCode: "33.74", PostalCode: "50134",
	}
}

func (h *harness) addAddress(principal usecase.Principal, label string) uuid.UUID {
	h.t.Helper()
	id, err := h.service.AddDeliveryAddress(h.ctx, principal, homeAddress(label))
	if err != nil {
		h.t.Fatal(err)
	}
	return id
}

func (h *harness) addresses(principal usecase.Principal) []usecase.DeliveryAddressRecord {
	h.t.Helper()
	records, err := h.service.DeliveryAddresses(h.ctx, principal.UserID)
	if err != nil {
		h.t.Fatal(err)
	}
	return records
}

func TestFR_AUTH_07_DeliveryAddressSavedWithCityName(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	h.addAddress(principal, "Rumah")
	records := h.addresses(principal)
	if len(records) != 1 || records[0].Address.Phone != "6281234567891" || records[0].CityName != "Kota Semarang" {
		t.Fatalf("got %+v", records)
	}
}

func TestFR_AUTH_07_SixthDeliveryAddressRejected(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	ids := []uuid.UUID{}
	for index := range maxDeliveryAddresses {
		ids = append(ids, h.addAddress(principal, fmt.Sprintf("Alamat %d", index+1)))
	}
	_, err := h.service.AddDeliveryAddress(h.ctx, principal, homeAddress("Keenam"))
	expectError(t, err, domain.ErrAddressLimitReached)
	if err := h.service.RemoveDeliveryAddress(h.ctx, principal, ids[0]); err != nil {
		t.Fatal(err)
	}
	h.addAddress(principal, "Keenam")
	if got := len(h.addresses(principal)); got != maxDeliveryAddresses {
		t.Fatalf("want %d addresses, got %d", maxDeliveryAddresses, got)
	}
}

func TestFR_AUTH_07_UnknownCityIsFieldError(t *testing.T) {
	h := newHarness(t)
	principal := h.principal(h.register("anton@contoh.id").Tokens)
	address := homeAddress("Rumah")
	address.CityCode = "99.99"
	_, err := h.service.AddDeliveryAddress(h.ctx, principal, address)
	expectField(t, err, "city_code", domain.CodeOptionUnknown)
	if got := len(h.addresses(principal)); got != 0 {
		t.Fatalf("want nothing stored, got %d", got)
	}
}

func TestBR_AUTHZ_02_OtherUsersAddressIsNotFound(t *testing.T) {
	h := newHarness(t)
	owner := h.principal(h.register("anton@contoh.id").Tokens)
	other := h.principal(h.register("budi@contoh.id").Tokens)
	id := h.addAddress(owner, "Rumah")
	expectError(t, h.service.RemoveDeliveryAddress(h.ctx, other, id), domain.ErrNotFound)
	if len(h.addresses(owner)) != 1 || len(h.addresses(other)) != 0 {
		t.Fatal("want the owner's address kept and the other list empty")
	}
}
