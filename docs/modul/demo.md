# Modul data demo

Catatan ini menjelaskan `api/internal/demo`, perintah `tepati-api demo`, dan fungsi basis data `demo_reset()`. Rujukan: spesifikasi bagian 30.1 dan ADR 0005.

## Perintah

```bash
make demo-reset
```

Di server, jalankan biner API yang sama dengan argumen `demo` dan variabel `DEMO_RESET_ALLOWED=true`. Tanpa variabel itu perintah berhenti dengan galat. Di VPS, jadwal malam pukul 02.00 WIB ada di `/etc/cron.d/tepati-setel-ulang-demo` (zona waktu VPS Asia/Jakarta), dengan log di `/srv/tepati/log/setel-ulang-demo.log`:

```cron
0 2 * * * root cd /srv/tepati && docker compose stop api && docker compose run --rm -e DEMO_RESET_ALLOWED=true api demo; docker compose start api
```

API dihentikan selama setel ulang. Bila API tetap jalan, mesin tenggatnya menyentuh tabel tenggat yang sama dengan benih dan setel ulang berhenti dengan `deadlock detected`, meninggalkan data demo setengah jadi (terjadi pada 18 November 2026 pukul 02.00).

## Urutan

1. Menjalankan migrasi.
2. `demo_reset()` mengosongkan semua tabel di skema aktif kecuali `goose_db_version`, `provinces`, `cities`, `categories`, dan `spatial_ref_sys`. `TRUNCATE` tidak memicu pemicu hanya-tambah per baris, jadi segel dan jurnal ikut kosong.
3. Membuat akun dan usaha contoh, lalu menjalankan riwayat 30 hari lewat usecase asli dengan jam manual `demo.Clock`. Jurnal, segel, tenggat, dan pemberitahuan terbentuk persis seperti pemakaian nyata.
4. Mengembalikan jam ke waktu sekarang dan membuka sesi jastip yang masih menerima pesanan.

## Isi

| Bagian | Isi |
|---|---|
| Akun | `toko@`, `penitip@`, `jastiper@`, `pemesan@` di domain `demo.tepati.id`, kata sandi `coba-tepati-2026`, email terverifikasi, ditandai `is_demo`. Kata sandi dan email akun demo tidak bisa diganti (`DEMO_ACCOUNT_PROTECTED`) karena dipakai bersama juri. Nama, foto, dan alamat kirim boleh diubah dan kembali saat setel ulang |
| Usaha | Warung Bu Sri dan Kantin Pak Darto (toko, Lowokwaru), Roti Mas Anton (penitip), Keripik Bu Lilis (penitip, Batu), Jastip Mbak Laras, ditambah Toko Rina, Kedai Kopi Senja, dan Kue Bolu Dewi di direktori |
| Jadwal | Warung Bu Sri dan Kantin Pak Darto buka 06.00 sampai 21.00, terima titipan 06.00 sampai 09.00, libur setiap Minggu |
| Titip jual | Roti Manis harga setor Rp1.750 ke dua toko setiap hari kecuali Minggu, Hitung Sisa setiap malam dengan sisa dikembalikan, dan satu Titipan Masuk 30 bungkus keripik dengan komisi 20% dan setoran mingguan |
| Setoran | Lunas tunai kecuali tiga hari terakhir. Hitungan hari terakhir belum disetujui penitip |
| Pembukuan | Roti Mas Anton dan Warung Bu Sri aktif sejak hari pertama dengan modal awal kas Rp15.000.000 dan Rp2.000.000. Sembilan bahan, resep Roti Manis 40 buah per adonan, produksi harian, oven Rp6.000.000 garis lurus 48 bulan |
| Jastip | Sesi Malang ke Jakarta dengan DP 50%, tiga barang katalog, satu pesanan Dimas yang menunggu pembayaran awal |

## Belum dikerjakan

- Setel ulang selektif yang hanya menghapus data `is_demo`. Saat ini setel ulang mengosongkan semua data, termasuk akun yang didaftarkan sendiri. Lihat ADR 0005.
- Bagian 30.1 yang belum dibenihkan: sanggahan dalam berbagai keadaan, pengumuman tutup, rencana antar, Surat Jalan lewat kurir, antar gagal, jastiper tingkat 2 dan yang beku, pesanan di setiap status, motor dengan saldo menurun, dan Laporan Keuangan November yang sudah terbit.
- Toko di Jayapura untuk uji zona waktu.

## Uji

- Integrasi: `TestSpec30_1_DemoSeedBuildsBalancedBooksAndOpenJastip` (neraca saldo seimbang, setoran lunas dan terbuka, sesi jastip terbuka), `TestSpec30_1_ResetRemovesDemoDataButKeepsRegions`.
