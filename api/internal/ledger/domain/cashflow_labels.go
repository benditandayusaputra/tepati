package domain

import (
	"unicode"
	"unicode/utf8"
)

const (
	inflowPrefix  = "Penerimaan "
	outflowPrefix = "Pembayaran "
)

type flowLabels struct {
	inflow  string
	outflow string
}

var (
	salesLabels       = flowLabels{"Penerimaan penjualan", "Pengembalian penjualan"}
	consignmentLabels = flowLabels{"Penjualan barang titipan", "Pembayaran kepada penitip"}
	jastipFeeLabels   = flowLabels{"Penerimaan upah dan ongkir jastip", "Pengembalian upah dan ongkir jastip"}
	creditLabels      = flowLabels{"Penerimaan saldo kredit", "Pengembalian saldo kredit"}
	materialLabels    = flowLabels{"Penjualan bahan", "Pembelian bahan dan kemasan"}
	inventoryLabel    = "Penerimaan dari persediaan"
	taxLabels         = flowLabels{"Penerimaan kembali pajak", "Pembayaran pajak"}
	assetLabels       = flowLabels{"Penjualan aset tetap", "Pembelian aset tetap"}
	assetSaleLabels   = flowLabels{"Penjualan aset tetap", "Penjualan aset tetap"}
)

var cashFlowLabels = map[string]flowLabels{
	ConsignmentSales:   salesLabels,
	DirectSales:        salesLabels,
	FixedPriceSales:    salesLabels,
	CommissionRevenue:  consignmentLabels,
	PayableToConsignor: consignmentLabels,
	JastipFeeRevenue:   jastipFeeLabels,
	ShippingRevenue:    jastipFeeLabels,
	StoreReceivable:    {"Penerimaan dari toko mitra", "Pengembalian ke toko mitra"},
	BuyerReceivable:    {"Penerimaan dari pemesan", "Belanja titipan dan ongkir untuk pemesan"},
	CreditAtConsignor:  creditLabels,
	StoreCreditHeld:    creditLabels,
	BuyerDeposits:      {"Dana pemesan diterima", "Pengembalian dana pemesan"},
	RawMaterials:       materialLabels,
	Packaging:          materialLabels,
	FinishedGoods:      {inventoryLabel, "Biaya produksi"},
	Merchandise:        {inventoryLabel, "Pembelian barang dagang"},
	AccountsPayable:    {"Penerimaan utang usaha", "Pembayaran utang usaha"},
	TaxPayable:         taxLabels,
	IncomeTaxExpense:   taxLabels,
	AccumDepreciation:  assetSaleLabels,
	DisposalGainLoss:   assetSaleLabels,
	OwnerCapital:       {"Setoran modal pemilik", "Pengembalian modal pemilik"},
	Drawings:           {"Pengembalian prive", "Pengambilan prive"},
}

func activityOf(code string) string {
	parent := ParentCode(code)
	switch parent {
	case DisposalGainLoss:
		return ActivityInvesting
	case OwnerCapital, Drawings:
		return ActivityFinancing
	}
	if group := groupOf(parent); group == GroupFixedAsset || group == GroupContraAsset {
		return ActivityInvesting
	}
	return ActivityOperating
}

func groupOf(code string) Group {
	account, _ := AccountByCode(code)
	return account.Group
}

func labelOf(chart Chart, code string, isInflow bool) string {
	labels := labelsFor(chart, code)
	if isInflow {
		return labels.inflow
	}
	return labels.outflow
}

func labelsFor(chart Chart, code string) flowLabels {
	if labels, found := cashFlowLabels[ParentCode(code)]; found {
		return labels
	}
	if groupOf(ParentCode(code)) == GroupFixedAsset {
		return assetLabels
	}
	name := lowerFirst(chart.Name(code))
	return flowLabels{inflowPrefix + name, outflowPrefix + name}
}

func lowerFirst(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	second, _ := utf8.DecodeRuneInString(text[size:])
	if size == 0 || !unicode.IsLower(second) {
		return text
	}
	return string(unicode.ToLower(first)) + text[size:]
}
