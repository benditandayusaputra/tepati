package passkeys

import (
	"github.com/benditandayusaputra/tepati/api/internal/auth/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/passkey"
)

type Adapter struct {
	service *passkey.Service
}

func New(service *passkey.Service) Adapter {
	return Adapter{service: service}
}

func (a Adapter) BeginRegistration(account usecase.PasskeyAccount) (usecase.Ceremony, error) {
	ceremony, err := a.service.BeginRegistration(toAccount(account))
	return usecase.Ceremony(ceremony), err
}

func (a Adapter) RegistrationChallenge(response []byte) (string, error) {
	return passkey.ChallengeOfRegistration(response)
}

func (a Adapter) FinishRegistration(account usecase.PasskeyAccount, challenge string, response []byte) (usecase.NewPasskey, error) {
	created, err := a.service.FinishRegistration(toAccount(account), challenge, response)
	if err != nil {
		return usecase.NewPasskey{}, err
	}
	return usecase.NewPasskey{
		CredentialID: created.ID, PublicKey: created.PublicKey, SignCount: created.SignCount,
		AAGUID: created.AAGUID, BackupEligible: created.BackupEligible, BackupState: created.BackupState,
		Transports: created.Transports,
	}, nil
}

func (a Adapter) BeginDiscoverableLogin() (usecase.Ceremony, error) {
	ceremony, err := a.service.BeginLogin()
	return usecase.Ceremony(ceremony), err
}

func (a Adapter) BeginAccountLogin(account usecase.PasskeyAccount) (usecase.Ceremony, error) {
	ceremony, err := a.service.BeginAccountLogin(toAccount(account))
	return usecase.Ceremony(ceremony), err
}

func (a Adapter) InspectAssertion(response []byte) (usecase.AssertionInfo, error) {
	info, err := passkey.InspectAssertion(response)
	return usecase.AssertionInfo(info), err
}

func (a Adapter) FinishLogin(account usecase.PasskeyAccount, challenge string, response []byte) (usecase.PasskeyAssertion, error) {
	assertion, err := a.service.FinishLogin(toAccount(account), challenge, response)
	return usecase.PasskeyAssertion(assertion), err
}

func toAccount(account usecase.PasskeyAccount) passkey.Account {
	credentials := make([]passkey.StoredCredential, 0, len(account.Credentials))
	for _, record := range account.Credentials {
		credentials = append(credentials, passkey.StoredCredential{
			ID: record.CredentialID, PublicKey: record.PublicKey, SignCount: record.SignCount,
			AAGUID: record.AAGUID, BackupEligible: record.BackupEligible, BackupState: record.BackupState,
			Transports: record.Transports,
		})
	}
	return passkey.Account{Handle: account.Handle, Name: account.Email, DisplayName: account.FullName, Credentials: credentials}
}
