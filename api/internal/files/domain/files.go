package domain

import "errors"

type Purpose string

const (
	PurposeOrgLogo     Purpose = "ORG_LOGO"
	PurposeOrgPhoto    Purpose = "ORG_PHOTO"
	PurposeQRIS        Purpose = "QRIS"
	PurposeEvidence    Purpose = "EVIDENCE"
	PurposeDocumentPDF Purpose = "DOCUMENT_PDF"
	PurposeProduct     Purpose = "PRODUCT_PHOTO"
	PurposePayment     Purpose = "PAYMENT_PROOF"
	PurposeAvatar      Purpose = "AVATAR"
)

type Visibility string

const (
	VisibilityPublic  Visibility = "PUBLIC"
	VisibilityPrivate Visibility = "PRIVATE"
)

type Source string

const (
	SourceCamera  Source = "CAMERA"
	SourceGallery Source = "GALLERY"
	SourceSystem  Source = "SYSTEM"
)

var (
	ErrUnknownPurpose  = errors.New("unknown file purpose")
	ErrUnknownSource   = errors.New("unknown file source")
	ErrTooLarge        = errors.New("file too large")
	ErrUnsupportedType = errors.New("unsupported file type")
	ErrNotFound        = errors.New("file not found")
)

var uploadVisibility = map[Purpose]Visibility{
	PurposeOrgLogo:  VisibilityPublic,
	PurposeOrgPhoto: VisibilityPublic,
	PurposeQRIS:     VisibilityPrivate,
	PurposeEvidence: VisibilityPrivate,
	PurposeProduct:  VisibilityPublic,
	PurposePayment:  VisibilityPrivate,
	PurposeAvatar:   VisibilityPrivate,
}

func UploadVisibility(purpose Purpose) (Visibility, error) {
	visibility, found := uploadVisibility[purpose]
	if !found {
		return "", ErrUnknownPurpose
	}
	return visibility, nil
}

func ValidateUploadSource(source Source) error {
	if source != SourceCamera && source != SourceGallery {
		return ErrUnknownSource
	}
	return nil
}

func CanView(visibility Visibility, isOwner bool) bool {
	return visibility == VisibilityPublic || isOwner
}

func Extension(contentType string) string {
	switch contentType {
	case "image/png":
		return "png"
	case "application/pdf":
		return "pdf"
	default:
		return "jpg"
	}
}
