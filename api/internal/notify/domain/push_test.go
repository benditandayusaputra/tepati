package domain

import "testing"

func TestBR_NTF_10_PushEndpointsLimitedToKnownServices(t *testing.T) {
	cases := []struct {
		endpoint      string
		allowLoopback bool
		want          bool
	}{
		{"https://fcm.googleapis.com/fcm/send/abc", false, true},
		{"https://web.push.apple.com/QGx", false, true},
		{"https://wns2-par02p.notify.windows.com/w/?token=x", false, true},
		{"https://contoh.id/curi", false, false},
		{"http://fcm.googleapis.com/fcm/send/abc", false, false},
		{"http://127.0.0.1:8099/__test/push-sink/a", false, false},
		{"http://127.0.0.1:8099/__test/push-sink/a", true, true},
	}
	for _, tc := range cases {
		if got := IsAllowedEndpoint(tc.endpoint, tc.allowLoopback); got != tc.want {
			t.Errorf("%s loopback=%v: got %v", tc.endpoint, tc.allowLoopback, got)
		}
	}
	if !IsGone(410) || IsGone(201) {
		t.Fatal("gone statuses wrong")
	}
}
