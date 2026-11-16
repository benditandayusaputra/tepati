package domain

import (
	"slices"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	StatusOpen      = "OPEN"
	StatusAccepted  = "ACCEPTED"
	StatusDeclined  = "DECLINED"
	StatusWithdrawn = "WITHDRAWN"
	StatusExpired   = "EXPIRED"

	KindNew        = "NEW"
	KindAddProduct = "ADD_PRODUCT"

	ValidFor         = 14 * 24 * time.Hour
	DeclineCooldown  = 7 * 24 * time.Hour
	MaxNewPerDay     = 10
	minDeclineReason = 3
	maxDeclineReason = 500
	ConsignorType    = "CONSIGNOR"
	StoreType        = "STORE"
)

var (
	ErrNotYourTurn       = kernel.Rule("NOT_YOUR_TURN")
	ErrAlreadyDecided    = kernel.Rule("PROPOSAL_ALREADY_DECIDED")
	ErrAlreadyOpen       = kernel.Rule("PROPOSAL_ALREADY_OPEN")
	ErrPartnershipExists = kernel.Rule("PARTNERSHIP_EXISTS")
	ErrCooldown          = kernel.Rule("PROPOSAL_COOLDOWN")
	ErrLimitReached      = kernel.Rule("PROPOSAL_LIMIT_REACHED")
	ErrNotActive         = kernel.Rule("PARTNERSHIP_NOT_ACTIVE")
)

type Turn struct {
	Status         string
	AwaitingOrgKey string
	AuthorOrgKey   string
}

func (t Turn) EnsureCanRespond(actorOrgKey string) error {
	if t.Status != StatusOpen {
		return ErrAlreadyDecided
	}
	if t.AwaitingOrgKey != actorOrgKey {
		return ErrNotYourTurn
	}
	return nil
}

func (t Turn) EnsureCanWithdraw(actorOrgKey string) error {
	if t.Status != StatusOpen {
		return ErrAlreadyDecided
	}
	if t.AuthorOrgKey != actorOrgKey {
		return kernel.ErrForbidden
	}
	return nil
}

func ValidateDeclineReason(reason string) []kernel.FieldError {
	length := len([]rune(reason))
	if length < minDeclineReason || length > maxDeclineReason {
		return []kernel.FieldError{{Field: "reason", Code: "REASON_LENGTH"}}
	}
	return []kernel.FieldError{}
}

func ArePartnerTypes(fromType, toType string) bool {
	return (fromType == ConsignorType && toType == StoreType) || (fromType == StoreType && toType == ConsignorType)
}

type ItemChange struct {
	ProductKey string
	Fields     []string
	IsNew      bool
}

func ChangedTerms(previous, next Terms) []string {
	changed := []string{}
	checks := []struct {
		field     string
		isChanged bool
	}{
		{"settlement_schedule", previous.SettlementSchedule != next.SettlementSchedule},
		{"payment_term_days", previous.PaymentTermDays != next.PaymentTermDays},
		{"count_rhythm", previous.CountRhythm != next.CountRhythm},
		{"standing_schedule", StandingLabel(previous) != StandingLabel(next)},
		{"notice_cutoff", CutoffLabel(previous) != CutoffLabel(next)},
		{"failed_delivery_fee", previous.FailedDeliveryFee != next.FailedDeliveryFee},
		{"note", previous.Note != next.Note},
	}
	for _, check := range checks {
		if check.isChanged {
			changed = append(changed, check.field)
		}
	}
	return changed
}

func ChangedItems(previous, next []Item) []ItemChange {
	changes := []ItemChange{}
	for _, item := range next {
		index := slices.IndexFunc(previous, func(old Item) bool { return old.ProductKey == item.ProductKey })
		if index < 0 {
			changes = append(changes, ItemChange{ProductKey: item.ProductKey, IsNew: true, Fields: []string{}})
			continue
		}
		if fields := changedItemFields(previous[index], item); len(fields) > 0 {
			changes = append(changes, ItemChange{ProductKey: item.ProductKey, Fields: fields})
		}
	}
	return changes
}

func changedItemFields(previous, next Item) []string {
	fields := []string{}
	if previous.PricingModel != next.PricingModel {
		fields = append(fields, "pricing_model")
	}
	if previous.RetailPrice != next.RetailPrice {
		fields = append(fields, "retail_price")
	}
	if valueOr(previous.DepositPrice) != valueOr(next.DepositPrice) {
		fields = append(fields, "deposit_price")
	}
	if bpsOf(previous) != bpsOf(next) {
		fields = append(fields, "commission_bps")
	}
	return fields
}

func bpsOf(item Item) int {
	if item.CommissionBPS == nil {
		return -1
	}
	return *item.CommissionBPS
}
