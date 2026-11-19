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
3. Semua langkah berjalan lewat usecase asli dengan jam manual `demo.Clock`, jadi jurnal, segel, tenggat, dan pemberitahuan terbentuk persis seperti pemakaian nyata. Urutan di `Seed`: akun dan usaha (`cast.go`), produk dan kemitraan (`goods.go`), buku dan aset (`books.go`), jurnal bulanan, tutup buku, dan setor PPh (`ledger_months.go`), riwayat titip jual 30 hari (`history.go`, `chips.go`), jastip (`jastip*.go`), ajuan dan antar (`partners.go`), lalu penyusutan, perkiraan PPh, dan Laporan Keuangan bulan lalu.
4. Hari khusus dipilih dari daftar hari buka (bukan nomor hari tetap), jadi setel ulang di hari apa pun tetap punya sanggahan, Setoran sebagian, dan Setoran lewat tempo.
5. Mengembalikan jam ke waktu sekarang. Tenggat yang sudah lewat untuk data lama (fase sesi, tagihan yang sudah disetujui, pengembalian dana yang sudah dikonfirmasi) dijalankan mesin tenggat saat API hidup dan tidak mengubah apa pun.

## Isi

| Bagian | Isi |
|---|---|
| Akun | `toko@`, `penitip@`, `jastiper@`, `pemesan@` di domain `demo.tepati.id`, kata sandi `coba-tepati-2026`, email terverifikasi, ditandai `is_demo`. Kata sandi dan email akun demo tidak bisa diganti (`DEMO_ACCOUNT_PROTECTED`) karena dipakai bersama juri. Nama, foto, dan alamat kirim boleh diubah dan kembali saat setel ulang. Akun pendamping (`ayu@` pemesan kedua, `darto@`, `lilis@`, `rina@`, `dewi@`, `yoga@`) memakai kata sandi yang sama |
| Usaha | Warung Bu Sri dan Kantin Pak Darto (toko, Lowokwaru), Roti Mas Anton (penitip), Keripik Bu Lilis (penitip, Batu), Jastip Mbak Laras, Toko Rina dan Kue Bolu Dewi (ajuan), dan Kedai Kopi Senja di direktori |
| Foto | Setiap usaha demo punya logo (`ORG_LOGO`) dan dua sampai empat foto usaha (`org_photos`, `ORG_PHOTO`), dan Roti Manis, Keripik Pedas, serta Bolu Pandan punya foto produk (`PRODUCT_PHOTO`). Foto asli dari Unsplash ditanam di `api/internal/demo/aset` (`gallery.go`) dan diunggah lewat layanan berkas, jadi melewati batas ukuran dan jenis yang sama dengan unggahan pengguna. Nama berkas mengikuti slug usaha (`<slug>-logo.jpg`, `<slug>-1.jpg`) dan produk (`produk-<slug>.jpg`). Sumber dan lisensi di `docs/ASET-FOTO.md` |
| Alamat kirim | Dimas punya alamat Rumah (Jakarta Selatan) dan Kantor (Jakarta Pusat), Ayu satu alamat di Surabaya |
| Jadwal | Warung Bu Sri dan Kantin Pak Darto buka 06.00 sampai 21.00, terima titipan 06.00 sampai 09.00, libur setiap Minggu. Warung Bu Sri mengumumkan libur terjadwal sehari pada hari buka ketujuh setelah hari ini |
| Titip jual | Roti Manis harga setor Rp1.750 ke dua toko setiap hari kecuali Minggu dengan Hitung Sisa setiap malam. Sisa hari terakhir tetap di rak, jadi Stok tidak kosong. Keripik Pedas 30 bungkus di Warung Bu Sri dengan komisi 20%, Hitung Sisa setiap Sabtu, Setoran mingguan terbit Senin dan dibayar tunai |
| Setoran | Lunas tunai kecuali tiga hari terakhir. Warung Bu Sri juga punya satu Setoran yang belum dibayar sekitar sepuluh hari (lewat tempo lama) dan satu yang dibayar separuh. Hitungan hari terakhir belum disetujui penitip |
| Sanggahan | Satu Hitung Sisa Warung Bu Sri ditolak penitip ("jumlah kembali salah") lalu disetujui toko, sehingga Setoran pengganti terbit dan dibayar. Satu lagi dari kemarin masih terbuka dan menunggu jawaban toko |
| Ajuan dan dokumen | Kue Bolu Dewi mengajukan Bolu Pandan ke Warung Bu Sri dan sudah disepakati (perjanjian bersegel untuk toko). Roti Mas Anton mengajukan Roti Manis ke Toko Rina, Toko Rina menawar harga setor Rp1.700, dan ajuan menunggu jawaban penitip |
| Antar | Rencana antar Roti Mas Anton ke Warung Bu Sri pada hari buka berikutnya sudah dikonfirmasi, dan ke Kantin Pak Darto pada hari buka sesudahnya menunggu jawaban toko |
| Pembukuan | Buku Roti Mas Anton (PT perorangan), Warung Bu Sri, dan Jastip Mbak Laras aktif sejak tanggal 1 dua bulan sebelum riwayat dimulai, dengan modal awal kas. Jurnal cepat bulanan (penjualan pasar, listrik, upah, bensin, penjualan langsung warung) di setiap bulan sampai hari ini. Oven Rp6.000.000 garis lurus, motor antar Rp18.000.000 saldo menurun, lemari pendingin Warung Bu Sri Rp4.500.000. Sembilan bahan, resep Roti Manis 40 buah per adonan, produksi harian. Bulan pertama ditutup untuk penitip dan toko, PPh final bulan pertama sudah disetor dengan NTPN contoh, penyusutan dan perkiraan PPh semua bulan yang sudah lewat diposting, dan Laporan Keuangan bulan lalu terbit sebagai dokumen penitip |
| Jastip | Tiga sesi Jastip Mbak Laras. Sesi Batu ke Surabaya selesai: pesanan Dimas lunas, dikirim, diterima, diberi ulasan bintang 5 yang dibalas jastiper, dan pesanan Ayu dibatalkan pemesan dengan pengembalian dana yang sudah dikonfirmasi. Sesi Malang ke Jakarta akhir bulan sedang belanja: pesanan Ayu punya Tagihan Akhir dalam masa tinjau, dan satu barang Dimas di atas batas harga menunggu persetujuan (sesi ini memakai batas setuju 24 jam). Sesi Malang ke Jakarta yang baru menerima pesanan: Dimas menunggu pembayaran awal, dan pembayaran awal Ayu menunggu konfirmasi jastiper |
| Kotak Tugas | Jastiper: konfirmasi pembayaran Ayu dan dua tugas menunggu pemesan. Dimas: bayar pembayaran awal dan setujui harga barang. Ayu: periksa Tagihan Akhir |

## Belum dikerjakan

- Setel ulang selektif yang hanya menghapus data `is_demo`. Saat ini setel ulang mengosongkan semua data, termasuk akun yang didaftarkan sendiri. Lihat ADR 0005.
- Bagian 30.1 yang belum dibenihkan: sanggahan berlawanan putaran, naik eskalasi, dan selesai karena diam; satu kemitraan sedang diakhiri; tutup darurat kemarin; Surat Jalan lewat kurir dan antar gagal; jastiper tingkat 2 dan yang beku; wanprestasi J5; katalog jastip yang tertaut produk penitip; sambal bulanan dan direktori 12 toko serta 8 penitip.
- Toko di Jayapura untuk uji zona waktu.

## Uji

- Integrasi: `TestSpec30_1_DemoSeedBuildsBalancedBooksAndOpenJastip` (neraca saldo seimbang, setoran lunas dan terbuka, sesi jastip terbuka), `TestSpec30_1_ResetRemovesDemoDataButKeepsRegions`, `TestSpec30_1_DemoFillsEveryMenuScreen` (setiap layar menu punya data: tiga fase sesi, pesanan batal, Tagihan Akhir ditinjau, pengembalian dana, ulasan berbalas, sanggahan terbuka dan selesai, Setoran sebagian dan lewat tempo, ajuan, rencana antar, libur terjadwal, alamat kirim, aset, periode tutup, PPh disetor, jurnal tiga bulan, dokumen toko dan penitip, pemberitahuan pemesan), `TestFR_DSH_01_DemoJastipTasksForJastiperAndBuyer`, `TestBR_RPT_03_DemoDashboardMatchesSettlementsAndJournal`, `TestBR_RPT_03_DemoSalesReportMatchesDashboard`, dan `TestSpec30_1_DemoBusinessesAndProductsHaveRealPhotos` (setiap usaha demo punya logo dan minimal dua foto publik, setiap produk punya foto).
