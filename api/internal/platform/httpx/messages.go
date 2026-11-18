package httpx

import "strings"

const (
	CodeOK                     = "OK"
	CodeValidationFailed       = "VALIDATION_FAILED"
	CodeEmailNotVerified       = "EMAIL_NOT_VERIFIED"
	CodeStepUpRequired         = "STEP_UP_REQUIRED"
	CodeCaptchaFailed          = "CAPTCHA_FAILED"
	CodeRateLimited            = "RATE_LIMITED"
	CodeSessionExpired         = "SESSION_EXPIRED"
	CodeNotFound               = "NOT_FOUND"
	CodeForbidden              = "FORBIDDEN"
	CodePasskeyCloned          = "PASSKEY_CLONED"
	CodeServiceUnavailable     = "SERVICE_UNAVAILABLE"
	CodeInternal               = "INTERNAL"
	CodeInvalidCredentials     = "INVALID_CREDENTIALS"
	CodeEmailTaken             = "EMAIL_TAKEN"
	CodeLinkInvalid            = "LINK_INVALID"
	CodePasskeyLimitReached    = "PASSKEY_LIMIT_REACHED"
	CodePasskeyFailed          = "PASSKEY_FAILED"
	CodeAlreadyVerified        = "EMAIL_ALREADY_VERIFIED"
	CodeWrongPassword          = "WRONG_PASSWORD"
	CodeAlreadyOwnsBusiness    = "ALREADY_OWNS_BUSINESS"
	CodeProfileIncomplete      = "PROFILE_INCOMPLETE"
	CodeClosureStarted         = "CLOSURE_ALREADY_STARTED"
	CodeDocumentNotOpen        = "DOCUMENT_NOT_OPEN"
	CodePartnershipNotActive   = "PARTNERSHIP_NOT_ACTIVE"
	CodePartnershipEnding      = "PARTNERSHIP_ENDING"
	CodeProductNotInAgreement  = "PRODUCT_NOT_IN_AGREEMENT"
	CodeCountExceedsStock      = "COUNT_EXCEEDS_STOCK"
	CodePendingDropFirst       = "PENDING_DROP_FIRST"
	CodeDisposalNotAllowed     = "DISPOSAL_NOT_ALLOWED"
	CodeStockChanged           = "STOCK_CHANGED"
	CodeAgreementChanged       = "AGREEMENT_CHANGED"
	CodePeriodAlreadySettled   = "PERIOD_ALREADY_SETTLED"
	CodePaymentExceedsRemain   = "PAYMENT_EXCEEDS_REMAINING"
	CodeProofRequired          = "PROOF_REQUIRED"
	CodeCoolingAckRequired     = "COOLING_ACK_REQUIRED"
	CodeAlreadyAccepted        = "ALREADY_ACCEPTED"
	CodeRejectWindowClosed     = "REJECT_WINDOW_CLOSED"
	CodeDisputeAlreadyOpen     = "DISPUTE_ALREADY_OPEN"
	CodeNotYourTurn            = "NOT_YOUR_TURN"
	CodeProposalAlreadyDecided = "PROPOSAL_ALREADY_DECIDED"
	CodeInviteWrongOrgType     = "INVITE_WRONG_ORG_TYPE"
	CodeProposalLimitReached   = "PROPOSAL_LIMIT_REACHED"
	CodePartnershipHasBlockers = "PARTNERSHIP_HAS_BLOCKERS"
	CodeStoreClosed            = "STORE_CLOSED"
	CodeOutsideReceivingHours  = "OUTSIDE_RECEIVING_HOURS"
	CodeCameraRequired         = "CAMERA_REQUIRED"
	CodeProposalAlreadyOpen    = "PROPOSAL_ALREADY_OPEN"
	CodePartnershipExists      = "PARTNERSHIP_EXISTS"
	CodeProposalCooldown       = "PROPOSAL_COOLDOWN"
	CodeCancelWindowClosed     = "CANCEL_WINDOW_CLOSED"
	CodeWaybillTooEarly        = "WAYBILL_TOO_EARLY"
	CodeAlreadyDecided         = "ALREADY_DECIDED"
	CodeProductArchived        = "PRODUCT_ARCHIVED"
	CodePaymentNotAllowed      = "PAYMENT_NOT_ALLOWED"
	CodeWriteOffTooLarge       = "WRITE_OFF_TOO_LARGE"
	CodeDemoAccountProtected   = "DEMO_ACCOUNT_PROTECTED"
	CodeAddressLimitReached    = "ADDRESS_LIMIT_REACHED"
)

var fieldCatalog = map[string]string{
	"REQUIRED":                    "Wajib diisi.",
	"NAME_INVALID":                "Nama 2 sampai 80 huruf. Boleh memakai spasi, titik, apostrof, dan tanda hubung.",
	"EMAIL_INVALID":               "Tulis email yang sah, misalnya nama@contoh.id.",
	"PASSWORD_LENGTH":             "Kata sandi 10 sampai 128 karakter.",
	"PASSWORD_IS_EMAIL":           "Kata sandi tidak boleh sama dengan email.",
	"PASSWORD_COMMON":             "Kata sandi ini terlalu umum. Pilih yang lebih sulit ditebak.",
	"WHATSAPP_INVALID":            "Tulis nomor WhatsApp Indonesia, misalnya 0812 3456 7890.",
	"TERMS_NOT_ACCEPTED":          "Setujui Ketentuan dan Kebijakan Privasi untuk mendaftar.",
	"PASSKEY_NAME_LENGTH":         "Nama passkey 1 sampai 40 karakter.",
	"FILE_TOO_LARGE":              "Ukuran berkas paling besar 1 MB.",
	"FILE_TYPE":                   "Unggah foto JPG atau PNG.",
	"FILE_PURPOSE":                "Berkas ini tidak bisa dipakai di sini. Unggah ulang.",
	"FILE_SOURCE":                 "Ambil foto lewat kamera atau galeri.",
	"ORG_NAME_LENGTH":             "Nama usaha 2 sampai 80 karakter.",
	"TEXT_TOO_LONG":               "Teks terlalu panjang.",
	"CITY_OUTSIDE_PROVINCE":       "Pilih kota di provinsi yang dipilih.",
	"OPTION_UNKNOWN":              "Pilih dari daftar yang tersedia.",
	"COMMISSION_RANGE":            "Komisi 0 sampai 50%, dengan batas bawah tidak melebihi batas atas.",
	"NUMBER_RANGE":                "Angka di luar batas yang diizinkan.",
	"TOO_MANY":                    "Jumlahnya melebihi batas.",
	"LOCATION_OUTSIDE_INDONESIA":  "Lokasi harus berada di Indonesia.",
	"ACCOUNT_NUMBER_INVALID":      "Nomor rekening 5 sampai 20 angka.",
	"HOURS_RANGE_INVALID":         "Jam selesai harus setelah jam mulai, dan rentang tidak boleh beririsan.",
	"HOURS_TOO_MANY":              "Paling banyak dua rentang jam per hari.",
	"RECEIVING_OUTSIDE_OPEN":      "Jam terima harus berada di dalam jam buka.",
	"CLOSURE_RANGE_INVALID":       "Waktu selesai tutup harus setelah waktu mulai dan belum lewat.",
	"CLOSURE_REASON_REQUIRED":     "Tulis alasan singkat untuk mitra, 3 sampai 200 karakter.",
	"PICKUP_OUTSIDE_RANGE":        "Waktu ambil barang harus di antara sekarang dan akhir tutup.",
	"STATEMENT_REQUIRED":          "Centang pernyataan untuk menandatangani.",
	"SKU_TAKEN":                   "SKU ini sudah dipakai produk lain.",
	"SKU_FORMAT":                  "SKU 3 sampai 20 huruf besar, angka, atau tanda hubung.",
	"PRICE_RANGE":                 "Harga Rp0 sampai Rp100.000.000.",
	"DEPOSIT_ABOVE_RETAIL":        "Harga setor tidak boleh melebihi harga jual.",
	"QTY_RANGE":                   "Jumlah 1 sampai 10.000.",
	"EXPIRY_BEFORE_DROP":          "Tanggal kedaluwarsa tidak boleh sebelum tanggal titip.",
	"RETURNED_ABOVE_REMAINING":    "Jumlah dikembalikan tidak boleh melebihi sisa fisik.",
	"RETURN_REASON_REQUIRED":      "Pilih alasan pengembalian.",
	"NOTE_LENGTH":                 "Catatan 20 sampai 1.000 karakter.",
	"PROOF_REQUIRED":              "Unggah bukti pembayaran berupa foto atau PDF.",
	"PHOTO_REQUIRED":              "Ambil minimal satu foto.",
	"CONDITION_PHOTO_REQUIRED":    "Kondisi selain baik wajib berfoto.",
	"ITEMS_REQUIRED":              "Pilih minimal satu produk.",
	"PAYMENT_METHOD_UNKNOWN":      "Pilih cara bayar dari daftar penitip.",
	"AMOUNT_RANGE":                "Jumlah minimal Rp1.",
	"OCCURRED_AT_RANGE":           "Waktu boleh mundur paling lama 3 hari dan tidak di masa depan.",
	"ENDING_TOO_SOON":             "Tanggal berakhir paling cepat 7 hari dari hari ini.",
	"REASON_LENGTH":               "Tulis alasan 3 sampai 500 karakter.",
	"MESSAGE_CONTACT":             "Nomor telepon dan tautan tidak boleh ditulis di sini.",
	"ACCOUNT_UNKNOWN":             "Pilih akun dari bagan akun usaha ini.",
	"START_TOO_EARLY":             "Tanggal mulai paling jauh awal bulan lalu dan tidak di masa depan.",
	"LEDGER_SETTINGS_INVALID":     "Periksa pengaturan pembukuan.",
	"PURCHASE_INVALID":            "Isi jumlah kemasan, isi per kemasan, harga, dan sumber uang.",
	"QTY_INVALID":                 "Jumlah tidak boleh kurang dari 0.",
	"MATERIAL_EXISTS":             "Nama bahan ini sudah ada.",
	"MATERIAL_INVALID":            "Nama bahan 2 sampai 80 karakter dan satuan dari daftar.",
	"RECIPE_INVALID":              "Isi hasil per adonan dan minimal satu bahan.",
	"RECIPE_REQUIRED":             "Buat resep produk ini dulu.",
	"PAID_FROM_INVALID":           "Pilih sumber uang.",
	"ASSET_INVALID":               "Periksa nama, harga perolehan, nilai residu, dan masa manfaat.",
	"BELOW_CAPITALIZATION":        "Harga di bawah batas kapitalisasi. Catat sebagai beban lewat Catat transaksi.",
	"DECLINING_NEEDS_WHOLE_YEARS": "Saldo menurun hanya untuk masa manfaat kelipatan 12 bulan.",
	"DISPOSAL_INVALID":            "Isi hasil pelepasan dan akun penerima.",
	"TRANSACTION_INVALID":         "Pilih jenis transaksi, akun, dan jumlah lebih dari 0.",
	"DESCRIPTION_INVALID":         "Keterangan 1 sampai 300 karakter.",
	"MARGIN_TOO_HIGH":             "Komisi ditambah target margin harus kurang dari 100%.",
	"DATE_INVALID":                "Isi tanggal dengan benar.",
	"TITLE_LENGTH":                "Judul 5 sampai 80 karakter.",
	"DEADLINE_TOO_SOON":           "Batas pesan paling cepat 1 jam dari sekarang.",
	"SHOP_SCHEDULE_INVALID":       "Belanja mulai setelah batas pesan dan paling lama 14 hari.",
	"ARRIVAL_INVALID":             "Perkiraan tiba mulai setelah belanja selesai.",
	"QUOTA_RANGE":                 "Kuota pesanan 1 sampai 200 dan unit 1 sampai 2.000.",
	"FEE_INVALID":                 "Upah persen 1% sampai 30%, atau upah per unit lebih dari 0.",
	"SCHEME_INVALID":              "Pilih skema bayar yang sesuai. DP 10% sampai 90%, bayar saat terima hanya untuk ketemuan.",
	"SHIPPING_INVALID":            "Periksa model ongkir. Ongkir dihitung saat kirim wajib punya perkiraan dan batas.",
	"COMPENSATION_RANGE":          "Kompensasi wanprestasi 0% sampai 25%.",
	"LINES_RANGE":                 "Pilih 1 sampai 30 barang.",
	"LINE_INVALID":                "Jumlah 1 sampai 100 dan batas harga tidak lebih kecil dari perkiraan.",
	"ITEM_INVALID":                "Nama barang 2 sampai 80 karakter dan perkiraan harga lebih dari Rp0.",
	"SESSION_INVALID":             "Periksa isian sesi.",
	"SHOPPING_INVALID":            "Isi jumlah terbeli dan total baris di struk.",
	"SHIPPING_ABOVE_CAP":          "Ongkir melebihi batas yang disepakati.",
	"REVIEW_INVALID":              "Beri bintang 1 sampai 5 dan komentar paling banyak 500 karakter.",
	"RANGE_TOO_LONG":              "Rentang paling panjang 366 hari.",
	"PRESET_UNKNOWN":              "Pilih rentang dari daftar.",
	"ACCOUNT_NAME_LENGTH":         "Nama akun 2 sampai 80 karakter.",
	"ACCOUNT_INACTIVE":            "Akun ini sudah nonaktif. Pilih akun lain atau aktifkan lagi di Bagan akun.",
	"CASH_ACCOUNT_INVALID":        "Pilih akun kas atau bank.",
	"NTPN_INVALID":                "NTPN 16 huruf atau angka sesuai bukti setor.",
	"TAX_PAID_ON_RANGE":           "Tanggal setor harus setelah masa {bulan} berakhir dan tidak lewat hari ini.",
	"ASSET_BEFORE_START":          "Tanggal perolehan sebelum mulai pembukuan. Catat aset ini lewat saldo awal.",
	"DISPOSAL_DATE_INVALID":       "Tanggal lepas harus setelah bulan penyusutan terakhir yang sudah diposting dan tidak lewat hari ini.",
	"DEADLINE_INVALID":            "Batas pesan baru harus lebih lambat dari yang lama, paling cepat 1 jam dari sekarang, dan sebelum belanja mulai.",
	"QUOTA_LOWERED":               "Kuota hanya bisa ditambah, sampai 200 pesanan dan 2.000 unit.",
	"DESCRIPTION_LENGTH":          "Deskripsi paling banyak 1.000 karakter.",
	"REPLY_LENGTH":                "Balasan 1 sampai 500 karakter.",
	"PER_BUYER_RANGE":             "Batas per pemesan 1 sampai 100.",
	"CURSOR_INVALID":              "Halaman daftar sudah tidak berlaku. Buka lagi dari halaman pertama.",
	"CURRENT_PASSWORD_WRONG":      "Kata sandi saat ini tidak cocok. Periksa lagi, atau atur ulang lewat Lupa kata sandi.",
	"PASSWORD_REPEAT_MISMATCH":    "Ulangan kata sandi baru belum sama.",
	"EMAIL_UNCHANGED":             "Email baru sama dengan email sekarang. Tulis alamat lain.",
	"POSTAL_CODE_INVALID":         "Kode pos 5 angka, atau kosongkan.",
}

func FieldMessage(code string) string {
	if message, found := fieldCatalog[code]; found {
		return message
	}
	return catalog[CodeValidationFailed]
}

var catalog = map[string]string{
	CodeOK:                       "Berhasil.",
	CodeValidationFailed:         "Periksa kembali isian Anda.",
	CodeEmailNotVerified:         "Verifikasi email Anda dulu untuk melanjutkan.",
	CodeStepUpRequired:           "Konfirmasi identitas dengan passkey atau kata sandi untuk melanjutkan.",
	CodeCaptchaFailed:            "Verifikasi keamanan gagal. Coba lagi.",
	CodeRateLimited:              "Terlalu banyak percobaan. Coba lagi dalam {n} menit.",
	CodeSessionExpired:           "Sesi Anda berakhir. Silakan masuk lagi.",
	CodeNotFound:                 "Data tidak ditemukan atau Anda tidak punya akses.",
	CodeForbidden:                "Peran Anda tidak diizinkan melakukan ini.",
	CodePasskeyCloned:            "Passkey ini dinonaktifkan karena pemakaiannya janggal. Masuk dengan kata sandi, lalu buat passkey baru.",
	CodeServiceUnavailable:       "Layanan sedang sibuk. Coba lagi sebentar lagi.",
	CodeInternal:                 "Terjadi kesalahan di sistem. Kode: {request_id}.",
	CodeInvalidCredentials:       "Email atau kata sandi salah. Periksa lagi, atau atur ulang kata sandi.",
	CodeEmailTaken:               "Email ini sudah terdaftar. Masuk, atau atur ulang kata sandi.",
	CodeLinkInvalid:              "Tautan ini sudah tidak berlaku. Minta tautan baru.",
	CodePasskeyLimitReached:      "Batas 10 passkey tercapai. Hapus salah satu dulu.",
	CodePasskeyFailed:            "Passkey tidak bisa dipakai. Coba lagi, atau masuk dengan kata sandi.",
	CodeAlreadyVerified:          "Email Anda sudah terverifikasi.",
	CodeWrongPassword:            "Kata sandi salah. Periksa lagi, atau pakai passkey.",
	CodeAlreadyOwnsBusiness:      "Akun ini sudah punya usaha. Satu akun hanya untuk satu usaha.",
	CodeProfileIncomplete:        "Lengkapi profil dulu: {daftar}.",
	CodeClosureStarted:           "Tutup ini sudah dimulai. Umumkan tutup baru bila perlu memperpanjang.",
	CodeDocumentNotOpen:          "Dokumen ini sudah tidak menunggu tanda tangan.",
	CodePartnershipNotActive:     "Kemitraan ini sudah tidak aktif.",
	CodePartnershipEnding:        "Kemitraan sedang diakhiri. Titipan baru tidak bisa dicatat.",
	CodeProductNotInAgreement:    "Produk ini belum ada di kesepakatan. Usulkan dulu lewat Ajuan.",
	CodeCountExceedsStock:        "Sisa melebihi stok tercatat ({n}). Catat dulu titipan yang belum dicatat.",
	CodePendingDropFirst:         "Ada titipan dari mitra ini yang belum Anda konfirmasi. Selesaikan dulu.",
	CodeDisposalNotAllowed:       "Beri tahu penitip dulu dan tunggu 3 hari sebelum memusnahkan.",
	CodeStockChanged:             "Stok baru saja berubah. Lembar hitung dimuat ulang, periksa lagi isiannya.",
	CodeAgreementChanged:         "Kesepakatan sudah berubah ke versi {n}. Tinjau lagi catatan ini.",
	CodePeriodAlreadySettled:     "Tanggal ini sudah masuk Setoran {no}.",
	CodePaymentExceedsRemain:     "Jumlah melebihi sisa tagihan ({Rp}).",
	CodeProofRequired:            "Unggah bukti pembayaran berupa foto atau PDF.",
	CodeCoolingAckRequired:       "Rekening ini baru diganti. Centang pernyataan setelah Anda memastikannya.",
	CodeAlreadyAccepted:          "Dokumen ini sudah Anda setujui lewat pembayaran, sehingga tidak bisa ditolak.",
	CodeRejectWindowClosed:       "Waktu untuk menolak catatan ini sudah lewat sejak {waktu}.",
	CodeDisputeAlreadyOpen:       "Catatan ini sedang disanggah. Lanjutkan di halaman sanggahan.",
	CodeNotYourTurn:              "Menunggu tanggapan dari {pihak}.",
	CodeProposalAlreadyDecided:   "Ajuan ini sudah diputuskan.",
	CodeInviteWrongOrgType:       "Undangan ini untuk {penitip atau toko}.",
	CodeProposalLimitReached:     "Batas 10 ajuan baru per hari tercapai. Coba lagi besok.",
	CodePartnershipHasBlockers:   "Belum bisa diakhiri: {daftar langkah}.",
	CodeStoreClosed:              "Toko tutup pada {tanggal}. Toko buka lagi {tanggal buka}.",
	CodeOutsideReceivingHours:    "Toko menerima titipan pukul {jam}. Pilih waktu di rentang itu.",
	CodeCameraRequired:           "Ambil foto langsung dengan kamera. Foto dari galeri tidak diterima untuk bukti ini.",
	CodeProposalAlreadyOpen:      "Masih ada ajuan terbuka dengan usaha ini. Lanjutkan ajuan itu.",
	CodePartnershipExists:        "Anda sudah bermitra dengan usaha ini. Pakai ajuan perubahan untuk mengubah syarat.",
	CodeProposalCooldown:         "Ajuan ke usaha ini baru ditolak. Coba lagi mulai {tanggal}.",
	CodeCancelWindowClosed:       "Waktu untuk membatalkan catatan ini sudah lewat.",
	CodeWaybillTooEarly:          "Surat Jalan paling cepat dibuat 3 jam sebelum toko menerima titipan pukul {jam}. Untuk hari lain, buat Rencana Antar.",
	CodeAlreadyDecided:           "Catatan ini sudah diputuskan.",
	CodeProductArchived:          "Produk ini sudah diarsipkan. Aktifkan lagi untuk memakainya.",
	CodePaymentNotAllowed:        "Setoran ini tidak bisa dibayar sekarang.",
	CodeWriteOffTooLarge:         "Selisih hanya bisa ditutup bila sisa tagihan Rp500 atau kurang.",
	"MATERIAL_INSUFFICIENT":      "Stok {bahan} tinggal {n}. Catat pembelian yang terlewat atau opname dulu.",
	"QUOTA_FULL":                 "Kuota sesi ini sudah penuh.",
	"TRUST_LIMIT_REACHED":        "Jastiper ini sedang mencapai batas dana titipannya. Pilih bayar saat terima atau coba lagi nanti.",
	"SESSION_NOT_OPEN":           "Sesi ini sudah tidak menerima pesanan.",
	"SESSION_FROZEN":             "Sesi ini dibekukan sementara.",
	"UNRESOLVED_ITEMS":           "Masih ada barang yang belum diputuskan.",
	"BALANCE_NOT_PAID":           "Pelunasan belum terkonfirmasi. Barang belum bisa dikirim.",
	"ORDER_ACTION_NOT_ALLOWED":   "Langkah ini tidak bisa dilakukan pada status pesanan sekarang.",
	"JASTIPER_ONLY":              "Fitur ini untuk usaha jastip.",
	"ORDER_LIMIT_REACHED":        "Anda sudah punya 3 pesanan berjalan di sesi ini.",
	"SHOPPING_WINDOW_CLOSED":     "Nota Belanja hanya bisa dicatat sekitar jadwal belanja sesi.",
	"YIELD_ZERO":                 "Hasil produksi harus lebih dari 0.",
	"PERIOD_LOCKED":              "Periode {bulan} sudah ditutup. Pilih tanggal di periode yang masih terbuka.",
	"JOURNAL_UNBALANCED":         "Debit {debit} dan kredit {kredit} belum sama.",
	"CLOSING_BLOCKED":            "Tutup buku belum bisa: {daftar}.",
	"LEDGER_NOT_ACTIVE":          "Aktifkan pembukuan dulu.",
	"LEDGER_ALREADY_ACTIVE":      "Pembukuan usaha ini sudah aktif.",
	"JOURNAL_ALREADY_REVERSED":   "Jurnal ini sudah dibalik.",
	"ASSET_ALREADY_DISPOSED":     "Aset ini sudah dilepas.",
	"PERIOD_ALREADY_CLOSED":      "Periode ini sudah ditutup.",
	CodeDemoAccountProtected:     "Akun demo dipakai bersama, jadi email dan kata sandinya tidak bisa diganti. Daftar akun sendiri untuk mencoba fitur ini.",
	CodeAddressLimitReached:      "Paling banyak 5 alamat kirim. Hapus salah satu alamat dulu.",
	"SUBACCOUNT_LIMIT":           "Akun ini sudah punya 99 subakun.",
	"ACCOUNT_CODE_TAKEN":         "Kode subakun baru saja dipakai. Coba simpan lagi.",
	"ACCOUNT_SYSTEM":             "Akun bawaan tidak bisa dinonaktifkan.",
	"ACCOUNT_HAS_BALANCE":        "Subakun ini masih bersaldo {saldo}. Pindahkan saldonya lewat jurnal dulu.",
	"PERIOD_NOT_REOPENABLE":      "Hanya periode tertutup terakhir yang bisa dibuka kembali.",
	"TAX_NOT_ELIGIBLE":           "Bentuk usaha ini tidak bisa memakai PPh final UMKM.",
	"TAX_MONTH_OPEN":             "Masa pajak {bulan} belum berakhir.",
	"TAX_NOTHING_DUE":            "Tidak ada PPh final untuk masa {bulan}.",
	"TAX_ALREADY_PAID":           "Setor PPh final masa {bulan} sudah dicatat.",
	"CANNOT_CANCEL_BOUGHT":       "Barang yang sudah dibeli tidak bisa dibatalkan.",
	"SESSION_ACTION_NOT_ALLOWED": "Langkah ini tidak bisa dilakukan pada status sesi sekarang.",
}

func Message(code string, params map[string]string) string {
	message, found := catalog[code]
	if !found {
		message = catalog[CodeInternal]
	}
	for name, value := range params {
		message = strings.ReplaceAll(message, "{"+name+"}", value)
	}
	return message
}
