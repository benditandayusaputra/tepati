package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

var ruleStatus = map[string]int{
	CodeEmailNotVerified:       http.StatusForbidden,
	CodeStepUpRequired:         http.StatusForbidden,
	CodeForbidden:              http.StatusForbidden,
	CodeProposalLimitReached:   http.StatusTooManyRequests,
	CodeValidationFailed:       http.StatusUnprocessableEntity,
	CodeCountExceedsStock:      http.StatusUnprocessableEntity,
	CodePaymentExceedsRemain:   http.StatusUnprocessableEntity,
	CodeProofRequired:          http.StatusUnprocessableEntity,
	CodeCameraRequired:         http.StatusUnprocessableEntity,
	CodeDisposalNotAllowed:     http.StatusUnprocessableEntity,
	CodeOutsideReceivingHours:  http.StatusUnprocessableEntity,
	CodeWaybillTooEarly:        http.StatusUnprocessableEntity,
	CodeProductNotInAgreement:  http.StatusUnprocessableEntity,
	CodeInviteWrongOrgType:     http.StatusUnprocessableEntity,
	CodePartnershipHasBlockers: http.StatusConflict,
}

func (r Responder) Result(c fiber.Ctx, logger *slog.Logger, data any, err error) error {
	if err != nil {
		return r.Error(c, logger, err)
	}
	return r.OK(c, data)
}

func (r Responder) Error(c fiber.Ctx, logger *slog.Logger, err error) error {
	if failure, isKnown := failureOf(err); isKnown {
		return r.Fail(c, failure)
	}
	logger.Error("request failed", slog.String("request_id", RequestID(c)), slog.String("error", err.Error()))
	return r.Fail(c, Failure{Status: http.StatusInternalServerError, Code: CodeInternal})
}

func failureOf(err error) (Failure, bool) {
	var validation kernel.ValidationError
	var rule kernel.RuleError
	switch {
	case errors.As(err, &validation):
		return validationFailure(validation), true
	case errors.Is(err, kernel.ErrNotFound):
		return Failure{Status: http.StatusNotFound, Code: CodeNotFound}, true
	case errors.Is(err, ErrMalformedBody):
		return Failure{Status: http.StatusBadRequest, Code: CodeValidationFailed}, true
	case errors.As(err, &rule):
		return Failure{Status: statusOfRule(rule.Code), Code: rule.Code, Params: rule.Params}, true
	}
	return Failure{}, false
}

func validationFailure(validation kernel.ValidationError) Failure {
	fields := make([]FieldError, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		fields = append(fields, FieldError{Field: field.Field, Code: field.Code, Message: FieldMessage(field.Code)})
	}
	return Failure{Status: http.StatusUnprocessableEntity, Code: CodeValidationFailed, Fields: fields}
}

func statusOfRule(code string) int {
	if status, found := ruleStatus[code]; found {
		return status
	}
	return http.StatusConflict
}
