package domain

import (
	"net/url"
	"strings"
	"time"
)

const (
	PushWindow       = 10 * time.Minute
	loopbackHost     = "127.0.0.1"
	schemeSecure     = "https"
	schemeLoopback   = "http"
	maxEndpointBytes = 1000
)

var pushHosts = []string{
	"fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com", ".push.apple.com", ".notify.windows.com",
}

var PushTypes = []string{
	"PUSH_TEST", "PLAN_REQUESTED", "PLAN_CONFIRMED", "PLAN_RESCHEDULE_PROPOSED", "PLAN_DECLINED", "PLAN_UNANSWERED", "PLAN_CANCELLED",
	"PLAN_NO_SHOW", "WAYBILL_ARRIVED", "TOMORROW_SUMMARY", "OPEN_TOMORROW_CHECK",
}

func IsAllowedEndpoint(raw string, allowLoopback bool) bool {
	if len(raw) > maxEndpointBytes {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if allowLoopback && parsed.Scheme == schemeLoopback && parsed.Hostname() == loopbackHost {
		return true
	}
	if parsed.Scheme != schemeSecure {
		return false
	}
	host := parsed.Hostname()
	for _, allowed := range pushHosts {
		if host == allowed || (strings.HasPrefix(allowed, ".") && strings.HasSuffix(host, allowed)) {
			return true
		}
	}
	return false
}

func IsGone(status int) bool {
	return status == 404 || status == 410
}
