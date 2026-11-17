package domain

import "github.com/benditandayusaputra/tepati/api/internal/kernel"

const (
	minReasonNote = 20
	maxNote       = 1000
)

func ValidateReasonNote(note string) []kernel.FieldError {
	if length := len([]rune(note)); length < minReasonNote || length > maxNote {
		return []kernel.FieldError{{Field: "note", Code: "NOTE_LENGTH"}}
	}
	return []kernel.FieldError{}
}

func ValidateOptionalNote(note string) []kernel.FieldError {
	if len([]rune(note)) > maxNote {
		return []kernel.FieldError{{Field: "note", Code: "NOTE_LENGTH"}}
	}
	return []kernel.FieldError{}
}
