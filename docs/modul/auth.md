# Modul auth: akun, sesi, passkey, konfirmasi identitas

Catatan ini menjelaskan kode di `api/internal/auth` dan layar di `app/src/routes/(akun)`, `app/src/routes/app/pengaturan`, serta `app/src/lib/features/akun`. Rujukan spesifikasi: bagian 2 (FR-AUTH, BR-AUTH), 26.5, 26.7, 27.2, dan NFR-06.

## Tujuan

1. Orang bisa mendaftar, memverifikasi email, masuk, lupa kata sandi, dan keluar dari satu atau semua perangkat.
5. Orang bisa mengubah profil (nama, WhatsApp, foto, sampai 5 alamat kirim), mengganti kata sandi, dan mengganti email lewat tautan ke email baru.
2. Sesi aman: token akses 15 menit, token penyegar dirotasi, dan pemakaian ulang token penyegar mencabut seluruh keluarga sesi. Pemakaian ulang dalam 10 detik setelah rotasi dianggap permintaan bersamaan dari peramban yang sama, jadi mendapat token baru di keluarga yang sama, bukan pencabutan (`TestNFR_06_ConcurrentRefreshWithinGraceKeepsSession`). Tanpa itu, dua `load` yang menyegarkan bersamaan membuat respons kedua menghapus cookie dan pengguna keluar sendiri. Bila API tidak bisa dihubungi, halaman `/app` menampilkan galat 503, bukan mengarahkan ke halaman masuk.
3. Passkey bisa dipakai untuk masuk dan untuk konfirmasi identitas sebelum aksi penting.
4. Konfirmasi identitas (kata sandi atau passkey) berlaku 10 menit dan menjadi syarat aksi penting di modul lain.

## Lapisan

| Lapisan | Berkas | Isi |
|---|---|---|
| Domain | `domain/validation.go`, `address.go`, `policy.go`, `lockout.go`, `passkey.go`, `returnpath.go`, `errors.go` | Validasi isian, semua batas waktu dan jumlah sebagai konstanta bernama, penguncian, aturan penghitung passkey, jalur kembali yang aman, galat bertipe. Hanya pustaka standar |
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
| BR-AUTH-08 | `usecase.replacePassword` | Reset dan ganti kata sandi mencabut semua sesi, memutar kunci Konfirmasi Langsung, dan mengirim email `password_changed` |
| FR-AUTH-07 | `usecase.UpdateProfile`, `SetAvatar`, `AddDeliveryAddress`, `domain.NormalizeDeliveryAddress` | Nama dinormalkan, WhatsApp disimpan `62...` dan tampil `08...`. Foto memakai berkas `AVATAR` privat milik sendiri; berkas lain ditolak `FILE_PURPOSE`. Alamat kirim paling banyak 5 lewat pemicu `user_addresses_limit` setelah baris pengguna dikunci; kota tak dikenal menjadi galat isian `city_code` |
| FR-AUTH-08 | `usecase.ChangePassword` | Kata sandi saat ini salah menjadi galat isian `CURRENT_PASSWORD_WRONG` dan dihitung batas gagal per IP. Dalam satu transaksi semua sesi dicabut lalu sesi baru dibuka untuk perangkat ini, jadi pengguna tetap masuk |
| FR-AUTH-11 | `usecase.RequestEmailChange`, `ConfirmEmailChange` | Butuh konfirmasi identitas. Token `CHANGE_EMAIL` menyimpan alamat tujuan di `email_tokens.new_email`, berlaku 24 jam, sekali pakai. Tautan dikirim ke email baru; setelah dipakai, email lama menerima `email_changed` tanpa token. Paling banyak 3 permintaan per jam per pengguna, termasuk yang ditolak `EMAIL_TAKEN`, supaya alamat terdaftar tidak bisa ditebak. Sesi tidak dicabut |
| Akun demo | `usecase.loadChangeableUser` | Akun `is_demo` tidak bisa mengganti kata sandi dan email (`DEMO_ACCOUNT_PROTECTED`, 403) karena dipakai bersama. Nama, foto, dan alamat tetap bisa diubah dan kembali saat setel ulang 02.30. Usulan aturan BR-AUTH-19 |
| BR-AUTH-09 | `usecase.User.IsVerified` | Akun demo dianggap terverifikasi |
| BR-AUTH-10 | `usecase.saveChallenge`, `consumeChallenge` | Tantangan disimpan sebagai hash, berumur 5 menit, dipakai sekali lewat `UPDATE ... RETURNING` |
| BR-AUTH-11 | `platform/passkey.BeginRegistration` | `residentKey` dan verifikasi pengguna `required`, atestasi `none`, ES256, EdDSA, RS256 |
| BR-AUTH-12 | `domain.HasCounterRegressed`, `usecase.acceptCounter` | Penghitung tidak naik setelah pernah bukan nol menangguhkan passkey, mengirim email, dan menjawab `PASSKEY_CLONED` |
| BR-AUTH-13, FR-AUTH-09 | `usecase.EnsureStepUp`, `confirmIdentity` | Konfirmasi identitas tercatat di baris sesi dan ikut tersalin saat token dirotasi |
| BR-AUTH-14 | `BeginPasskeyRegistration`, `DeletePasskey`, pemicu `webauthn_credentials_limit` | Butuh konfirmasi identitas, maksimal 10 passkey aktif |
| FR-AUTH-21 | `domain.ShouldPromptPasskey` | Ajakan muncul setelah masuk dengan kata sandi ketiga, bisa ditunda 30 hari |
| NFR-06 | `usecase.rotate` | Pemakaian ulang token penyegar mencabut keluarga sesi. Dua permintaan bersamaan dalam 10 detik tidak dianggap pencurian |

Galat ditambahkan ke katalog 29.11 dan perlu dicatat di spesifikasi: `INVALID_CREDENTIALS`, `WRONG_PASSWORD`, `EMAIL_TAKEN`, `EMAIL_ALREADY_VERIFIED`, `LINK_INVALID`, `PASSKEY_LIMIT_REACHED`, `PASSKEY_FAILED`, `DEMO_ACCOUNT_PROTECTED`, `ADDRESS_LIMIT_REACHED`, dan galat isian `CURRENT_PASSWORD_WRONG`, `PASSWORD_REPEAT_MISMATCH`, `EMAIL_UNCHANGED`, `POSTAL_CODE_INVALID`. Teksnya ada di `api/internal/platform/httpx/messages.go`.

## Passkey di peramban

`app/src/lib/features/akun/passkey.ts` memakai Web Authentication API bawaan peramban (`PublicKeyCredential.parseCreationOptionsFromJSON` dan `toJSON`) tanpa pustaka tambahan. Bila fungsi itu tidak ada, pilihan passkey disembunyikan dan Pengaturan menulis "Perangkat ini belum mendukung passkey" (BR-AUTH-18). Halaman masuk juga menjalankan isi otomatis passkey (`mediation: 'conditional'`) bila peramban mendukungnya.

## Rute akun dan pengaturan

| Rute API | Isi |
|---|---|
| `GET /auth/me` | Ditambah `whatsapp`, `avatar_file_id`, `is_demo` |
| `PATCH /auth/me` | Simpan nama dan WhatsApp |
| `PUT /auth/me/avatar` | Pasang atau hapus foto (`file_id` null) |
| `GET`, `POST /auth/me/addresses`, `DELETE /auth/me/addresses/:id` | Alamat kirim, urut dari yang terlama. Alamat orang lain 404 |
| `POST /auth/password` | Ganti kata sandi, memasang cookie sesi baru |
| `POST /auth/email-change`, `POST /auth/email-change/confirm` | Minta dan pakai tautan ganti email |

Layar: `/app/pengaturan` (profil, foto, email, alamat kirim, tautan ke Keamanan dan Pemberitahuan dorong, Keluar), `/app/pengaturan/keamanan` (kata sandi, sesi, passkey dengan dialog hapus), `/ganti-email/[token]` (tombol POST supaya pratinjau tautan tidak memakai token), dan `/app/profil` yang dialihkan 308 ke `/app/pengaturan`. Foto profil juga tampil di tombol `MenuAkun`.

Kartu Profil memakai mode edit (`features/akun/KartuEdit.svelte`, `edit.svelte.ts`): isian terkunci lewat `fieldset disabled` sampai tombol Edit ditekan, lalu Edit berganti Batal dan Simpan. Batal memasang ulang isian dari data tersimpan (`{#key}`), jadi ketikan dan gambar yang belum disimpan hilang. Foto yang dipilih langsung tampil sebagai pratinjau `blob:` (CSP `img-src` mengizinkan `blob:`) lewat `features/berkas/draft.svelte.ts`, dan baru diunggah saat Simpan: `prepare` di `submitWithFeedback` mengunggah lalu menaruh `avatar_file_id` atau `remove_avatar_file_id` di formulir, kemudian aksi `profile` memanggil `PATCH /auth/me` dan `PUT /auth/me/avatar`. Unggahan gagal membatalkan simpan dengan toast. Tombol yang sedang menyimpan menampilkan putaran (`Tombol` dengan `isBusy`).

Umpan balik mengikuti 29.9: toast berhasil, galat di bawah isian dengan fokus ke isian pertama yang salah (`ui/focus.ts`), dan toast "Coba lagi" untuk gagal server atau jaringan (`domain/feedback.ts`, `features/akun/submit.ts`).

## Yang belum dikerjakan di kartu ini

| Butir | Kartu |
|---|---|
| FR-AUTH-06 onboarding usaha | K-10 |
| Isi alamat pesanan jastip dari alamat tersimpan (FR-JST-20) | K-52, lewat `GET /auth/me/addresses`. Isu I33 |
| Ubah alamat kirim di tempat (sekarang hapus lalu tambah lagi) | Isu I47 |
| Daftar sesi aktif per perangkat dan keluarkan satu perangkat | Isu I48 |
| Tautan batalkan ganti email di email lama | Isu I50 |
| Hapus akun mandiri (FR-AUTH-15) | Isu I51 |
| FR-AUTH-13 TOTP admin | Bersama halaman admin, setelah 18 Desember bila halaman admin dipotong |
| Tanda tangan dokumen dengan passkey (bagian E2E-02) | K-12. E2E-02 saat ini memakai konfirmasi identitas sebelum menghapus passkey sebagai pengganti |
| Penyegelan peristiwa passkey ditambah atau dihapus (FR-SIG-01) | K-13 |

## Cara menguji

| Uji | Perintah | Isi |
|---|---|---|
| Unit domain | `make test-go` | Validasi, penguncian, batas waktu, penghitung, nama perangkat, jalur kembali |
| Uji pembelajaran WebAuthn | `go -C api test ./internal/platform/passkey/...` | Autentikator virtual Go (`passkeytest`) memeriksa origin salah, RP ID salah, user verified kosong, tantangan berbeda |
| Integrasi | `make integration` | Kasus usecase dengan PostgreSQL sungguhan, termasuk EC-04, EC-114, EC-115, EC-116, isolasi 404 passkey dan alamat milik orang lain, profil, foto, ganti kata sandi, ganti email, dan akun demo |
| Ujung ke ujung | `make e2e` | E2E-01 di Chromium dan WebKit seluler, E2E-02 dengan autentikator virtual CDP, E2E-34 ubah profil, alamat, email, dan kata sandi |
