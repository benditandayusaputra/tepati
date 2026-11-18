package domain

const (
	jastipCappedShipping = "ACTUAL_CAPPED"
	jastipFlatShipping   = "FLAT"
)

func JastipPaymentReceived(amount int64, cashAccount, tag string) *Builder {
	return NewBuilder().Move(cashAccount, BuyerDeposits, amount, tag)
}

func JastipRefundPaid(amount int64, cashAccount, tag string) *Builder {
	return NewBuilder().Move(BuyerDeposits, cashAccount, amount, tag)
}

func JastipPurchase(amount int64, isFixedPrice bool, cashAccount, tag string) *Builder {
	if isFixedPrice {
		return NewBuilder().Move(Merchandise, cashAccount, amount, tag)
	}
	return NewBuilder().Move(BuyerReceivable, cashAccount, amount, tag)
}

func JastipShippingPaid(amount int64, shippingModel, cashAccount, tag string) *Builder {
	if shippingModel == jastipCappedShipping {
		return NewBuilder().Move(BuyerReceivable, cashAccount, amount, tag)
	}
	return NewBuilder().Move(JastipShipping, cashAccount, amount, tag)
}

type JastipBill struct {
	Goods         int64
	Fee           int64
	Shipping      int64
	ShippingModel string
}

func JastipReceived(bill JastipBill, tag string) *Builder {
	journal := NewBuilder().
		Debit(BuyerDeposits, bill.Goods+bill.Fee+bill.Shipping, tag).
		Credit(BuyerReceivable, bill.Goods, tag).
		Credit(JastipFeeRevenue, bill.Fee, tag)
	switch bill.ShippingModel {
	case jastipCappedShipping:
		journal.Credit(BuyerReceivable, bill.Shipping, tag)
	case jastipFlatShipping:
		journal.Credit(ShippingRevenue, bill.Shipping, tag)
	}
	return journal
}

type JastipDefault struct {
	Goods        int64
	Fee          int64
	Compensation int64
}

func JastipGoodsKept(goods int64, tag string) *Builder {
	return NewBuilder().Move(Merchandise, BuyerReceivable, goods, tag)
}

func JastipBuyerDefault(settlement JastipDefault, tag string) *Builder {
	return JastipGoodsKept(settlement.Goods, tag).
		Debit(BuyerDeposits, settlement.Fee+settlement.Compensation, tag).
		Credit(JastipFeeRevenue, settlement.Fee, tag).
		Credit(CompensationIncome, settlement.Compensation, tag)
}
