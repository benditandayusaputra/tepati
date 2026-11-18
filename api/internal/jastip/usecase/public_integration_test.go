//go:build integration

package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func TestFR_PUB_04_JastiperProfileShowsTrustLimitAndOpenSessions(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	var slug string
	if err := h.pool.QueryRow(h.ctx, "SELECT slug FROM organizations WHERE type = 'JASTIPER'").Scan(&slug); err != nil {
		t.Fatal(err)
	}
	profile, err := h.jastip.Jastiper(h.ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Profile.Name != "Jastip Mbak Laras" || profile.Limit != 1_000_000 || len(profile.Sessions) != 1 {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestFR_PUB_06_OpenSessionListDropsSessionsPastDeadline(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	listed, err := h.jastip.OpenSessions(h.ctx, usecase.SessionFilter{})
	if err != nil || len(listed) != 1 || listed[0].Session.Code != h.code {
		t.Fatalf("listed = %+v, err = %v", listed, err)
	}
	h.clock.Set(jastipNow.Add(3 * time.Hour))
	listed, err = h.jastip.OpenSessions(h.ctx, usecase.SessionFilter{})
	if err != nil || len(listed) != 0 {
		t.Fatalf("after deadline listed = %+v, err = %v", listed, err)
	}
}

func TestBR_AUTHZ_02_SessionDetailIsNotFoundForOtherBusinesses(t *testing.T) {
	h := newHarness(t)
	h.openSession(caseJ1())
	outsider := usecase.Actor{UserID: h.seed.User("Dewi Lestari")}
	h.seed.Organization(testkit.Organization{Owner: outsider.UserID, Type: "CONSIGNOR", Name: "Kue Bolu Dewi", CityCode: testkit.CitySemarang})
	if _, _, err := h.jastip.SessionDetail(h.ctx, outsider, h.session); !errors.Is(err, kernel.ErrNotFound) {
		t.Fatalf("outsider err = %v, want not found", err)
	}
}
