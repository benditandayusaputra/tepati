package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	SessionDraft     = "DRAFT"
	SessionOpen      = "OPEN"
	SessionClosed    = "CLOSED"
	SessionShopping  = "SHOPPING"
	SessionDelivery  = "DELIVERING"
	SessionCompleted = "COMPLETED"
	SessionCancelled = "CANCELLED"

	OrderAgreed     = "AGREED"
	OrderActive     = "ACTIVE"
	OrderBilled     = "BILLED"
	OrderFulfilling = "FULFILLING"
	OrderCompleted  = "COMPLETED"
	OrderExpired    = "EXPIRED"
	OrderCancelled  = "CANCELLED"
	OrderDefaulted  = "DEFAULTED"

	LinePending          = "PENDING"
	LineAwaitingApproval = "AWAITING_APPROVAL"
	LineBought           = "BOUGHT"
	LineUnavailable      = "UNAVAILABLE"
	LineDeclinedByBuyer  = "DECLINED_BY_BUYER"
	LineCancelled        = "CANCELLED"

	PaymentPending   = "PENDING_CONFIRMATION"
	PaymentConfirmed = "CONFIRMED"
	PaymentRejected  = "REJECTED"

	minTitle         = 5
	maxTitle         = 80
	maxShopDays      = 14
	minOrderLead     = time.Hour
	maxOrderQuota    = 200
	maxUnitQuota     = 2000
	minDepositBPS    = 1000
	maxDepositBPS    = 9000
	minFeeBPS        = 100
	maxFeeBPS        = 3000
	maxCompensation  = 2500
	maxLines         = 30
	maxLineQty       = 100
	RefundWindow     = 48 * time.Hour
	FreezeAfter      = 24 * time.Hour
	BillReviewWindow = 48 * time.Hour
	UndecidedAfter   = 48 * time.Hour
	MaxOpenOrders    = 3
)

var (
	ErrTrustLimit      = kernel.Rule("TRUST_LIMIT_REACHED")
	ErrQuotaFull       = kernel.Rule("QUOTA_FULL")
	ErrSessionNotOpen  = kernel.Rule("SESSION_NOT_OPEN")
	ErrSessionFrozen   = kernel.Rule("SESSION_FROZEN")
	ErrUnresolvedItems = kernel.Rule("UNRESOLVED_ITEMS")
	ErrBalanceNotPaid  = kernel.Rule("BALANCE_NOT_PAID")
	ErrNotAllowed      = kernel.Rule("ORDER_ACTION_NOT_ALLOWED")
)

var tierLimits = map[int]int64{1: 1_000_000, 2: 3_000_000, 3: 10_000_000}

func TrustLimit(tier int) int64 {
	if limit, found := tierLimits[tier]; found {
		return limit
	}
	return tierLimits[1]
}

func CheckTrust(held, upfront, limit int64) error {
	if held+upfront > limit {
		return ErrTrustLimit
	}
	return nil
}

type SessionInput struct {
	Title         string
	OrderDeadline time.Time
	ShopStart     time.Time
	ShopEnd       time.Time
	ArriveFrom    time.Time
	ArriveTo      time.Time
	Handover      string
	Schemes       []string
	Terms         Terms
	OrderQuota    int
	UnitQuota     int
}

func ValidateSession(input SessionInput, now time.Time) []kernel.FieldError {
	fields := []kernel.FieldError{}
	add := func(ok bool, field, code string) {
		if !ok {
			fields = append(fields, kernel.FieldError{Field: field, Code: code})
		}
	}
	length := utf8.RuneCountInString(strings.TrimSpace(input.Title))
	add(length >= minTitle && length <= maxTitle, "title", "TITLE_LENGTH")
	add(!input.OrderDeadline.Before(now.Add(minOrderLead)), "order_deadline", "DEADLINE_TOO_SOON")
	add(!input.ShopStart.Before(input.OrderDeadline) && input.ShopEnd.After(input.ShopStart) && !input.ShopEnd.After(input.ShopStart.AddDate(0, 0, maxShopDays)), "shop_start", "SHOP_SCHEDULE_INVALID")
	add(!input.ArriveFrom.Before(input.ShopEnd) && !input.ArriveTo.Before(input.ArriveFrom), "arrive_from", "ARRIVAL_INVALID")
	add(input.OrderQuota >= 1 && input.OrderQuota <= maxOrderQuota && input.UnitQuota >= 1 && input.UnitQuota <= maxUnitQuota, "order_quota", "QUOTA_RANGE")
	add(validFee(input.Terms), "fee_bps", "FEE_INVALID")
	add(validSchemes(input), "schemes", "SCHEME_INVALID")
	add(validShipping(input), "shipping_model", "SHIPPING_INVALID")
	add(input.Terms.CompensationBPS >= 0 && input.Terms.CompensationBPS <= maxCompensation, "compensation_bps", "COMPENSATION_RANGE")
	return fields
}

func validFee(terms Terms) bool {
	switch terms.FeeModel {
	case FeePercent:
		return terms.FeeBPS >= minFeeBPS && terms.FeeBPS <= maxFeeBPS
	case FeePerUnit:
		return terms.FeePerUnit > 0
	case FeeFixed:
		return true
	}
	return false
}

func validSchemes(input SessionInput) bool {
	if len(input.Schemes) == 0 {
		return false
	}
	for _, scheme := range input.Schemes {
		switch scheme {
		case SchemeDeposit:
			if input.Terms.DepositBPS < minDepositBPS || input.Terms.DepositBPS > maxDepositBPS {
				return false
			}
		case SchemeFull:
		case SchemeOnHand:
			if input.Handover != HandMeetup {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func validShipping(input SessionInput) bool {
	if input.Handover == HandMeetup {
		return true
	}
	switch input.Terms.ShippingModel {
	case ShipFlat:
		return input.Terms.ShippingFlat >= 0
	case ShipCapped:
		return input.Terms.ShippingEstimate > 0 && input.Terms.ShippingCap >= input.Terms.ShippingEstimate
	case ShipFree:
		return input.Handover == HandExpedit
	}
	return false
}

func ValidateLines(lines []Line) error {
	if len(lines) == 0 || len(lines) > maxLines {
		return kernel.Invalid("lines", "LINES_RANGE")
	}
	for _, line := range lines {
		if line.Qty < 1 || line.Qty > maxLineQty || line.Cap < line.Estimate {
			return kernel.Invalid("lines", "LINE_INVALID")
		}
	}
	return nil
}
