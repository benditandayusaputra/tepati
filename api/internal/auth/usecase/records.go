package usecase

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

type StepUpMethod string

const (
	StepUpPassword StepUpMethod = "PASSWORD"
	StepUpPasskey  StepUpMethod = "PASSKEY"
)

type ChallengePurpose string

const (
	ChallengeRegister ChallengePurpose = "REGISTER"
	ChallengeLogin    ChallengePurpose = "LOGIN"
	ChallengeStepUp   ChallengePurpose = "STEP_UP"
)

type User struct {
	ID                        uuid.UUID
	Email                     string
	FullName                  string
	PasswordHash              string
	WhatsApp                  string
	AvatarFileID              *uuid.UUID
	EmailVerifiedAt           *time.Time
	IsDemo                    bool
	Failures                  domain.LoginFailures
	PasswordLogins            int
	PasskeyPromptSnoozedUntil *time.Time
}

func (u User) IsVerified() bool {
	return u.EmailVerifiedAt != nil || u.IsDemo
}

type NewUser struct {
	ID           uuid.UUID
	Email        string
	FullName     string
	WhatsApp     string
	PasswordHash string
	At           time.Time
}

type Principal struct {
	UserID       uuid.UUID
	SessionID    uuid.UUID
	FamilyID     uuid.UUID
	StepUpUntil  *time.Time
	StepUpMethod *StepUpMethod
	IsVerified   bool
}

type NewSession struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	FamilyID        uuid.UUID
	RefreshHash     []byte
	AccessHash      []byte
	AccessExpiresAt time.Time
	ExpiresAt       time.Time
	StepUpUntil     *time.Time
	StepUpMethod    *StepUpMethod
	DeviceLabel     string
	At              time.Time
}

type SessionRecord struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	FamilyID     uuid.UUID
	ExpiresAt    time.Time
	RotatedAt    *time.Time
	RevokedAt    *time.Time
	StepUpUntil  *time.Time
	StepUpMethod *StepUpMethod
	DeviceLabel  string
}

type SessionTokens struct {
	Access           string
	Refresh          string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type NewEmailToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Purpose   domain.EmailTokenPurpose
	TokenHash []byte
	NewEmail  string
	ExpiresAt time.Time
	At        time.Time
}

type EmailChange struct {
	UserID   uuid.UUID
	NewEmail string
}

type DeliveryAddressRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Address   domain.DeliveryAddress
	CityName  string
	CreatedAt time.Time
}

type KnownDevice struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	FingerprintHash []byte
	At              time.Time
}

type OutgoingEmail struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	To       string
	Template string
	Payload  map[string]string
	At       time.Time
}

type AuditEntry struct {
	ID         uuid.UUID
	ActorID    uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	IP         string
	At         time.Time
}

type PasskeyRecord struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	CredentialID   []byte
	PublicKey      []byte
	SignCount      uint32
	AAGUID         []byte
	BackupEligible bool
	BackupState    bool
	Transports     []string
	Name           string
	LastUsedAt     *time.Time
	SuspendedAt    *time.Time
	CreatedAt      time.Time
}

func (p PasskeyRecord) IsSuspended() bool {
	return p.SuspendedAt != nil
}

type NewChallenge struct {
	ID            uuid.UUID
	UserID        *uuid.UUID
	Purpose       ChallengePurpose
	ChallengeHash []byte
	ExpiresAt     time.Time
	At            time.Time
}
