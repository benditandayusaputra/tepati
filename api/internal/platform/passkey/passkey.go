package passkey

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
)

var ErrCeremony = errors.New("passkey ceremony failed")

var credentialParameters = []protocol.CredentialParameter{
	{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgES256},
	{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgEdDSA},
	{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgRS256},
}

type Config struct {
	RPID    string
	RPName  string
	Origins []string
}

type Service struct {
	lib  *webauthn.WebAuthn
	rpID string
}

func New(cfg Config) (*Service, error) {
	lib, err := webauthn.New(&webauthn.Config{RPID: cfg.RPID, RPDisplayName: cfg.RPName, RPOrigins: cfg.Origins})
	if err != nil {
		return nil, fmt.Errorf("configure webauthn: %w", err)
	}
	return &Service{lib: lib, rpID: cfg.RPID}, nil
}

type Ceremony struct {
	Options   json.RawMessage
	Challenge string
}

type NewCredential struct {
	ID             []byte
	PublicKey      []byte
	SignCount      uint32
	AAGUID         []byte
	BackupEligible bool
	BackupState    bool
	Transports     []string
}

type Assertion struct {
	CredentialID   []byte
	SignCount      uint32
	BackupState    bool
	IsUserVerified bool
}

type AssertionInfo struct {
	Challenge    string
	CredentialID []byte
	UserHandle   []byte
}

func (s *Service) BeginRegistration(account Account) (Ceremony, error) {
	creation, _, err := s.lib.BeginRegistration(account,
		webauthn.WithCredentialParameters(credentialParameters),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		}),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithExclusions(account.descriptors()),
	)
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin registration: %w", err)
	}
	return ceremonyFrom(creation.Response, creation.Response.Challenge)
}

func (s *Service) FinishRegistration(account Account, challenge string, response []byte) (NewCredential, error) {
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return NewCredential{}, fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	session := s.session(account.Handle, challenge)
	session.CredParams = credentialParameters
	credential, err := s.lib.CreateCredential(account, session, parsed)
	if err != nil {
		return NewCredential{}, fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	return newCredentialFrom(credential), nil
}

func (s *Service) BeginLogin() (Ceremony, error) {
	assertion, _, err := s.lib.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin login: %w", err)
	}
	return ceremonyFrom(assertion.Response, assertion.Response.Challenge)
}

func (s *Service) BeginAccountLogin(account Account) (Ceremony, error) {
	assertion, _, err := s.lib.BeginLogin(account, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return Ceremony{}, fmt.Errorf("begin account login: %w", err)
	}
	return ceremonyFrom(assertion.Response, assertion.Response.Challenge)
}

func InspectAssertion(response []byte) (AssertionInfo, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return AssertionInfo{}, fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	return AssertionInfo{
		Challenge:    parsed.Response.CollectedClientData.Challenge,
		CredentialID: parsed.RawID,
		UserHandle:   parsed.Response.UserHandle,
	}, nil
}

func ChallengeOfRegistration(response []byte) (string, error) {
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	return parsed.Response.CollectedClientData.Challenge, nil
}

func (s *Service) FinishLogin(account Account, challenge string, response []byte) (Assertion, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return Assertion{}, fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	if _, err := s.lib.ValidateLogin(account, s.session(account.Handle, challenge), parsed); err != nil {
		return Assertion{}, fmt.Errorf("%w: %w", ErrCeremony, err)
	}
	flags := parsed.Response.AuthenticatorData.Flags
	return Assertion{
		CredentialID:   parsed.RawID,
		SignCount:      parsed.Response.AuthenticatorData.Counter,
		BackupState:    flags.HasBackupState(),
		IsUserVerified: flags.HasUserVerified(),
	}, nil
}

func (s *Service) session(handle []byte, challenge string) webauthn.SessionData {
	return webauthn.SessionData{
		Challenge:        challenge,
		RelyingPartyID:   s.rpID,
		UserID:           handle,
		UserVerification: protocol.VerificationRequired,
	}
}

func ceremonyFrom(options any, challenge protocol.URLEncodedBase64) (Ceremony, error) {
	encoded, err := json.Marshal(options)
	if err != nil {
		return Ceremony{}, fmt.Errorf("encode ceremony options: %w", err)
	}
	return Ceremony{Options: encoded, Challenge: base64.RawURLEncoding.EncodeToString(challenge)}, nil
}

func newCredentialFrom(credential *webauthn.Credential) NewCredential {
	transports := make([]string, 0, len(credential.Transport))
	for _, transport := range credential.Transport {
		transports = append(transports, string(transport))
	}
	return NewCredential{
		ID:             credential.ID,
		PublicKey:      credential.PublicKey,
		SignCount:      credential.Authenticator.SignCount,
		AAGUID:         credential.Authenticator.AAGUID,
		BackupEligible: credential.Flags.BackupEligible,
		BackupState:    credential.Flags.BackupState,
		Transports:     transports,
	}
}
