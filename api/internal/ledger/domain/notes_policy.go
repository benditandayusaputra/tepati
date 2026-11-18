package domain

const (
	notesStatement = "Laporan keuangan ini disusun berdasarkan Standar Akuntansi Keuangan Entitas Mikro, Kecil, dan Menengah (SAK EMKM)."
	notesBasis     = "Dasar akrual dan biaya historis, dalam Rupiah tanpa desimal. Keuangan usaha dipisahkan dari keuangan pemilik."
	assetPolicy    = "Aset tetap dicatat sebesar biaya perolehan dikurangi akumulasi penyusutan. Metode bawaan %s. " +
		"Penyusutan dimulai pada bulan perolehan. Tanah tidak disusutkan. Barang di bawah batas kapitalisasi dibebankan."
	withoutPartner = "Tanpa mitra"
	withoutSession = "Tanpa sesi"
)

var commonPolicies = []string{
	"Periode akuntansi adalah bulan kalender di zona waktu usaha. Tahun buku Januari sampai Desember.",
	"Persediaan dinilai sebesar biaya perolehan dengan rumus rata-rata tertimbang bergerak.",
	assetPolicy,
	"PPh final dicatat sebagai beban pajak pada bulan peredaran bruto.",
	"Jurnal yang sudah diposting tidak diubah. Pembetulan memakai jurnal pembalik dan jurnal baru di periode terbuka.",
}

var rolePolicies = map[Role][]string{
	RoleConsignor: {
		"Penjualan titip jual diakui saat barang terjual menurut Hitung Sisa, sebesar harga jual bruto. Untung toko diakui sebagai beban komisi.",
		"Barang di toko mitra adalah persediaan milik usaha, dipisah dari persediaan di tempat sendiri dan barang dalam pengiriman.",
		"Listrik, gas, dan sewa bulanan yang tidak dicatat per produksi dibebankan saat terjadi.",
	},
	RoleStore: {
		"Barang titipan bukan persediaan toko dan tidak masuk laporan posisi keuangan. Toko mengakui pendapatan komisi sebesar untung toko dan utang kepada penitip sebesar hak penitip.",
	},
	RoleJastiper: {
		"Uang pemesan dicatat sebagai titipan dana. Belanja untuk pemesan dicatat sebagai piutang pemesan. Pendapatan hanya upah jasa, diakui saat barang diterima pemesan.",
		"Jasa titip harga pas diakui sebagai penjualan bruto sebesar harga pas dan HPP sebesar harga beli, saat barang diterima pemesan.",
	},
}

var methodLabels = map[string]string{
	MethodStraightLine: "garis lurus",
	MethodDeclining:    "saldo menurun",
}

var roleActivities = map[Role]string{
	RoleConsignor: "Produsen yang menitipkan produk ke toko mitra",
	RoleStore:     "Toko yang menjualkan barang titipan",
	RoleJastiper:  "Jasa titip belanja",
}

var formLabels = map[string]string{
	TaxpayerIndividual:  "Orang pribadi",
	TaxpayerSoleCompany: "Perseroan perorangan",
	TaxpayerCooperative: "Koperasi",
	TaxpayerOther:       "CV, firma, PT, atau lainnya",
}
