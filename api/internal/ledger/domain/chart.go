package domain

import "strings"

type Role string

const (
	RoleConsignor Role = "CONSIGNOR"
	RoleStore     Role = "STORE"
	RoleJastiper  Role = "JASTIPER"
)

type Group string

const (
	GroupCurrentAsset Group = "CURRENT_ASSET"
	GroupFixedAsset   Group = "FIXED_ASSET"
	GroupContraAsset  Group = "CONTRA_ASSET"
	GroupLiability    Group = "LIABILITY"
	GroupEquity       Group = "EQUITY"
	GroupRevenue      Group = "REVENUE"
	GroupCOGS         Group = "COGS"
	GroupExpense      Group = "EXPENSE"
	GroupOther        Group = "OTHER"
	GroupTax          Group = "TAX"
)

const (
	Cash                = "1101"
	Bank                = "1102"
	StoreReceivable     = "1201"
	BuyerReceivable     = "1202"
	CreditAtConsignor   = "1203"
	RawMaterials        = "1301"
	Packaging           = "1302"
	FinishedGoods       = "1303"
	GoodsInTransit      = "1304"
	GoodsAtStores       = "1305"
	Merchandise         = "1306"
	Land                = "1501"
	AccumDepreciation   = "1509"
	AccountsPayable     = "2101"
	PayableToConsignor  = "2102"
	StoreCreditHeld     = "2103"
	BuyerDeposits       = "2104"
	TaxPayable          = "2105"
	OtherPayable        = "2106"
	OwnerCapital        = "3101"
	Drawings            = "3102"
	RetainedEarnings    = "3201"
	ConsignmentSales    = "4101"
	DirectSales         = "4102"
	CommissionRevenue   = "4103"
	JastipFeeRevenue    = "4104"
	FixedPriceSales     = "4105"
	ShippingRevenue     = "4106"
	COGS                = "5101"
	StoreCommission     = "6101"
	UnsoldExpense       = "6102"
	ShrinkageExpense    = "6103"
	DeliveryExpense     = "6104"
	DepreciationExpense = "6108"
	JastipShipping      = "6109"
	CompensationIncome  = "7101"
	RoundingDifference  = "7102"
	DisposalGainLoss    = "7103"
	CompensationExpense = "7201"
	IncomeTaxExpense    = "8101"
)

const (
	TaxpayerIndividual  = "INDIVIDUAL"
	TaxpayerSoleCompany = "SOLE_COMPANY"
	TaxpayerCooperative = "COOPERATIVE"
	TaxpayerOther       = "OTHER"
)

type Account struct {
	Code  string
	Name  string
	Group Group
	roles string
}

var chart = []Account{
	{"1101", "Kas", GroupCurrentAsset, "PTJ"},
	{"1102", "Bank dan dompet digital", GroupCurrentAsset, "PTJ"},
	{"1201", "Piutang toko mitra", GroupCurrentAsset, "P"},
	{"1202", "Piutang pemesan, belanja titipan", GroupCurrentAsset, "J"},
	{"1203", "Saldo kredit di penitip", GroupCurrentAsset, "T"},
	{"1301", "Persediaan bahan baku", GroupCurrentAsset, "P"},
	{"1302", "Persediaan kemasan", GroupCurrentAsset, "P"},
	{"1303", "Persediaan barang jadi", GroupCurrentAsset, "P"},
	{"1304", "Barang dalam pengiriman", GroupCurrentAsset, "P"},
	{"1305", "Persediaan di toko mitra", GroupCurrentAsset, "P"},
	{"1306", "Persediaan barang dagang", GroupCurrentAsset, "TJ"},
	{"1401", "Uang muka dan biaya dibayar di muka", GroupCurrentAsset, "PTJ"},
	{"1501", "Tanah", GroupFixedAsset, "PTJ"},
	{"1502", "Bangunan", GroupFixedAsset, "PTJ"},
	{"1503", "Peralatan dan mesin", GroupFixedAsset, "PTJ"},
	{"1504", "Kendaraan", GroupFixedAsset, "PTJ"},
	{"1505", "Inventaris toko", GroupFixedAsset, "PTJ"},
	{"1509", "Akumulasi penyusutan", GroupContraAsset, "PTJ"},
	{"2101", "Utang usaha", GroupLiability, "PTJ"},
	{"2102", "Utang kepada penitip", GroupLiability, "T"},
	{"2103", "Saldo kredit milik toko", GroupLiability, "P"},
	{"2104", "Titipan dana pemesan", GroupLiability, "J"},
	{"2105", "Utang pajak", GroupLiability, "PTJ"},
	{"2106", "Utang lain-lain", GroupLiability, "PTJ"},
	{"3101", "Modal pemilik", GroupEquity, "PTJ"},
	{"3102", "Prive", GroupEquity, "PTJ"},
	{"3201", "Saldo laba", GroupEquity, "PTJ"},
	{"4101", "Penjualan titip jual", GroupRevenue, "P"},
	{"4102", "Penjualan langsung", GroupRevenue, "PT"},
	{"4103", "Pendapatan komisi titip jual", GroupRevenue, "T"},
	{"4104", "Pendapatan jasa titip", GroupRevenue, "J"},
	{"4105", "Penjualan jastip harga pas", GroupRevenue, "J"},
	{"4106", "Pendapatan ongkir jastip", GroupRevenue, "J"},
	{"5101", "Harga pokok penjualan", GroupCOGS, "PTJ"},
	{"6101", "Beban komisi toko", GroupExpense, "P"},
	{"6102", "Beban barang tak laku dan kedaluwarsa", GroupExpense, "P"},
	{"6103", "Beban selisih dan kehilangan persediaan", GroupExpense, "PTJ"},
	{"6104", "Beban antar dan transportasi", GroupExpense, "PTJ"},
	{"6105", "Beban listrik, air, dan gas", GroupExpense, "PTJ"},
	{"6106", "Beban gaji dan upah", GroupExpense, "PTJ"},
	{"6107", "Beban sewa", GroupExpense, "PTJ"},
	{"6108", "Beban penyusutan", GroupExpense, "PTJ"},
	{"6109", "Beban ongkir jastip", GroupExpense, "J"},
	{"6199", "Beban usaha lain", GroupExpense, "PTJ"},
	{"7101", "Pendapatan kompensasi", GroupOther, "PJ"},
	{"7102", "Selisih pembulatan", GroupOther, "PT"},
	{"7103", "Laba atau rugi pelepasan aset", GroupOther, "PTJ"},
	{"7201", "Beban kompensasi", GroupOther, "T"},
	{"8101", "Beban pajak penghasilan", GroupTax, "PTJ"},
}

var roleLetters = map[Role]string{RoleConsignor: "P", RoleStore: "T", RoleJastiper: "J"}

func AccountsFor(role Role) []Account {
	letter := roleLetters[role]
	accounts := make([]Account, 0, len(chart))
	for _, account := range chart {
		if letter != "" && strings.Contains(account.roles, letter) {
			accounts = append(accounts, account)
		}
	}
	return accounts
}

func AccountByCode(code string) (Account, bool) {
	for _, account := range chart {
		if account.Code == code {
			return account, true
		}
	}
	return Account{}, false
}

func IsDebitNormal(code string) bool {
	switch ParentCode(code) {
	case AccumDepreciation:
		return false
	case Drawings, CompensationExpense:
		return true
	}
	return strings.HasPrefix(code, "1") || strings.HasPrefix(code, "5") || strings.HasPrefix(code, "6") || strings.HasPrefix(code, "8")
}

func CashAccountFor(method string) string {
	if method == "CASH" {
		return Cash
	}
	return Bank
}
