# Fondasi: platform API, antarmuka, dan pagar mutu

Catatan ini menjelaskan kerangka yang dipakai semua modul: `api/internal/platform`, `api/internal/testhooks`, `app/src/lib/server`, `app/src/lib/ui`, `e2e`, dan `scripts`.

## API

| Paket | Isi |
|---|---|
| `platform/clock`, `idgen`, `random` | Satu-satunya tempat `time.Now()`, UUIDv7, dan `crypto/rand`. Semua usecase menerima jam, pembangkit ID, dan sumber token lewat antarmuka |
| `platform/config` | Membaca variabel lingkungan dan menolak jalan bila rahasia kosong atau kurang dari 32 karakter (26.7) |
| `platform/httpx` | Bentuk jawaban baku 26.10 (`code`, `message`, `data`, `errors`, `meta.request_id`, `meta.server_time`), katalog pesan 29.11, dan pembaca JSON yang menolak isian tak dikenal |
| `platform/proxysign` | Tanda tangan HMAC-SHA256 atas metode, jalur, waktu, nonce, IP klien, dan hash isi (26.3). Selisih waktu lebih dari 60 detik dan nonce berulang ditolak |
| `platform/database` | Kumpulan koneksi pgx, migrasi goose dari berkas tertanam, dan pembantu galat PostgreSQL. `InTx` ikut transaksi yang sudah ada di konteks, `Nested` membuka savepoint, sehingga usecase lintas modul tetap satu transaksi |
| `kernel` | Galat bersama (`ErrNotFound`, `ValidationError`, `RuleError` dengan kode dan parameter), uang (`RoundHalfUp`, `CommissionOf`), alokasi FEFO, dan format rupiah serta tanggal. Dipetakan ke kode API di satu tempat, `httpx/kernel.go` |
| `platform/deadline`, `platform/notify` | Mesin tenggat dan pemberitahuan dalam aplikasi dengan SSE (lihat `tugas.md`) |
| `platform/qrcode` | Pembungkus pembuat QR dengan uji pembelajaran |
| `platform/mail` | Templat email, antrean `email_outbox`, pekerja yang dibangunkan setelah transaksi, pengirim SMTP |
| `platform/passkey` | Pembungkus `go-webauthn` dengan uji pembelajaran |
| `platform/ratelimit` | Jendela geser per kunci untuk pembatasan laju per IP |
| `testhooks` | Hanya terkompilasi dengan tag `testhooks`, hanya mendengar dari loopback, dan menolak jalan bila `APP_ENV` bukan `test` |

**Jam bisnis dan jam transport.** Jam bisnis (`hooks.Clock()`) bisa dimajukan lewat `POST /__test/clock` untuk menguji tenggat. Verifikasi tanda tangan proxy dan log akses memakai jam sistem, karena selisih 60 detik adalah urusan transport. Bila keduanya disamakan, semua permintaan ditolak setelah jam uji dimajukan.

**Rute uji** (biner bertag `testhooks`):

| Rute | Isi |
|---|---|
| `GET`, `POST /__test/clock` | Baca, atur (`{"set": "..."}`), atau majukan (`{"advance": "72h"}`) jam bisnis |
| `POST /__test/factory/user` | Buat akun uji, terverifikasi atau belum |
| `GET /__test/mailbox?to=` | Baca email di antrean untuk alamat itu |
| `POST /__test/factory/listing`, `product`, `terms`, `store-hours` | Lokasi dan profil usaha di direktori, produk, Kesepakatan dengan butir produk, dan jam buka toko |
| `POST /__test/factory/stock`, `count` | Titipan Masuk yang sudah dikonfirmasi penitip, dan Hitung Sisa oleh toko atau penitip, lewat usecase yang sama |

Skenario yang memajukan jam server diberi tag `@jam` dan berjalan di proyek `chromium-jam` satu per satu setelah proyek lain selesai, karena jam bisnis berlaku untuk semua skenario.

`internal/assembly` merakit modul titipan, Hitung Sisa, Setoran, dan sanggahan beserta port lintas modulnya. `cmd/api` dan `testkit.NewOperations` memakai perakitan yang sama.

Memajukan jam bisnis lewat `POST /__test/clock` juga menjalankan tenggat yang jatuh tempo.

`newApp` mematikan pra-urai multipart (`DisablePreParseMultipartForm`). Bila aktif, fasthttp menormalkan nama header di dalam isi multipart sehingga hash isi berubah dan tanda tangan proxy ditolak. Uji `TestSignedMultipartUploadKeepsBodyBytes` menjaganya.

`make prod-binary-check` membangun kedua biner dan memastikan penanda rute uji ada di biner `testhooks` dan tidak ada di biner produksi.

## Antarmuka

- SvelteKit 3: konfigurasi Kit ada di `vite.config.ts` lewat `sveltekit({...})`. Impor internal memakai subpath import `#lib/...` (diatur di `app/package.json`). Variabel lingkungan dideklarasikan dan divalidasi di `app/src/env.ts`, lalu dibaca dari `$app/env/private` dan `$app/env/public`.
- `#lib/server/api.ts` adalah satu-satunya jalan ke API: menandatangani permintaan, meneruskan cookie `tp_*`, dan memasang `Set-Cookie` dari API ke cookie SvelteKit. Rute `/api/[...path]` memakainya untuk `fetch` dari peramban dan memeriksa header `Origin` untuk permintaan tulis.
- Token desain disalin utuh dari `docs/desain/tokens.css` ke `app/src/app.css`. Huruf Plus Jakarta Sans dan IBM Plex Mono subset Latin disajikan dari `app/static/fonts`.
- Komponen sistem desain ada di `app/src/lib/ui` dan dipamerkan di `/__komponen` (hanya `APP_ENV` development dan test).

## Pagar mutu

| Pagar | Tempat | Isi |
|---|---|---|
| `scripts/commitmsg` | Hook `commit-msg`, CI | Format RK-GIT-02 dan daftar terlarang RK-GIT-04, juga untuk rentang push dan judul serta deskripsi PR |
| `scripts/nocomments` | Hook `pre-commit`, CI | Go lewat `go/parser`, SQL dengan pemindai baris, TypeScript lewat kompilator TypeScript, Svelte lewat parser Svelte, CSS lewat PostCSS |
| golangci-lint | `api/.golangci.yml` | depguard untuk aturan dependensi, funlen 40, gocognit 12, nestif, exhaustive, gosec, gofumpt, goimports |
| ESLint | `app/eslint.config.js` | Fungsi 40 baris, berkas 300 baris dan komponen 200 baris, kompleksitas kognitif 12, tanpa `any`, komentar `eslint-disable` tidak berlaku |
| gitleaks | `.gitleaks.toml` | Pola nilai uji yang sengaja bukan rahasia didaftarkan satu per satu |

## Menjalankan

| Perintah | Isi |
|---|---|
| `make setup` | Pasang alat ke `.bin`, dependensi, hook, dan peramban Playwright |
| `make dev` | PostgreSQL di kontainer `tepati-db` (port 54329), migrasi, API, dan `vite dev`. Butuh `api/.env` dan `app/.env` dari berkas `.env.example` |
| `make check` | Lint, pemeriksa komentar, gitleaks, uji unit, dan pemeriksaan biner produksi |
| `make integration` | Uji integrasi dengan PostgreSQL sungguhan |
| `make e2e` | Playwright dengan API bertag `testhooks` dan `vite preview` |

## Deploy

- **Antarmuka**: proyek Vercel `tepati-app` terhubung ke repo (root `app`, dibangun di Vercel). Setiap push ke `main` otomatis menjadi deploy produksi, cabang lain menjadi pratinjau.
- **API**: citra dibangun di luar VPS, lalu dikirim lewat SSH ke `/srv/tepati/deploy.sh`. Skrip itu memuat citra, lalu `jalankan-api.sh` menjalankan migrasi, menyalakan ulang API, dan memeriksa `/health`.
  - Dari laptop: `TEPATI_VPS=ubuntu@<host> TEPATI_VPS_KEY=<path kunci> make deploy-api`.
  - Dari GitHub Actions: alur `.github/workflows/deploy.yml` setelah alur `e2e` lulus di `main`, bila variabel `DEPLOY_ENABLED=true`. Kunci SSH-nya dibatasi `command="/srv/tepati/deploy.sh",restrict`. Setelah API terpasang, alur itu menjalankan E2E-28 terhadap situs live.

Jangan membangun citra API di VPS. VPS hanya punya 1 GB RAM dan dipakai bersama layanan lain. Percobaan build di sana pada 17 November 2026 membuat VPS kehabisan memori dan layanan lain ikut lambat.

Antarmuka dan API ter-deploy terpisah, jadi perubahan kontrak API harus tetap cocok dengan versi antarmuka sebelumnya sampai keduanya terpasang.

Salinan berkas VPS ada di `scripts/vps/`: `docker-compose.yml` (PostGIS `tepati-db` dan `tepati-api`, bergabung ke jaringan `deploy_default` milik Caddy bersama dengan nama `tepati-api`), `deploy.sh`, `jalankan-api.sh`, `kirim-api.sh`, dan cron setel ulang demo. `.env` hanya ada di VPS.

| Jenis | Nama |
|---|---|
| Secret | `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS` |
| Variabel | `DEPLOY_ENABLED=true`, `LIVE_URL` |
