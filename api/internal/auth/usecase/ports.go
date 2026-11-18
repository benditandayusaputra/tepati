package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/domain"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type TokenSource interface {
	NewToken() string
}

type PasswordHasher interface {
	Hash(plain string) string
	Verify(plain, encoded string) (isMatch bool, needsRehash bool, err error)
}

type CaptchaVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) error
}

type RateLimiter interface {
	Hit(key string)
	RetryAfter(key string) time.Duration
	Reset(key string)
}

type MailWaker interface {
	Wake()
}

type PasskeyRegistrar interface {
	BeginRegistration(account PasskeyAccount) (Ceremony, error)
	RegistrationChallenge(response []byte) (string, error)
	FinishRegistration(account PasskeyAccount, challenge string, response []byte) (NewPasskey, error)
}

type PasskeyVerifier interface {
	BeginDiscoverableLogin() (Ceremony, error)
	BeginAccountLogin(account PasskeyAccount) (Ceremony, error)
	InspectAssertion(response []byte) (AssertionInfo, error)
	FinishLogin(account PasskeyAccount, challenge string, response []byte) (PasskeyAssertion, error)
}

type Store interface {
	InTx(ctx context.Context, fn func(Repository) error) error
	Reader() Repository
}

type Repository interface {
	UserStore
	SessionStore
	EmailTokenStore
	PasskeyStore
	ChallengeStore
	AddressStore
	Recorder
}

type UserStore interface {
	CreateUser(ctx context.Context, user NewUser) error
	UserByEmail(ctx context.Context, email string) (User, error)
	UserByID(ctx context.Context, id uuid.UUID) (User, error)
	LockUser(ctx context.Context, id uuid.UUID) error
	SaveLoginFailures(ctx context.Context, id uuid.UUID, failures domain.LoginFailures, at time.Time) error
	RecordPasswordLogin(ctx context.Context, id uuid.UUID, at time.Time) error
	MarkEmailVerified(ctx context.Context, id uuid.UUID, at time.Time) error
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, hash string, at time.Time) error
	RotateConfirmationKey(ctx context.Context, id uuid.UUID, at time.Time) error
	SnoozePasskeyPrompt(ctx context.Context, id uuid.UUID, until, at time.Time) error
	UpdateProfile(ctx context.Context, id uuid.UUID, profile domain.AccountProfile, at time.Time) error
	SetAvatar(ctx context.Context, id uuid.UUID, fileID *uuid.UUID, at time.Time) error
	OwnFilePurpose(ctx context.Context, userID, fileID uuid.UUID) (string, error)
	UpdateEmail(ctx context.Context, id uuid.UUID, email string, at time.Time) error
}

type AddressStore interface {
	DeliveryAddresses(ctx context.Context, userID uuid.UUID) ([]DeliveryAddressRecord, error)
	InsertDeliveryAddress(ctx context.Context, record DeliveryAddressRecord) (bool, error)
	DeleteDeliveryAddress(ctx context.Context, userID, addressID uuid.UUID) (bool, error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, session NewSession) error
	ActiveSessionByAccess(ctx context.Context, accessHash []byte, now time.Time) (Principal, error)
	SessionByRefreshForUpdate(ctx context.Context, refreshHash []byte) (SessionRecord, error)
	MarkSessionRotated(ctx context.Context, id uuid.UUID, at time.Time) error
	RevokeSession(ctx context.Context, id uuid.UUID, at time.Time) error
	RevokeSessionFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error
	RevokeUserSessions(ctx context.Context, userID uuid.UUID, at time.Time) error
	SetStepUp(ctx context.Context, sessionID uuid.UUID, until time.Time, method StepUpMethod) error
}

type EmailTokenStore interface {
	IssueEmailToken(ctx context.Context, token NewEmailToken) error
	ConsumeEmailToken(ctx context.Context, tokenHash []byte, purpose domain.EmailTokenPurpose, now time.Time) (uuid.UUID, error)
	CountEmailTokensSince(ctx context.Context, userID uuid.UUID, purpose domain.EmailTokenPurpose, since time.Time) (int64, error)
	ConsumeEmailChangeToken(ctx context.Context, tokenHash []byte, now time.Time) (EmailChange, error)
}

type PasskeyStore interface {
	InsertPasskey(ctx context.Context, passkey PasskeyRecord) error
	PasskeysOf(ctx context.Context, userID uuid.UUID) ([]PasskeyRecord, error)
	PasskeyByCredentialID(ctx context.Context, credentialID []byte) (PasskeyRecord, error)
	RecordPasskeyUse(ctx context.Context, id uuid.UUID, assertion PasskeyAssertion, at time.Time) error
	SuspendPasskey(ctx context.Context, id uuid.UUID, at time.Time) error
	DeletePasskey(ctx context.Context, userID, id uuid.UUID) error
	RenamePasskey(ctx context.Context, userID, id uuid.UUID, name string) error
}

type ChallengeStore interface {
	SaveChallenge(ctx context.Context, challenge NewChallenge) error
	ConsumeChallenge(ctx context.Context, challengeHash []byte, purpose ChallengePurpose, now time.Time) (*uuid.UUID, error)
}

type Recorder interface {
	RememberDevice(ctx context.Context, device KnownDevice) (isNew bool, err error)
	EnqueueEmail(ctx context.Context, email OutgoingEmail) error
	RecordAudit(ctx context.Context, entry AuditEntry) error
}

type Ceremony struct {
	Options   json.RawMessage
	Challenge string
}

type AssertionInfo struct {
	Challenge    string
	CredentialID []byte
	UserHandle   []byte
}

type PasskeyAccount struct {
	Handle      []byte
	Email       string
	FullName    string
	Credentials []PasskeyRecord
}

type NewPasskey struct {
	CredentialID   []byte
	PublicKey      []byte
	SignCount      uint32
	AAGUID         []byte
	BackupEligible bool
	BackupState    bool
	Transports     []string
}

type PasskeyAssertion struct {
	CredentialID   []byte
	SignCount      uint32
	BackupState    bool
	IsUserVerified bool
}
