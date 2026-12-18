# Tepati

**Titip apa pun, janjinya ditepati.** Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka disetujui dua pihak, lalu disegel supaya tidak bisa diubah diam-diam.

| | |
|---|---|
| Situs | https://tepati.benditandayusaputra.io |
| Video demo | [Google Drive](https://drive.google.com/drive/folders/1fPRE4yVVYf_6nCijRTqhgz_Dnr1gVPAP) |
| Akun contoh | [Coba tanpa mendaftar](#coba-tanpa-mendaftar) |
| Lomba | Techcomfest 2027, kategori Web Application |
| Tim | Mau Daftar, Bina Nusantara: Bendi Tandayu Saputra, Made Kevin Darmawan, Zahra Illiyin |

![Beranda Tepati di desktop](docs/gambar/beranda-desktop.png)

## Daftar isi

1. [Sub-tema](#sub-tema)
2. [Masalah yang diselesaikan](#masalah-yang-diselesaikan)
3. [Cara kerja](#cara-kerja)
4. [Coba tanpa mendaftar](#coba-tanpa-mendaftar)
5. [Fitur utama](#fitur-utama)
6. [Tampilan](#tampilan)
7. [Arsitektur](#arsitektur)
8. [Menjalankan di komputer sendiri](#menjalankan-di-komputer-sendiri)
9. [Uji](#uji)
10. [Dokumen lain](#dokumen-lain)

## Sub-tema

**Sub-Tema 2: Economy & Digital Empowerment (UMKM/Ekonomi Kreatif)**, sejalan dengan **SDG 8: Decent Work and Economic Growth**.

| Fokus sub-tema | Yang dilakukan Tepati |
|---|---|
| Memperluas akses pasar | Penitip menemukan toko dan warung terdekat untuk menitipkan dagangan, dan jastiper membuka sesi yang bisa dicari pemesan tanpa harus mendaftar dulu |
| Meningkatkan efisiensi operasional | Hitung sisa, setoran, jadwal antar, dan pembukuan SAK EMKM tercatat otomatis dari setiap langkah, tanpa buku tulis dan rekap manual |
| Pertumbuhan ekonomi lokal yang inklusif | Kesepakatan lisan antara usaha kecil menjadi catatan yang disetujui dua pihak dan disegel, sehingga sengketa setoran dan DP yang hilang bisa dicegah |

## Masalah yang diselesaikan

- **Titip jual:** jumlah sisa di warung cuma diingat, toko tutup tanpa kabar saat roti sudah diantar, dan setoran tertunda tanpa catatan siapa berutang berapa.
- **Jastip:** pemesan sudah membayar DP lalu jastipernya menghilang, dan harga barang berubah tanpa persetujuan.

## Cara kerja

Setiap langkah meninggalkan bukti yang disetujui dua pihak. Kalau salah satu menolak, koreksinya ikut tercatat.

```mermaid
flowchart TB
  subgraph Jual[Titip jual]
    direction TB
    J1[1. Penitip dan toko sepakat] --> J2[2. Rencana antar]
    J2 --> J3[3. Kirim dengan foto]
    J3 --> J4[4. Toko menerima dan memotret]
    J4 --> J5[5. Hitung sisa bersama]
    J5 --> J6[6. Setoran dibayar]
    J6 --> J7[7. Buku terisi sendiri]
    J5 -. ditolak .-> S[Sanggahan dan koreksi]
    S -.-> J5
  end
  subgraph Jastip[Jastip]
    direction TB
    T1[1. Jastiper membuka sesi] --> T2[2. Pemesan memesan dan membayar DP]
    T2 --> T3[3. Belanja dengan struk berfoto]
    T3 --> T4[4. Tagihan akhir dihitung otomatis]
    T4 --> T5[5. Serah terima lewat QR]
    T5 --> T6[6. Buku terisi sendiri]
    T3 -. harga di atas batas .-> P[Persetujuan pemesan]
    P -.-> T3
  end
```

## Coba tanpa mendaftar

Buka [beranda](https://tepati.benditandayusaputra.io), lalu pilih **Coba dulu dengan akun contoh**. Halaman masuk sudah terisi, tinggal menekan Masuk. Semua akun memakai kata sandi `coba-tepati-2026`.

| Peran | Email | Yang paling cepat dicoba |
|---|---|---|
| Toko | `toko@demo.tepati.id` | Kotak Tugas, lalu buka satu Setoran |
| Penitip | `penitip@demo.tepati.id` | Setujui atau tolak Hitung Sisa dari Kantin Pak Darto |
| Jastiper | `jastiper@demo.tepati.id` | Buka Uang, lalu konfirmasi pembayaran Ayu |
| Pemesan | `pemesan@demo.tepati.id` | Setujui harga barang yang di atas batas |

Data akun contoh dibuat ulang setiap malam pukul 02.30 WIB, termasuk riwayat titip jual dan pembukuan 30 hari terakhir. Akun yang Anda daftarkan sendiri ikut terhapus saat itu. Langkah lengkap per peran ada di [docs/AKUN-DEMO.md](docs/AKUN-DEMO.md).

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

## Tampilan

| Nota rangkap yang disetujui dua pihak | Dashboard toko |
|---|---|
| ![Dua lembar nota dengan cap sesuai](docs/gambar/beranda-demo-nota.png) | ![Dashboard toko berisi angka 30 hari dan Kotak Tugas](docs/gambar/dashboard-toko.png) |

| Beranda di HP | Setoran di HP | Cari jastip di HP |
|---|---|---|
| ![Beranda di HP](docs/gambar/beranda-hp.png) | ![Lembar Setoran dengan cap lunas di HP](docs/gambar/setoran-hp.png) | ![Hasil cari jastip di HP](docs/gambar/cari-jastip-hp.png) |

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

| Folder | Isi |
|---|---|
| `api` | Go, Fiber v3, pgx, sqlc, goose |
| `app` | SvelteKit, Svelte 5, TypeScript, Tailwind CSS 4 |
| `e2e` | Skenario Playwright dengan ID dari spesifikasi bagian 31 |
| `scripts` | Pemeriksa pesan commit, pemeriksa komentar, dan salinan berkas server |
| `docs/modul` | Penjelasan setiap modul, termasuk yang belum dikerjakan |
| `docs/adr` | Keputusan arsitektur |

## Menjalankan di komputer sendiri

Butuh Go 1.26, pnpm 12 (Node 24 diunduh otomatis oleh pnpm), dan Docker.

```bash
make setup
cp api/.env.example api/.env
cp app/.env.example app/.env
make demo-reset
make dev
```

`make demo-reset` mengosongkan basis data lokal lalu mengisinya dengan data contoh. Antarmuka terbuka di http://localhost:5173 dan API di http://127.0.0.1:8081. Email tidak dikirim di pengembangan, tautan verifikasi bisa dibaca dari tabel `email_outbox`.

## Uji

| Perintah | Isi |
|---|---|
| `make check` | Lint, pemeriksa komentar, gitleaks, uji unit Go dan Vitest, pemeriksaan biner produksi |
| `make integration` | Uji integrasi dengan PostgreSQL sungguhan dari migrasi yang sama |
| `make coverage-usecase` | Rata-rata cakupan usecase dari uji integrasi, minimal 70% |
| `make e2e` | Skenario Playwright di Chromium, Chromium HP, dan WebKit HP, dengan API bertag `testhooks` |

Nama uji memuat ID spesifikasi, misalnya `TestBR_PUB_02_UnlistedProfilesAreNotFound` atau `E2E-24 isolasi`. Setiap skenario `@p0` menjalankan axe dan gagal pada pelanggaran serius atau kritis.

## Dokumen lain

| Dokumen | Isi |
|---|---|
| [Panduan akun contoh](docs/AKUN-DEMO.md) | Langkah yang bisa dicoba per peran |
| [Fondasi](docs/modul/fondasi.md) | Kerangka API dan antarmuka, pagar mutu, cara deploy |
| [Titipan](docs/modul/titipan.md), [Setoran](docs/modul/setoran.md), [Sanggahan](docs/modul/sanggahan.md) | Alur inti titip jual |
| [Jastip](docs/modul/jastip.md) | Sesi, pesanan, belanja, tagihan, pengembalian dana |
| [Pembukuan](docs/modul/pembukuan.md), [Segel](docs/modul/segel.md) | Jurnal, laporan SAK EMKM, dan segel berantai |
| [Halaman publik dan PWA](docs/modul/publik.md) | Beranda, pencarian, profil, pemasangan di HP |
| [Pihak ketiga](THIRD_PARTY.md), [Foto data contoh](docs/ASET-FOTO.md) | Pustaka, huruf, foto, dan lisensinya |
