package domain

import (
	"errors"
	"testing"
)

func TestBR_ORG_11_AND_NFR_10_UploadVisibility(t *testing.T) {
	cases := map[Purpose]Visibility{
		PurposeOrgLogo:  VisibilityPublic,
		PurposeOrgPhoto: VisibilityPublic,
		PurposeQRIS:     VisibilityPrivate,
		PurposeEvidence: VisibilityPrivate,
	}
	for purpose, want := range cases {
		if got, err := UploadVisibility(purpose); err != nil || got != want {
			t.Errorf("%s: want %s, got %s %v", purpose, want, got, err)
		}
	}
	if _, err := UploadVisibility(PurposeDocumentPDF); !errors.Is(err, ErrUnknownPurpose) {
		t.Fatal("want document pdf not uploadable by users")
	}
}

func TestFR_AUTH_07_AvatarUploadIsPrivate(t *testing.T) {
	if got, err := UploadVisibility(PurposeAvatar); err != nil || got != VisibilityPrivate {
		t.Fatalf("want private, got %s %v", got, err)
	}
}

func TestBR_SIG_06_SourceMustBeCameraOrGallery(t *testing.T) {
	if ValidateUploadSource(SourceCamera) != nil || ValidateUploadSource(SourceGallery) != nil {
		t.Fatal("want camera and gallery accepted")
	}
	if ValidateUploadSource(SourceSystem) == nil {
		t.Fatal("want system source rejected for user uploads")
	}
}

func TestPrivateFilesOnlyForOwner(t *testing.T) {
	if !CanView(VisibilityPublic, false) || CanView(VisibilityPrivate, false) || !CanView(VisibilityPrivate, true) {
		t.Fatal("unexpected visibility rule")
	}
	if Extension("image/png") != "png" || Extension("image/jpeg") != "jpg" || Extension("application/pdf") != "pdf" {
		t.Fatal("unexpected extension")
	}
}
