package passkey

import (
	"encoding/json"
	"testing"

	"github.com/benditandayusaputra/tepati/api/internal/platform/passkey/passkeytest"
)

const (
	testRPID   = "tepati.test"
	testOrigin = "https://tepati.test"
)

func newService(t *testing.T) *Service {
	t.Helper()
	service, err := New(Config{RPID: testRPID, RPName: "Tepati", Origins: []string{testOrigin}})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func testAccount() Account {
	return Account{Handle: []byte("0123456789abcdef"), Name: "anton@contoh.id", DisplayName: "Anton"}
}

func register(t *testing.T, service *Service, authenticator *passkeytest.Authenticator) Account {
	t.Helper()
	account := testAccount()
	ceremony, err := service.BeginRegistration(account)
	if err != nil {
		t.Fatal(err)
	}
	credential, err := service.FinishRegistration(account, ceremony.Challenge, authenticator.Create(ceremony.Challenge, account.Handle))
	if err != nil {
		t.Fatal(err)
	}
	account.Credentials = []StoredCredential{{
		ID: credential.ID, PublicKey: credential.PublicKey, SignCount: credential.SignCount,
		AAGUID: credential.AAGUID, BackupEligible: credential.BackupEligible, BackupState: credential.BackupState,
	}}
	return account
}

func TestBR_AUTH_11_RegistrationOptionsRequireResidentKeyAndUserVerification(t *testing.T) {
	ceremony, err := newService(t).BeginRegistration(testAccount())
	if err != nil {
		t.Fatal(err)
	}
	var options struct {
		Attestation            string `json:"attestation"`
		AuthenticatorSelection struct {
			ResidentKey      string `json:"residentKey"`
			UserVerification string `json:"userVerification"`
		} `json:"authenticatorSelection"`
		PubKeyCredParams []struct {
			Alg int `json:"alg"`
		} `json:"pubKeyCredParams"`
	}
	if err := json.Unmarshal(ceremony.Options, &options); err != nil {
		t.Fatal(err)
	}
	selection := options.AuthenticatorSelection
	if selection.ResidentKey != "required" || selection.UserVerification != "required" || options.Attestation != "none" {
		t.Fatalf("unexpected options %s", ceremony.Options)
	}
	if len(options.PubKeyCredParams) != 3 || options.PubKeyCredParams[0].Alg != -7 {
		t.Fatalf("want ES256, EdDSA, RS256, got %s", ceremony.Options)
	}
}

func TestBR_AUTH_11_RegistrationStoresBackupFlags(t *testing.T) {
	account := register(t, newService(t), passkeytest.New(t, testRPID, testOrigin))
	stored := account.Credentials[0]
	if !stored.BackupEligible || !stored.BackupState || len(stored.PublicKey) == 0 {
		t.Fatalf("unexpected credential %+v", stored)
	}
}

func TestBR_AUTH_12_LoginVerifiesSignatureAndReportsCounter(t *testing.T) {
	service := newService(t)
	authenticator := passkeytest.New(t, testRPID, testOrigin)
	account := register(t, service, authenticator)
	ceremony, err := service.BeginLogin()
	if err != nil {
		t.Fatal(err)
	}
	authenticator.Counter = 7
	response := authenticator.Get(ceremony.Challenge)
	info, err := InspectAssertion(response)
	if err != nil || info.Challenge != ceremony.Challenge || string(info.UserHandle) != string(account.Handle) {
		t.Fatalf("unexpected inspection %+v %v", info, err)
	}
	assertion, err := service.FinishLogin(account, info.Challenge, response)
	if err != nil {
		t.Fatal(err)
	}
	if assertion.SignCount != 7 || !assertion.IsUserVerified {
		t.Fatalf("unexpected assertion %+v", assertion)
	}
}

func TestBR_AUTH_10_CeremonyRejections(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(*passkeytest.Authenticator) string
	}{
		{"origin salah", func(v *passkeytest.Authenticator) string { v.Origin = "https://jahat.test"; return "" }},
		{"RP ID salah", func(v *passkeytest.Authenticator) string { v.RPID = "jahat.test"; return "" }},
		{"user verified kosong", func(v *passkeytest.Authenticator) string { v.Flags &^= passkeytest.FlagUserVerified; return "" }},
		{"tantangan berbeda", func(v *passkeytest.Authenticator) string { return "dGFudGFuZ2FuLWxhaW4" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := newService(t)
			authenticator := passkeytest.New(t, testRPID, testOrigin)
			account := register(t, service, authenticator)
			ceremony, err := service.BeginAccountLogin(account)
			if err != nil {
				t.Fatal(err)
			}
			signedChallenge := ceremony.Challenge
			if other := tc.prepare(authenticator); other != "" {
				signedChallenge = other
			}
			response := authenticator.Get(signedChallenge)
			if _, err := service.FinishLogin(account, ceremony.Challenge, response); err == nil {
				t.Fatal("want rejection")
			}
		})
	}
}

func TestBR_AUTH_10_RegistrationRejectsWrongOrigin(t *testing.T) {
	service := newService(t)
	authenticator := passkeytest.New(t, testRPID, "https://jahat.test")
	account := testAccount()
	ceremony, err := service.BeginRegistration(account)
	if err != nil {
		t.Fatal(err)
	}
	response := authenticator.Create(ceremony.Challenge, account.Handle)
	challenge, err := ChallengeOfRegistration(response)
	if err != nil || challenge != ceremony.Challenge {
		t.Fatalf("want challenge readable, got %q %v", challenge, err)
	}
	if _, err := service.FinishRegistration(account, challenge, response); err == nil {
		t.Fatal("want rejection for wrong origin")
	}
}
