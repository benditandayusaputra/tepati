package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/document/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type RandomSource interface {
	Bytes(n int) []byte
}

type Hasher interface {
	Canonical(content map[string]any) (encoded []byte, hash []byte, err error)
}

type Renderer interface {
	Render(input RenderInput) ([]byte, error)
}

type SealVerifier interface {
	VerifyEntity(ctx context.Context, entityType string, entityID uuid.UUID) error
}

type Store interface {
	InTx(ctx context.Context, fn func(Repository) error) error
	Reader() Repository
}

type Repository interface {
	Party(ctx context.Context, orgID uuid.UUID) (PartyRecord, error)
	OrganizationName(ctx context.Context, orgID uuid.UUID) (string, error)
	IsMember(ctx context.Context, userID, orgID uuid.UUID) (bool, error)
	UserName(ctx context.Context, userID uuid.UUID) (string, error)
	NextNumber(ctx context.Context, prefix string, at time.Time) (string, error)
	InsertDocument(ctx context.Context, document DocumentRecord) error
	Document(ctx context.Context, id uuid.UUID) (DocumentRecord, error)
	DocumentByCode(ctx context.Context, code string) (DocumentRecord, error)
	DocumentsOfUser(ctx context.Context, query DocumentQuery) ([]DocumentRecord, error)
	MarkEffective(ctx context.Context, update EffectiveUpdate) error
	MarkVoid(ctx context.Context, documentID uuid.UUID, at time.Time) error
	AttachPDF(ctx context.Context, attachment PDFAttachment) error
	ReadPDF(ctx context.Context, document DocumentRecord) ([]byte, error)
	InsertSignature(ctx context.Context, signature SignatureRecord) error
	Signatures(ctx context.Context, documentID uuid.UUID) ([]SignatureRecord, error)
	AppendSeal(ctx context.Context, seal SealInput) (uuid.UUID, error)
	RecordAudit(ctx context.Context, entry AuditEntry) error
}

type Actor struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
	StepUpMethod   string
	IP             string
	UserAgent      string
}

type PartyRecord struct {
	Party    domain.Party
	Timezone *time.Location
}

type DocumentRecord struct {
	ID                  uuid.UUID
	Number              string
	Kind                domain.Kind
	LedgerType          string
	LedgerID            uuid.UUID
	OffererOrgID        uuid.UUID
	AcceptorOrgID       *uuid.UUID
	OfferCanonical      string
	OfferHash           []byte
	AcceptanceCanonical *string
	AcceptanceHash      []byte
	DocumentHash        []byte
	Status              domain.Status
	EffectiveAt         *time.Time
	VerifyCode          string
	PDFFileID           *uuid.UUID
	PDFSHA256           []byte
	CreatedAt           time.Time
	OtherName           string
}

type EffectiveUpdate struct {
	DocumentID          uuid.UUID
	AcceptanceCanonical string
	AcceptanceHash      []byte
	DocumentHash        []byte
	EffectiveAt         time.Time
}

type PDFAttachment struct {
	DocumentID  uuid.UUID
	FileID      uuid.UUID
	OwnerUserID uuid.UUID
	Bytes       []byte
	SHA256      []byte
	At          time.Time
}

type SignatureRecord struct {
	ID          uuid.UUID
	DocumentID  uuid.UUID
	Part        string
	UserID      uuid.UUID
	OrgID       uuid.UUID
	OrgName     string
	OrgTimezone *time.Location
	SignerName  string
	SignerTitle string
	Statement   string
	SignedAt    time.Time
	IP          string
	UserAgent   string
	Method      domain.SignatureMethod
	SealID      uuid.UUID
}

type SealInput struct {
	LedgerType  string
	LedgerID    uuid.UUID
	EventType   string
	DocumentID  uuid.UUID
	Number      string
	ContentHash []byte
	ActorUserID uuid.UUID
	ActorOrgID  uuid.UUID
	At          time.Time
}

type AuditEntry struct {
	ID         uuid.UUID
	ActorID    uuid.UUID
	OrgID      uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	IP         string
	At         time.Time
}

type RenderSignature struct {
	Label    string
	Name     string
	Title    string
	OrgName  string
	SignedAt string
	Method   string
}

type RenderInput struct {
	Title          string
	Number         string
	VerifyCode     string
	CheckURL       string
	EffectiveAt    time.Time
	Summary        []string
	Parties        []string
	Sections       []domain.Section
	Signatures     []RenderSignature
	OfferHash      string
	AcceptanceHash string
	DocumentHash   string
	Notice         string
}
