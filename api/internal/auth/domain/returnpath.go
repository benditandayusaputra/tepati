package domain

import (
	"net/url"
	"strings"
)

const DefaultHomePath = "/app"

func SafeReturnPath(raw string) string {
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\\\r\n\t") {
		return DefaultHomePath
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return DefaultHomePath
	}
	return raw
}
