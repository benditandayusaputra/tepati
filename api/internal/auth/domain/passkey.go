package domain

import "strings"

func HasCounterRegressed(stored, received uint32) bool {
	return stored > 0 && received <= stored
}

type browserRule struct {
	marker string
	name   string
}

var browserRules = []browserRule{
	{"Edg/", "Edge"},
	{"OPR/", "Opera"},
	{"SamsungBrowser/", "Samsung Internet"},
	{"Firefox/", "Firefox"},
	{"Chrome/", "Chrome"},
	{"Safari/", "Safari"},
}

var platformRules = []browserRule{
	{"Android", "Android"},
	{"iPhone", "iPhone"},
	{"iPad", "iPad"},
	{"Windows", "Windows"},
	{"Mac OS X", "Mac"},
	{"Linux", "Linux"},
}

func DeviceLabel(userAgent string) string {
	browser := firstMatch(browserRules, userAgent, "Peramban")
	platform := firstMatch(platformRules, userAgent, "perangkat ini")
	return browser + " di " + platform
}

func firstMatch(rules []browserRule, userAgent, fallback string) string {
	for _, rule := range rules {
		if strings.Contains(userAgent, rule.marker) {
			return rule.name
		}
	}
	return fallback
}
