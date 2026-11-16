# Tepati

Titip apa pun, janjinya ditepati. Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka disetujui dua pihak, lalu disegel supaya tidak bisa diubah diam-diam.

Karya untuk Techcomfest 2027, kategori Web Application. README lengkap dengan tangkapan layar, diagram, dan akun demo menyusul.

## Susunan

| Folder | Isi |
|---|---|
| `api` | Go, Fiber v3, pgx, sqlc, goose. PostgreSQL dengan PostGIS |
| `app` | SvelteKit 3, Svelte 5, TypeScript, Tailwind CSS 4 |
| `e2e` | Playwright Test |
| `scripts` | Pemeriksa pesan commit dan pemeriksa komentar |
| `docs/modul`, `docs/adr` | Penjelasan modul dan keputusan arsitektur |

## Menjalankan di komputer sendiri

Butuh Go 1.26, pnpm 12 (Node 24 diunduh otomatis oleh pnpm), dan Docker.

```bash
make setup
cp api/.env.example api/.env
cp app/.env.example app/.env
make dev
```

Antarmuka terbuka di http://localhost:5173 dan API di http://127.0.0.1:8081. Email tidak dikirim di pengembangan. Tautan verifikasi bisa dibaca dari tabel `email_outbox`.

## Uji

| Perintah | Isi |
|---|---|
| `make check` | Lint, pemeriksa komentar, gitleaks, uji unit Go dan Vitest, pemeriksaan biner produksi |
| `make integration` | Uji integrasi dengan PostgreSQL sungguhan |
| `make e2e` | Skenario Playwright dengan API bertag `testhooks` |

Aturan kerja ada di [docs/modul/fondasi.md](docs/modul/fondasi.md). Daftar pihak ketiga ada di [THIRD_PARTY.md](THIRD_PARTY.md).
