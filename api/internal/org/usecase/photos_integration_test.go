//go:build integration

package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	filesdomain "github.com/benditandayusaputra/tepati/api/internal/files/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/domain"
	"github.com/benditandayusaputra/tepati/api/internal/org/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/testkit"
)

func (h *orgHarness) photo(actor usecase.Actor) uuid.UUID {
	h.t.Helper()
	fileID := h.seed.File(actor.UserID, filesdomain.PurposeOrgPhoto, filesdomain.SourceGallery)
	if err := h.service.AddPhoto(h.ctx, actor, fileID); err != nil {
		h.t.Fatalf("add photo: %v", err)
	}
	return fileID
}

func TestFR_ORG_05_StorePhotosStopAtFive(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	for range domain.MaxPhotos {
		h.photo(actor)
	}
	extra := h.seed.File(actor.UserID, filesdomain.PurposeOrgPhoto, filesdomain.SourceGallery)
	var validation domain.ValidationError
	if err := h.service.AddPhoto(h.ctx, actor, extra); !errors.As(err, &validation) {
		t.Fatalf("want TOO_MANY validation, got %v", err)
	}
}

func TestFR_ORG_05_RemovedPhotoFreesASlot(t *testing.T) {
	h := newOrgHarness(t)
	actor := h.owner("Sari")
	h.create(actor, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	first := h.photo(actor)
	second := h.photo(actor)
	if err := h.service.RemovePhoto(h.ctx, actor, first); err != nil {
		t.Fatalf("remove photo: %v", err)
	}
	third := h.photo(actor)
	mine, err := h.service.Mine(h.ctx, actor)
	if err != nil || len(mine.Photos) != 2 || mine.Photos[0] == first || mine.Photos[1] == first {
		t.Fatalf("want photos %v and %v, got %v err=%v", second, third, mine.Photos, err)
	}
}

func TestFR_ORG_05_OtherBusinessCannotRemovePhoto(t *testing.T) {
	h := newOrgHarness(t)
	owner := h.owner("Sari")
	h.create(owner, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	photoID := h.photo(owner)
	intruder := h.owner("Budi")
	h.create(intruder, domain.TypeStore, "Warung Pak Budi", testkit.CitySemarang)
	if err := h.service.RemovePhoto(h.ctx, intruder, photoID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := h.service.RemovePhoto(h.ctx, owner, photoID); err != nil {
		t.Fatalf("owner remove: %v", err)
	}
}

func TestBR_ORG_06_LogoFromAnotherAccountIsRejected(t *testing.T) {
	h := newOrgHarness(t)
	owner := h.owner("Sari")
	h.create(owner, domain.TypeStore, "Warung Bu Sari", testkit.CitySemarang)
	stranger := h.owner("Budi")
	logo := h.seed.File(stranger.UserID, filesdomain.PurposeOrgLogo, filesdomain.SourceGallery)
	var validation domain.ValidationError
	if err := h.service.SetLogo(h.ctx, owner, logo); !errors.As(err, &validation) {
		t.Fatalf("want FILE_PURPOSE validation, got %v", err)
	}
	own := h.seed.File(owner.UserID, filesdomain.PurposeOrgLogo, filesdomain.SourceGallery)
	if err := h.service.SetLogo(h.ctx, owner, own); err != nil {
		t.Fatalf("set own logo: %v", err)
	}
}
