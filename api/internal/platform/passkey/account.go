package passkey

import (
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type StoredCredential struct {
	ID             []byte
	PublicKey      []byte
	SignCount      uint32
	AAGUID         []byte
	BackupEligible bool
	BackupState    bool
	Transports     []string
}

type Account struct {
	Handle      []byte
	Name        string
	DisplayName string
	Credentials []StoredCredential
}

func (a Account) WebAuthnID() []byte {
	return a.Handle
}

func (a Account) WebAuthnName() string {
	return a.Name
}

func (a Account) WebAuthnDisplayName() string {
	return a.DisplayName
}

func (a Account) WebAuthnCredentials() []webauthn.Credential {
	credentials := make([]webauthn.Credential, 0, len(a.Credentials))
	for _, stored := range a.Credentials {
		credentials = append(credentials, webauthn.Credential{
			ID:        stored.ID,
			PublicKey: stored.PublicKey,
			Transport: transportsOf(stored.Transports),
			Flags: webauthn.CredentialFlags{
				UserPresent:    true,
				BackupEligible: stored.BackupEligible,
				BackupState:    stored.BackupState,
			},
			Authenticator: webauthn.Authenticator{AAGUID: stored.AAGUID, SignCount: stored.SignCount},
		})
	}
	return credentials
}

func (a Account) descriptors() []protocol.CredentialDescriptor {
	descriptors := make([]protocol.CredentialDescriptor, 0, len(a.Credentials))
	for _, credential := range a.WebAuthnCredentials() {
		descriptors = append(descriptors, credential.Descriptor())
	}
	return descriptors
}

func transportsOf(names []string) []protocol.AuthenticatorTransport {
	transports := make([]protocol.AuthenticatorTransport, 0, len(names))
	for _, name := range names {
		transports = append(transports, protocol.AuthenticatorTransport(name))
	}
	return transports
}
