package kernel

import "strings"

const (
	minWhatsAppDigits    = 10
	maxWhatsAppDigits    = 15
	indonesiaCallingCode = "62"
)

func NormalizeWhatsApp(raw string) string {
	digits := strings.Map(keepDigit, raw)
	switch {
	case strings.HasPrefix(digits, "0"):
		digits = indonesiaCallingCode + digits[1:]
	case strings.HasPrefix(digits, "8"):
		digits = indonesiaCallingCode + digits
	}
	if !strings.HasPrefix(digits, indonesiaCallingCode) || len(digits) < minWhatsAppDigits || len(digits) > maxWhatsAppDigits {
		return ""
	}
	return digits
}

func keepDigit(r rune) rune {
	if r >= '0' && r <= '9' {
		return r
	}
	return -1
}
