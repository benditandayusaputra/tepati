package domain

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 23, 8, 0, 0, 0, time.UTC)

func TestBR_AUTH_01_FifthFailureLocksFor15Minutes(t *testing.T) {
	failures := LoginFailures{}
	for attempt := 1; attempt <= 4; attempt++ {
		failures = failures.AfterFailure(now)
		if failures.IsLocked(now) {
			t.Fatalf("locked after %d failures", attempt)
		}
	}
	failures = failures.AfterFailure(now)
	if !failures.IsLocked(now) || failures.RetryAfter(now) != 15*time.Minute {
		t.Fatalf("want locked 15m, got %+v", failures)
	}
	if failures.IsLocked(now.Add(15 * time.Minute)) {
		t.Fatal("want unlocked after 15 minutes")
	}
}

func TestBR_AUTH_01_RetryMinutesRoundsUp(t *testing.T) {
	cases := map[time.Duration]int{15 * time.Minute: 15, 61 * time.Second: 2, time.Second: 1, 0: 1}
	for wait, want := range cases {
		if got := RetryMinutes(wait); got != want {
			t.Errorf("%v: want %d, got %d", wait, want, got)
		}
	}
}

func TestBR_AUTH_05_ReturnPathOnlyRelative(t *testing.T) {
	content, err := os.ReadFile("../../../testdata/golden/return-path.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []struct {
			Raw  string `json:"raw"`
			Safe string `json:"safe"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(content, &golden); err != nil {
		t.Fatal(err)
	}
	for _, tc := range golden.Cases {
		if got := SafeReturnPath(tc.Raw); got != tc.Safe {
			t.Errorf("%q: want %q, got %q", tc.Raw, tc.Safe, got)
		}
	}
}

func TestBR_AUTH_12_CounterRegression(t *testing.T) {
	cases := []struct {
		name               string
		stored, received   uint32
		isRegressionWanted bool
	}{
		{"passkey tersinkron selalu nol", 0, 0, false},
		{"penghitung naik", 5, 6, false},
		{"penghitung pertama bukan nol", 0, 3, false},
		{"EC-114 penghitung sama", 5, 5, true},
		{"EC-114 penghitung turun ke nol", 5, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasCounterRegressed(tc.stored, tc.received); got != tc.isRegressionWanted {
				t.Fatalf("want %v, got %v", tc.isRegressionWanted, got)
			}
		})
	}
}

func TestEC_04_StepUpExpiresAfter10Minutes(t *testing.T) {
	until := StepUpExpiry(now)
	cases := map[time.Duration]bool{0: true, 9*time.Minute + 59*time.Second: true, 10 * time.Minute: false, 11 * time.Minute: false}
	for elapsed, want := range cases {
		if got := IsStepUpValid(&until, now.Add(elapsed)); got != want {
			t.Errorf("after %v: want %v, got %v", elapsed, want, got)
		}
	}
	if IsStepUpValid(nil, now) {
		t.Error("want invalid without step-up")
	}
}

func TestFR_AUTH_02_ResendVerificationMax3PerHour(t *testing.T) {
	if !CanResendVerification(2) || CanResendVerification(3) {
		t.Fatal("want limit at 3")
	}
	if VerificationResendWindowStart(now) != now.Add(-time.Hour) {
		t.Fatal("want one hour window")
	}
}

func TestFR_AUTH_02_AND_04_LinkLifetimes(t *testing.T) {
	if PurposeVerifyEmail.Lifetime() != 24*time.Hour || PurposeResetPassword.Lifetime() != 30*time.Minute {
		t.Fatal("want 24h verification and 30m reset")
	}
}

func TestFR_AUTH_11_ChangeEmailLinkLasts24Hours(t *testing.T) {
	if PurposeChangeEmail.Lifetime() != 24*time.Hour {
		t.Fatalf("got %v", PurposeChangeEmail.Lifetime())
	}
}

func TestBR_AUTH_14_Max10Passkeys(t *testing.T) {
	if !CanAddPasskey(9) || CanAddPasskey(10) {
		t.Fatal("want limit at 10")
	}
}

func TestNFR_06_TokenLifetimes(t *testing.T) {
	if AccessExpiry(now) != now.Add(15*time.Minute) || PasskeyChallengeExpiry(now) != now.Add(5*time.Minute) {
		t.Fatal("want 15m access token and 5m challenge")
	}
	if !IsRefreshReuseWithinGrace(now, now.Add(10*time.Second)) || IsRefreshReuseWithinGrace(now, now.Add(11*time.Second)) {
		t.Fatal("want 10s grace for concurrent refresh")
	}
	if RefreshExpiry(now) != now.Add(30*24*time.Hour) {
		t.Fatal("want 30 day refresh token")
	}
}

func TestFR_AUTH_21_PasskeyPromptAfterThirdPasswordLogin(t *testing.T) {
	snoozed := PasskeyPromptSnoozeUntil(now)
	cases := []struct {
		name  string
		state PasskeyPromptState
		at    time.Time
		want  bool
	}{
		{"masuk kedua", PasskeyPromptState{PasswordLogins: 2}, now, false},
		{"masuk ketiga", PasskeyPromptState{PasswordLogins: 3}, now, true},
		{"sudah punya passkey", PasskeyPromptState{PasswordLogins: 5, HasPasskey: true}, now, false},
		{"ditunda", PasskeyPromptState{PasswordLogins: 3, SnoozedUntil: &snoozed}, now.Add(29 * 24 * time.Hour), false},
		{"tunda 30 hari berakhir", PasskeyPromptState{PasswordLogins: 3, SnoozedUntil: &snoozed}, now.Add(30 * 24 * time.Hour), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShouldPromptPasskey(tc.state, tc.at); got != tc.want {
				t.Fatalf("want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestFR_AUTH_17_DeviceLabelFromUserAgent(t *testing.T) {
	cases := map[string]string{
		"Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36":                                "Chrome di Android",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1": "Safari di iPhone",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36 Edg/131.0":                   "Edge di Windows",
		"": "Peramban di perangkat ini",
	}
	for userAgent, want := range cases {
		if got := DeviceLabel(userAgent); got != want {
			t.Errorf("want %q, got %q", want, got)
		}
	}
}

func TestBR_AUTH_04_TokensStoredAsSHA256(t *testing.T) {
	if len(HashToken("abc")) != 32 || string(HashToken("abc")) == string(HashToken("abd")) {
		t.Fatal("want distinct 32-byte hashes")
	}
}
