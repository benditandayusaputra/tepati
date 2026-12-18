# Tepati

Titip apa pun, janjinya ditepati. Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka disetujui dua pihak, lalu disegel supaya tidak bisa diubah diam-diam.

Karya Tim Mau Daftar (Bina Nusantara) untuk Techcomfest 2027, kategori Web Application.

## Sub-tema

**Sub-Tema 2: Economy & Digital Empowerment (UMKM/Ekonomi Kreatif)**, sejalan dengan **SDG 8: Decent Work and Economic Growth**.

| Fokus sub-tema | Yang dilakukan Tepati |
|---|---|
| Memperluas akses pasar | Penitip menemukan toko dan warung terdekat untuk menitipkan dagangan, dan jastiper membuka sesi yang bisa dicari pemesan tanpa harus mendaftar dulu |
| Meningkatkan efisiensi operasional | Hitung sisa, setoran, jadwal antar, dan pembukuan SAK EMKM tercatat otomatis dari setiap langkah, tanpa buku tulis dan rekap manual |
| Pertumbuhan ekonomi lokal yang inklusif | Kesepakatan lisan antara usaha kecil menjadi catatan yang disetujui dua pihak dan disegel, sehingga sengketa setoran dan DP yang hilang bisa dicegah |

![Beranda Tepati di desktop](docs/gambar/beranda-desktop.png)

| Beranda di HP | Demo nota rangkap |
|---|---|
| ![Beranda Tepati di HP](docs/gambar/beranda-hp.png) | ![Demo nota rangkap: lembar toko dan salinan penitip](docs/gambar/beranda-demo-nota.png) |

## Masalah yang diselesaikan

- Titip jual: jumlah sisa di warung cuma diingat, toko tutup tanpa kabar saat roti sudah diantar, dan setoran tertunda tanpa catatan siapa berutang berapa.
- Jastip: pemesan sudah membayar DP lalu jastipernya menghilang, dan harga barang berubah tanpa persetujuan.

## Fitur utama

| Alur | Isi |
|---|---|
| Kesepakatan | Cari toko terdekat, ajukan dan tawar harga, Perjanjian Kerja Sama ditandatangani dengan passkey, PDF bersegel yang bisa dicek di `/cek` |
| Jadwal | Jam buka dan jam terima, pengumuman tutup yang sampai dalam hitungan detik, rencana antar, antar gagal dengan kompensasi |
| Titipan | Titipan Masuk dan Surat Jalan dengan foto dari kamera, bukti terima berselisih, log perjalanan barang |
| Hitung Sisa dan Setoran | Lembar hitung dua pihak, Setoran terbit otomatis, penolakan dengan koreksi tersegel dan sanggahan |
| Konfirmasi Langsung | Persetujuan tatap muka lewat kode QR, tetap jalan tanpa sinyal |
| Pembukuan | Jurnal otomatis dari setiap langkah yang disetujui, HPP dari resep, aset tetap, laporan SAK EMKM dalam PDF bersegel |
| Jastip | Sesi dengan batas dana titipan, Perjanjian Pesanan, DP, Nota Belanja berfoto, Tagihan Akhir, pengembalian dana bertenggat |
| PWA | Bisa dipasang di HP, antrean catatan luring termasuk foto, pemberitahuan dorong |

## Coba tanpa mendaftar

| Peran | Email | Kata sandi |
|---|---|---|
| Toko | `toko@demo.tepati.id` | `coba-tepati-2026` |
| Penitip | `penitip@demo.tepati.id` | `coba-tepati-2026` |
| Jastiper | `jastiper@demo.tepati.id` | `coba-tepati-2026` |
| Pemesan | `pemesan@demo.tepati.id` | `coba-tepati-2026` |

Data akun contoh berisi riwayat titip jual dan pembukuan 30 hari, dan diatur ulang setiap malam. Panduan langkah per peran ada di [docs/AKUN-DEMO.md](docs/AKUN-DEMO.md). Situs: [tepati.benditandayusaputra.io](https://tepati.benditandayusaputra.io).

## Arsitektur

```mermaid
flowchart LR
  HP[Peramban dan PWA] -->|HTTPS| App[SvelteKit di VPS]
  App -->|Proxy bertanda tangan HMAC| API[API Go Fiber di jaringan internal VPS]
  API --> DB[(PostgreSQL dan PostGIS)]
  API --> Files[(Berkas foto dan PDF)]
  API -->|Server-Sent Events dan Web Push| HP
```

- **Antarmuka** (`app`): SvelteKit 3, Svelte 5 runes, TypeScript strict, Tailwind CSS 4 dengan token desain sendiri. Semua panggilan API lewat proxy `/api` yang menandatangani permintaan dengan HMAC.
- **API** (`api`): Go dengan Clean Architecture per modul (`domain`, `usecase`, `adapter`). Kueri lewat sqlc, migrasi goose hanya maju. Aturan uang, waktu, jurnal, dan kode konfirmasi hanya punya satu pelaksana di Go, dan klien memakai vektor emas yang sama untuk pratinjau.
- **Keutuhan data**: setiap dokumen dan jurnal disegel berantai dengan Ed25519. Tabel segel, jurnal, dan peristiwa hanya bisa ditambah, dijaga pemicu basis data.
- **Tenggat**: tenggat 48 jam, setoran jatuh tempo, dan pengembalian dana jastip diputuskan mesin tenggat di server, berhenti saat toko libur terjadwal.

## Susunan folder

| Folder | Isi |
|---|---|
| `api` | Go, Fiber v3, pgx, sqlc, goose |
| `app` | SvelteKit, Svelte 5, TypeScript, Tailwind CSS 4 |
| `e2e` | Skenario Playwright dengan ID dari spesifikasi bagian 31 |
| `scripts` | Pemeriksa pesan commit dan pemeriksa komentar |
| `docs/modul` | Penjelasan setiap modul, termasuk yang belum dikerjakan |
| `docs/adr` | Keputusan arsitektur |

## Menjalankan di komputer sendiri

Butuh Go 1.26, pnpm 12 (Node 24 diunduh otomatis oleh pnpm), dan Docker.

```bash
make setup
cp api/.env.example api/.env
cp app/.env.example app/.env
make dev
```

Antarmuka terbuka di http://localhost:5173 dan API di http://127.0.0.1:8081. Email tidak dikirim di pengembangan, tautan verifikasi bisa dibaca dari tabel `email_outbox`. Untuk mengisi basis data lokal dengan data demo, jalankan `make demo-reset` (basis data lokal dikosongkan dulu).

## Uji

| Perintah | Isi |
|---|---|
| `make check` | Lint, pemeriksa komentar, gitleaks, uji unit Go dan Vitest, pemeriksaan biner produksi |
| `make integration` | Uji integrasi dengan PostgreSQL sungguhan dari migrasi yang sama |
| `make coverage-usecase` | Rata-rata cakupan usecase dari uji integrasi, minimal 70% |
| `make e2e` | Skenario Playwright di Chromium, Chromium HP, dan WebKit HP, dengan API bertag `testhooks` |

Nama uji memuat ID spesifikasi, misalnya `TestBR_PUB_02_UnlistedProfilesAreNotFound` atau `E2E-24 isolasi`. Setiap skenario `@p0` menjalankan axe dan gagal pada pelanggaran serius atau kritis.

## Dokumen lain

- Aturan kerja dan fondasi: [docs/modul/fondasi.md](docs/modul/fondasi.md)
- Halaman publik dan PWA: [docs/modul/publik.md](docs/modul/publik.md)
- Pihak ketiga dan lisensinya: [THIRD_PARTY.md](THIRD_PARTY.md)
