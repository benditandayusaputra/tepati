# Modul auth: akun, sesi, passkey, konfirmasi identitas

Catatan ini menjelaskan kode di `api/internal/auth` dan layar di `app/src/routes/(akun)`, `app/src/routes/app/pengaturan`, serta `app/src/lib/features/akun`. Rujukan spesifikasi: bagian 2 (FR-AUTH, BR-AUTH), 26.5, 26.7, 27.2, dan NFR-06.

## Tujuan

1. Orang bisa mendaftar, memverifikasi email, masuk, lupa kata sandi, dan keluar dari satu atau semua perangkat.
2. Sesi aman: token akses 15 menit, token penyegar dirotasi, dan pemakaian ulang token penyegar mencabut seluruh keluarga sesi.
3. Passkey bisa dipakai untuk masuk dan untuk konfirmasi identitas sebelum aksi penting.
4. Konfirmasi identitas (kata sandi atau passkey) berlaku 10 menit dan menjadi syarat aksi penting di modul lain.

## Lapisan

| Lapisan | Berkas | Isi |
|---|---|---|
| Domain | `domain/validation.go`, `policy.go`, `lockout.go`, `passkey.go`, `returnpath.go`, `errors.go` | Validasi isian, semua batas waktu dan jumlah sebagai konstanta bernama, penguncian, aturan penghitung passkey, jalur kembali yang aman, galat bertipe. Hanya pustaka standar |
| Usecase | `usecase/*.go` | Satu metode satu transaksi. Port kecil di `ports.go`, rekaman data di `records.go` |
| Adaptor HTTP | `adapter/http` | Rute `/auth/...`, DTO, cookie, pemetaan galat ke kode API di `handler.go` |
| Adaptor penyimpanan | `adapter/store` | Repositori di atas kode sqlc `authdb` |
| Adaptor passkey | `adapter/passkeys` | Menerjemahkan tipe usecase ke pembungkus `platform/passkey` |

## Alur data

```mermaid
sequenceDiagram
  participant B as Peramban
  participant S as SvelteKit (proxy)
  participant A as API Go
  participant D as PostgreSQL
  B->>S: POST /masuk (form) atau /api/auth/... (fetch)
  S->>A: permintaan bertanda tangan HMAC, cookie tp_* diteruskan
  A->>D: satu transaksi: sesi, email antrean, audit
  A-->>S: jawaban baku + Set-Cookie
  S-->>B: cookie HttpOnly dipasang di asal yang sama
```

- Peramban tidak pernah melihat token di isi jawaban. Token hanya ada di cookie `tp_akses` (15 menit), `tp_segar` (30 hari), dan `tp_perangkat` (penanda perangkat untuk email perangkat baru).
- `hooks.server.ts` menyegarkan sesi bila cookie akses sudah habis, lalu memuat profil lewat `GET /auth/me`. Rute `/app/*` tanpa sesi dialihkan ke `/masuk?ke=...`.
- Email tidak dikirim di dalam permintaan. Usecase menulis ke `email_outbox` di transaksi yang sama, lalu `platform/mail.Worker` mengirimnya (SMTP di production, hanya antrean di pengembangan dan uji).

## Aturan penting

| ID | Tempat | Catatan |
|---|---|---|
| BR-AUTH-01 | `domain.LoginFailures`, `usecase.attemptLogin` | 5 gagal berturut-turut mengunci akun 15 menit. Email tidak dikenal mendapat galat yang sama dan tetap menjalankan Argon2id supaya waktunya mirip. Penguncian per IP lewat `ratelimit.Window` |
| BR-AUTH-02 | `platform/password` | Argon2id dengan salt acak dan pepper HMAC. Parameter lama di-hash ulang saat masuk berhasil |
| BR-AUTH-03 | `platform/captcha` | Turnstile diverifikasi di server. Gagal, kosong, atau layanan diam berarti `CAPTCHA_FAILED` |
| BR-AUTH-04 | `domain.HashToken`, `IssueEmailToken` | Token 32 byte, disimpan sebagai SHA-256, sekali pakai, token lama dicabut saat token baru dibuat |
| BR-AUTH-05 | `domain.SafeReturnPath`, `app/src/lib/domain/return-path.ts` | Dua pelaksana diuji dengan vektor emas yang sama `api/testdata/golden/return-path.json` |
| BR-AUTH-08 | `usecase.replacePassword` | Reset mencabut semua sesi, memutar kunci Konfirmasi Langsung, dan mengirim email |
| BR-AUTH-09 | `usecase.User.IsVerified` | Akun demo dianggap terverifikasi |
| BR-AUTH-10 | `usecase.saveChallenge`, `consumeChallenge` | Tantangan disimpan sebagai hash, berumur 5 menit, dipakai sekali lewat `UPDATE ... RETURNING` |
| BR-AUTH-11 | `platform/passkey.BeginRegistration` | `residentKey` dan verifikasi pengguna `required`, atestasi `none`, ES256, EdDSA, RS256 |
| BR-AUTH-12 | `domain.HasCounterRegressed`, `usecase.acceptCounter` | Penghitung tidak naik setelah pernah bukan nol menangguhkan passkey, mengirim email, dan menjawab `PASSKEY_CLONED` |
| BR-AUTH-13, FR-AUTH-09 | `usecase.EnsureStepUp`, `confirmIdentity` | Konfirmasi identitas tercatat di baris sesi dan ikut tersalin saat token dirotasi |
| BR-AUTH-14 | `BeginPasskeyRegistration`, `DeletePasskey`, pemicu `webauthn_credentials_limit` | Butuh konfirmasi identitas, maksimal 10 passkey aktif |
| FR-AUTH-21 | `domain.ShouldPromptPasskey` | Ajakan muncul setelah masuk dengan kata sandi ketiga, bisa ditunda 30 hari |
| NFR-06 | `usecase.rotate` | Pemakaian ulang token penyegar mencabut keluarga sesi. Dua permintaan bersamaan dalam 10 detik tidak dianggap pencurian |

Galat ditambahkan ke katalog 29.11 dan perlu dicatat di spesifikasi: `INVALID_CREDENTIALS`, `WRONG_PASSWORD`, `EMAIL_TAKEN`, `EMAIL_ALREADY_VERIFIED`, `LINK_INVALID`, `PASSKEY_LIMIT_REACHED`, `PASSKEY_FAILED`. Teksnya ada di `api/internal/platform/httpx/messages.go`.

## Passkey di peramban

`app/src/lib/features/akun/passkey.ts` memakai Web Authentication API bawaan peramban (`PublicKeyCredential.parseCreationOptionsFromJSON` dan `toJSON`) tanpa pustaka tambahan. Bila fungsi itu tidak ada, pilihan passkey disembunyikan dan Pengaturan menulis "Perangkat ini belum mendukung passkey" (BR-AUTH-18). Halaman masuk juga menjalankan isi otomatis passkey (`mediation: 'conditional'`) bila peramban mendukungnya.

## Yang belum dikerjakan di kartu ini

| Butir | Kartu |
|---|---|
| FR-AUTH-06 onboarding usaha, FR-AUTH-07 profil dan alamat | K-10 |
| FR-AUTH-08 ubah kata sandi, FR-AUTH-11 ubah email | Belum ada kartu. Perlu dibuatkan isu |
| FR-AUTH-13 TOTP admin | Bersama halaman admin, setelah 18 Desember bila halaman admin dipotong |
| Tanda tangan dokumen dengan passkey (bagian E2E-02) | K-12. E2E-02 saat ini memakai konfirmasi identitas sebelum menghapus passkey sebagai pengganti |
| Penyegelan peristiwa passkey ditambah atau dihapus (FR-SIG-01) | K-13 |

## Cara menguji

| Uji | Perintah | Isi |
|---|---|---|
| Unit domain | `make test-go` | Validasi, penguncian, batas waktu, penghitung, nama perangkat, jalur kembali |
| Uji pembelajaran WebAuthn | `go -C api test ./internal/platform/passkey/...` | Autentikator virtual Go (`passkeytest`) memeriksa origin salah, RP ID salah, user verified kosong, tantangan berbeda |
| Integrasi | `make integration` | 27 kasus usecase dengan PostgreSQL sungguhan, termasuk EC-04, EC-114, EC-115, EC-116 dan isolasi 404 passkey milik orang lain |
| Ujung ke ujung | `make e2e` | E2E-01 di Chromium dan WebKit seluler, E2E-02 dengan autentikator virtual CDP |
