package httpx

import "strings"

const (
	CodeOK                  = "OK"
	CodeValidationFailed    = "VALIDATION_FAILED"
	CodeEmailNotVerified    = "EMAIL_NOT_VERIFIED"
	CodeStepUpRequired      = "STEP_UP_REQUIRED"
	CodeCaptchaFailed       = "CAPTCHA_FAILED"
	CodeRateLimited         = "RATE_LIMITED"
	CodeSessionExpired      = "SESSION_EXPIRED"
	CodeNotFound            = "NOT_FOUND"
	CodeForbidden           = "FORBIDDEN"
	CodePasskeyCloned       = "PASSKEY_CLONED"
	CodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
	CodeInternal            = "INTERNAL"
	CodeInvalidCredentials  = "INVALID_CREDENTIALS"
	CodeEmailTaken          = "EMAIL_TAKEN"
	CodeLinkInvalid         = "LINK_INVALID"
	CodePasskeyLimitReached = "PASSKEY_LIMIT_REACHED"
	CodePasskeyFailed       = "PASSKEY_FAILED"
	CodeAlreadyVerified     = "EMAIL_ALREADY_VERIFIED"
	CodeWrongPassword       = "WRONG_PASSWORD"
	CodeAlreadyOwnsBusiness = "ALREADY_OWNS_BUSINESS"
	CodeProfileIncomplete   = "PROFILE_INCOMPLETE"
	CodeClosureStarted      = "CLOSURE_ALREADY_STARTED"
	CodeDocumentNotOpen     = "DOCUMENT_NOT_OPEN"
)

var fieldCatalog = map[string]string{
	"REQUIRED":                   "Wajib diisi.",
	"NAME_INVALID":               "Nama 2 sampai 80 huruf. Boleh memakai spasi, titik, apostrof, dan tanda hubung.",
	"EMAIL_INVALID":              "Tulis email yang sah, misalnya nama@contoh.id.",
	"PASSWORD_LENGTH":            "Kata sandi 10 sampai 128 karakter.",
	"PASSWORD_IS_EMAIL":          "Kata sandi tidak boleh sama dengan email.",
	"PASSWORD_COMMON":            "Kata sandi ini terlalu umum. Pilih yang lebih sulit ditebak.",
	"WHATSAPP_INVALID":           "Tulis nomor WhatsApp Indonesia, misalnya 0812 3456 7890.",
	"AGE_NOT_CONFIRMED":          "Tepati hanya untuk pengguna berusia 18 tahun ke atas.",
	"TERMS_NOT_ACCEPTED":         "Setujui Ketentuan dan Kebijakan Privasi untuk mendaftar.",
	"PASSKEY_NAME_LENGTH":        "Nama passkey 1 sampai 40 karakter.",
	"FILE_TOO_LARGE":             "Ukuran berkas paling besar 1 MB.",
	"FILE_TYPE":                  "Unggah foto JPG atau PNG.",
	"FILE_PURPOSE":               "Berkas ini tidak bisa dipakai di sini. Unggah ulang.",
	"FILE_SOURCE":                "Ambil foto lewat kamera atau galeri.",
	"ORG_NAME_LENGTH":            "Nama usaha 2 sampai 80 karakter.",
	"TEXT_TOO_LONG":              "Teks terlalu panjang.",
	"CITY_OUTSIDE_PROVINCE":      "Pilih kota di provinsi yang dipilih.",
	"OPTION_UNKNOWN":             "Pilih dari daftar yang tersedia.",
	"COMMISSION_RANGE":           "Komisi 0 sampai 50%, dengan batas bawah tidak melebihi batas atas.",
	"NUMBER_RANGE":               "Angka di luar batas yang diizinkan.",
	"TOO_MANY":                   "Jumlahnya melebihi batas.",
	"LOCATION_OUTSIDE_INDONESIA": "Lokasi harus berada di Indonesia.",
	"ACCOUNT_NUMBER_INVALID":     "Nomor rekening 5 sampai 20 angka.",
	"HOURS_RANGE_INVALID":        "Jam selesai harus setelah jam mulai, dan rentang tidak boleh beririsan.",
	"HOURS_TOO_MANY":             "Paling banyak dua rentang jam per hari.",
	"RECEIVING_OUTSIDE_OPEN":     "Jam terima harus berada di dalam jam buka.",
	"CLOSURE_RANGE_INVALID":      "Waktu selesai tutup harus setelah waktu mulai dan belum lewat.",
	"CLOSURE_REASON_REQUIRED":    "Tulis alasan singkat untuk mitra, 3 sampai 200 karakter.",
	"PICKUP_OUTSIDE_RANGE":       "Waktu ambil barang harus di antara sekarang dan akhir tutup.",
	"STATEMENT_REQUIRED":         "Centang pernyataan untuk menandatangani.",
}

func FieldMessage(code string) string {
	if message, found := fieldCatalog[code]; found {
		return message
	}
	return catalog[CodeValidationFailed]
}

var catalog = map[string]string{
	CodeOK:                  "Berhasil.",
	CodeValidationFailed:    "Periksa kembali isian Anda.",
	CodeEmailNotVerified:    "Verifikasi email Anda dulu untuk melanjutkan.",
	CodeStepUpRequired:      "Konfirmasi identitas dengan passkey atau kata sandi untuk melanjutkan.",
	CodeCaptchaFailed:       "Verifikasi keamanan gagal. Coba lagi.",
	CodeRateLimited:         "Terlalu banyak percobaan. Coba lagi dalam {n} menit.",
	CodeSessionExpired:      "Sesi Anda berakhir. Silakan masuk lagi.",
	CodeNotFound:            "Data tidak ditemukan atau Anda tidak punya akses.",
	CodeForbidden:           "Peran Anda tidak diizinkan melakukan ini.",
	CodePasskeyCloned:       "Passkey ini dinonaktifkan karena pemakaiannya janggal. Masuk dengan kata sandi, lalu buat passkey baru.",
	CodeServiceUnavailable:  "Layanan sedang sibuk. Coba lagi sebentar lagi.",
	CodeInternal:            "Terjadi kesalahan di sistem. Kode: {request_id}.",
	CodeInvalidCredentials:  "Email atau kata sandi salah. Periksa lagi, atau atur ulang kata sandi.",
	CodeEmailTaken:          "Email ini sudah terdaftar. Masuk, atau atur ulang kata sandi.",
	CodeLinkInvalid:         "Tautan ini sudah tidak berlaku. Minta tautan baru.",
	CodePasskeyLimitReached: "Batas 10 passkey tercapai. Hapus salah satu dulu.",
	CodePasskeyFailed:       "Passkey tidak bisa dipakai. Coba lagi, atau masuk dengan kata sandi.",
	CodeAlreadyVerified:     "Email Anda sudah terverifikasi.",
	CodeWrongPassword:       "Kata sandi salah. Periksa lagi, atau pakai passkey.",
	CodeAlreadyOwnsBusiness: "Akun ini sudah punya usaha. Satu akun hanya untuk satu usaha.",
	CodeProfileIncomplete:   "Lengkapi profil dulu: {daftar}.",
	CodeClosureStarted:      "Tutup ini sudah dimulai. Umumkan tutup baru bila perlu memperpanjang.",
	CodeDocumentNotOpen:     "Dokumen ini sudah tidak menunggu tanda tangan.",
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
