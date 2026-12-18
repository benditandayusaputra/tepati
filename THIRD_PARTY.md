# Pihak ketiga

Semua komponen antarmuka, ikon, ilustrasi, dan templat email ditulis tim. Pustaka di bawah dipakai sebagai dependensi, bukan templat UI atau kit komponen (rulebook bagian G.5, RK-AMAN-04). Versi dikunci di `api/go.mod` dan `pnpm-lock.yaml`.

## API (Go)

| Pustaka | Versi | Lisensi | Kegunaan |
|---|---|---|---|
| github.com/gofiber/fiber/v3 | 3.7.0 | MIT | Kerangka HTTP |
| github.com/go-webauthn/webauthn | 0.18.2 | BSD-3-Clause | Verifikasi passkey di server |
| github.com/jackc/pgx/v5 | 5.13.0 | MIT | Driver PostgreSQL |
| github.com/pressly/goose/v3 | 3.30.1 | MIT | Migrasi basis data |
| github.com/google/uuid | 1.6.0 | BSD-3-Clause | UUIDv7 |
| golang.org/x/crypto | 0.59.0 | BSD-3-Clause | Argon2id |
| github.com/signintech/gopdf | 0.38.4 | MIT | PDF resmi dokumen (ADR 0004) |
| rsc.io/qr | 0.2.0 | BSD-3-Clause | Kode QR di PDF menuju `/cek` |
| golang.org/x/text | 0.44.0 | BSD-3-Clause | Normalisasi NFC untuk JSON kanonik (BR-DOC-01) |
| github.com/SherClockHolmes/webpush-go | 1.4.0 | MIT | Mengirim pemberitahuan dorong Web Push dengan VAPID (FR-NTF-08) |
| github.com/golang-jwt/jwt/v5 | 5.3.1 | MIT | Dependensi tidak langsung webpush-go untuk tanda tangan VAPID |

## Antarmuka dan uji (JavaScript)

| Pustaka | Lisensi | Kegunaan |
|---|---|---|
| svelte, @sveltejs/kit, @sveltejs/vite-plugin-svelte, @sveltejs/adapter-vercel | MIT | Kerangka antarmuka |
| @sveltejs/adapter-node | MIT | Menjalankan antarmuka sebagai server Node di VPS, dipasang saat citra dibangun |
| vite, vitest, @vitest/coverage-v8 | MIT | Build dan uji unit |
| tailwindcss, @tailwindcss/vite | MIT | Utilitas CSS dari token desain |
| typescript | Apache-2.0 | Bahasa dan pemeriksa komentar |
| svelte-check | MIT | Pemeriksa tipe Svelte |
| eslint, @eslint/js, typescript-eslint, eslint-plugin-svelte, globals | MIT | Lint |
| eslint-plugin-sonarjs | LGPL-3.0-only | Aturan kompleksitas kognitif, hanya alat pengembangan |
| prettier, prettier-plugin-svelte, prettier-plugin-tailwindcss | MIT | Format |
| postcss | MIT | Pemeriksa komentar CSS |
| @playwright/test | Apache-2.0 | Uji ujung ke ujung |
| @axe-core/playwright | MPL-2.0 | Pemeriksaan aksesibilitas di uji |
| uqr | MIT | Membuat matriks QR di peramban untuk Konfirmasi Langsung tanpa sinyal |
| jsqr | Apache-2.0 | Membaca QR dari kamera atau foto untuk Konfirmasi Langsung |
| leaflet | BSD-2-Clause | Peta interaktif di halaman Cari mitra |
| @types/leaflet | MIT | Tipe Leaflet, hanya alat pengembangan |

## Alat

| Alat | Lisensi | Catatan |
|---|---|---|
| sqlc 1.31.1 | MIT | Dijalankan dari citra Docker `sqlc/sqlc` |
| golangci-lint 2.15.0 | GPL-3.0 | Hanya alat pengembangan, tidak ikut dibangun |
| gitleaks 8.30.1 | MIT | Pemindai rahasia |

## Huruf, data, dan layanan

| Aset | Lisensi | Catatan |
|---|---|---|
| Plus Jakarta Sans (Tokotype) | SIL Open Font License 1.1 | Subset Latin di `app/static/fonts`, diambil dari paket Fontsource |
| IBM Plex Mono | SIL Open Font License 1.1 | Subset Latin di `app/static/fonts` |
| Plus Jakarta Sans dan IBM Plex Mono (TTF) | SIL Open Font License 1.1 | Ditanam di `api/internal/platform/pdf/fonts` untuk PDF resmi |
| cahyadsn/wilayah | MIT | Kode dan nama 38 provinsi serta 514 kota dan kabupaten di migrasi `00005_wilayah.sql`. Zona waktu per provinsi diisi tim |
| SecLists `10k-most-common.txt` | MIT | Daftar 10.000 kata sandi terumum di `api/internal/auth/domain/common_passwords.txt` |
| Cloudflare Turnstile | Layanan | Captcha. Uji dan situs lomba memakai kunci uji resmi yang selalu lolos |
| postgis/postgis (citra Docker) | GPL-2.0 (PostGIS), PostgreSQL License | Basis data pengembangan dan uji |
| gcr.io/distroless/static-debian12 | Apache-2.0 | Citra dasar API |

## Foto data contoh

Logo, foto usaha, dan foto produk di data contoh (`api/internal/demo/aset`, 35 berkas JPEG) adalah foto asli dari Unsplash dengan [Unsplash License](https://unsplash.com/license): bebas dipakai, termasuk komersial, tanpa wajib atribusi. Daftar per berkas berisi fotografer, halaman sumber, dan teks atribusi ada di [docs/ASET-FOTO.md](docs/ASET-FOTO.md).

## Ubin peta

Ubin peta dimuat langsung oleh peramban pengguna dan diberi atribusi di pojok peta.

| Penyedia | Syarat | Lapisan |
|---|---|---|
| OpenStreetMap | Data ODbL, kebijakan pemakaian ubin OSMF | Jalan |
| CARTO Voyager | Atribusi OpenStreetMap dan CARTO | Terang |
| Esri World Imagery | Atribusi Esri dan penyedia citra | Satelit |
