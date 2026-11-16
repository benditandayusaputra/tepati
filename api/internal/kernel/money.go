package kernel

const (
	BPSDenominator = 10000
	MaxPrice       = 100_000_000
	MaxQty         = 10_000
	MaxCommission  = 5000
)

func RoundHalfUp(numerator, denominator int64) int64 {
	if denominator <= 0 {
		return 0
	}
	return (2*numerator + denominator) / (2 * denominator)
}

func CommissionOf(gross int64, commissionBPS int) int64 {
	return RoundHalfUp(gross*int64(commissionBPS), BPSDenominator)
}

func IsPrice(amount int64) bool {
	return amount >= 0 && amount <= MaxPrice
}

func IsQty(qty int) bool {
	return qty >= 0 && qty <= MaxQty
}

func IsCommission(bps int) bool {
	return bps >= 0 && bps <= MaxCommission
}
