package kernel

import (
	"errors"
	"fmt"
	"maps"
)

var ErrNotFound = errors.New("not found")

type FieldError struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

func Invalid(field, code string) ValidationError {
	return ValidationError{Fields: []FieldError{{Field: field, Code: code}}}
}

type RuleError struct {
	Code   string
	Params map[string]string
}

func Rule(code string) RuleError {
	return RuleError{Code: code}
}

func (e RuleError) With(name, value string) RuleError {
	params := maps.Clone(e.Params)
	if params == nil {
		params = map[string]string{}
	}
	params[name] = value
	return RuleError{Code: e.Code, Params: params}
}

func (e RuleError) Error() string {
	return "rule violated: " + e.Code
}

func (e RuleError) Is(target error) bool {
	other, isRule := target.(RuleError)
	return isRule && other.Code == e.Code
}

var (
	ErrEmailNotVerified = Rule("EMAIL_NOT_VERIFIED")
	ErrStepUpRequired   = Rule("STEP_UP_REQUIRED")
	ErrForbidden        = Rule("FORBIDDEN")
)

type Signer struct {
	IsVerified     bool
	HasFreshStepUp bool
}

func EnsureCanSign(signer Signer) error {
	if !signer.IsVerified {
		return ErrEmailNotVerified
	}
	if !signer.HasFreshStepUp {
		return ErrStepUpRequired
	}
	return nil
}
