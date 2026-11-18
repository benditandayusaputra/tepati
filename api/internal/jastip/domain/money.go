package domain

import "github.com/benditandayusaputra/tepati/api/internal/kernel"

const (
	FeePercent  = "PERCENT"
	FeePerUnit  = "PER_UNIT"
	FeeFixed    = "FIXED_PRICE"
	ShipFlat    = "FLAT"
	ShipCapped  = "ACTUAL_CAPPED"
	ShipFree    = "FREE"
	HandMeetup  = "MEETUP"
	HandCourier = "LOCAL_COURIER"
	HandExpedit = "EXPEDITION"

	SchemeDeposit = "DEPOSIT"
	SchemeFull    = "FULL_UPFRONT"
	SchemeOnHand  = "PAY_ON_HANDOVER"

	capMarkupBPS        = 1000
	thousand            = 1000
	shippingRefundGrace = 5000
)

type Terms struct {
	FeeModel         string
	FeeBPS           int64
	FeePerUnit       int64
	FeeMinimum       int64
	ShippingModel    string
	ShippingFlat     int64
	ShippingEstimate int64
	ShippingCap      int64
	DepositBPS       int64
	CompensationBPS  int64
}

type Line struct {
	Qty       int64
	Estimate  int64
	Cap       int64
	Bought    int64
	LineTotal int64
	IsBought  bool
}

type Estimate struct {
	Goods    int64
	Fee      int64
	Shipping int64
	Total    int64
	Max      int64
	Upfront  int64
}

func DefaultCap(estimate int64) int64 {
	raw := estimate + kernel.RoundHalfUp(estimate*capMarkupBPS, kernel.BPSDenominator)
	return ceilTo(raw, thousand)
}

func ceilTo(amount, step int64) int64 {
	return (amount + step - 1) / step * step
}

func EstimateOf(lines []Line, terms Terms, handover, scheme string) Estimate {
	var goods, capped int64
	estimateFees, capFees := make([]int64, 0, len(lines)), make([]int64, 0, len(lines))
	var units int64
	for _, line := range lines {
		goods += line.Qty * line.Estimate
		capped += line.Qty * line.Cap
		units += line.Qty
		estimateFees = append(estimateFees, line.Qty*line.Estimate)
		capFees = append(capFees, line.Qty*line.Cap)
	}
	result := Estimate{Goods: goods}
	result.Fee = terms.feeOf(estimateFees, units)
	result.Shipping = terms.shippingEstimate(handover)
	result.Total = result.Goods + result.Fee + result.Shipping
	result.Max = capped + terms.feeOf(capFees, units) + terms.shippingCap(handover)
	result.Upfront = terms.upfront(result.Total, scheme)
	return result
}

func (t Terms) feeOf(lineAmounts []int64, units int64) int64 {
	var fee int64
	switch t.FeeModel {
	case FeePercent:
		for _, amount := range lineAmounts {
			fee += kernel.RoundHalfUp(amount*t.FeeBPS, kernel.BPSDenominator)
		}
	case FeePerUnit:
		fee = t.FeePerUnit * units
	default:
		return 0
	}
	if units == 0 {
		return 0
	}
	return max(fee, t.FeeMinimum)
}

func (t Terms) shippingEstimate(handover string) int64 {
	if handover == HandMeetup {
		return 0
	}
	switch t.ShippingModel {
	case ShipFlat:
		return t.ShippingFlat
	case ShipCapped:
		return t.ShippingEstimate
	}
	return 0
}

func (t Terms) shippingCap(handover string) int64 {
	if handover == HandMeetup {
		return 0
	}
	switch t.ShippingModel {
	case ShipFlat:
		return t.ShippingFlat
	case ShipCapped:
		return t.ShippingCap
	}
	return 0
}

func (t Terms) upfront(total int64, scheme string) int64 {
	switch scheme {
	case SchemeDeposit:
		return ceilTo(kernel.RoundHalfUp(total*t.DepositBPS, kernel.BPSDenominator), thousand)
	case SchemeFull:
		return total
	}
	return 0
}

type Bill struct {
	Goods    int64
	Fee      int64
	Shipping int64
	Total    int64
}

func BillOf(lines []Line, terms Terms, handover string, lockedShipping int64) Bill {
	amounts := []int64{}
	var goods, units int64
	for _, line := range lines {
		if !line.IsBought || line.Bought == 0 {
			continue
		}
		amounts = append(amounts, line.LineTotal)
		goods += line.LineTotal
		units += line.Bought
	}
	bill := Bill{Goods: goods, Fee: terms.feeOf(amounts, units)}
	if units > 0 {
		bill.Shipping = terms.finalShipping(handover, lockedShipping)
	}
	bill.Total = bill.Goods + bill.Fee + bill.Shipping
	return bill
}

func (t Terms) finalShipping(handover string, locked int64) int64 {
	if handover == HandMeetup {
		return 0
	}
	switch t.ShippingModel {
	case ShipFlat:
		return t.ShippingFlat
	case ShipCapped:
		return locked
	}
	return 0
}

func IsAboveCap(line Line, lineTotal, bought int64) bool {
	return lineTotal > bought*line.Cap
}

type Default struct {
	Fee          int64
	Compensation int64
	Withheld     int64
	Refund       int64
}

func DefaultSettlement(bill Bill, paid, compensationBPS int64) Default {
	compensation := kernel.RoundHalfUp(bill.Goods*compensationBPS, kernel.BPSDenominator)
	withheld := max(min(bill.Fee+compensation, paid), 0)
	fee := min(bill.Fee, withheld)
	return Default{Fee: fee, Compensation: withheld - fee, Withheld: withheld, Refund: max(paid-withheld, 0)}
}

func ShippingRefund(locked, receipt int64) int64 {
	return max(locked-receipt, 0)
}

func CanWaiveShippingRefund(amount int64) bool {
	return amount <= shippingRefundGrace
}
