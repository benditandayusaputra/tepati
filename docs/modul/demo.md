# Modul data demo

Catatan ini menjelaskan `api/internal/demo`, perintah `tepati-api demo`, dan fungsi basis data `demo_reset()`. Rujukan: spesifikasi bagian 30.1 dan ADR 0005.

## Perintah

```bash
make demo-reset
```

Jalankan biner API yang sama dengan argumen `demo` dan variabel `DEMO_RESET_ALLOWED=true`. Tanpa variabel itu perintah berhenti dengan galat. Di server, jadwal malam pukul 02.30 WIB ada di `/etc/cron.d/tepati-setel-ulang-demo` dan menjalankan `setel-ulang-demo.sh`. Salinan keduanya ada di `scripts/vps/`. Skrip itu mengosongkan folder foto, membuat ulang data demo, dan selalu menyalakan API lagi walaupun gagal. Pada data sekarang prosesnya sekitar 11 detik. Lognya di `/var/log/tepati-setel-ulang-demo.log`.

API dihentikan selama setel ulang. Bila API tetap jalan, mesin tenggatnya menyentuh tabel tenggat yang sama dengan benih dan setel ulang berhenti dengan `deadlock detected`, meninggalkan data demo setengah jadi (terjadi pada 18 November 2026 pukul 02.00).

## Urutan

1. Menjalankan migrasi.
2. `demo_reset()` mengosongkan semua tabel di skema aktif kecuali `goose_db_version`, `provinces`, `cities`, `categories`, dan `spatial_ref_sys`. `TRUNCATE` tidak memicu pemicu hanya-tambah per baris, jadi segel dan jurnal ikut kosong.
3. Semua langkah berjalan lewat usecase asli dengan jam manual `demo.Clock`, jadi jurnal, segel, tenggat, dan pemberitahuan terbentuk persis seperti pemakaian nyata. Urutan di `Seed`: akun dan usaha (`cast.go`), produk dan kemitraan (`goods.go`), usaha, produk, dan kemitraan tambahan (`neighbors.go`), buku dan aset (`books.go`), jurnal bulanan, tutup buku, dan setor PPh (`ledger_months.go`), riwayat titip jual 30 hari (`history.go`, `chips.go`) lalu titipan usaha tambahan, jastip (`jastip*.go`) lalu sesi terbuka lima jastiper lain (`neighbor_jastip.go`), ajuan dan antar (`partners.go`), lalu penyusutan, perkiraan PPh, dan Laporan Keuangan bulan lalu.
4. Hari khusus dipilih dari daftar hari buka (bukan nomor hari tetap), jadi setel ulang di hari apa pun tetap punya sanggahan, Setoran sebagian, dan Setoran lewat tempo.
5. Mengembalikan jam ke waktu sekarang. Tenggat yang sudah lewat untuk data lama (fase sesi, tagihan yang sudah disetujui, pengembalian dana yang sudah dikonfirmasi) dijalankan mesin tenggat saat API hidup dan tidak mengubah apa pun.

## Isi

| Bagian | Isi |
|---|---|
| Akun | 20 akun di domain `demo.tepati.id` (daftar lengkap di bagian Akun demo), kata sandi `coba-tepati-2026`, email terverifikasi, ditandai `is_demo`. Akun utama untuk tombol masuk cepat: `toko@`, `penitip@`, `jastiper@`, `pemesan@`. Kata sandi dan email akun demo tidak bisa diganti (`DEMO_ACCOUNT_PROTECTED`) karena dipakai bersama juri. Nama, foto, dan alamat kirim boleh diubah dan kembali saat setel ulang |
| Usaha | Enam toko, enam penitip, dan enam jastiper, masing-masing dimiliki akunnya sendiri (peran OWNER) dan tampil di direktori dengan koordinat publik di Kota Malang, Kota Batu, Kabupaten Malang, Kota Surabaya, dan Kabupaten Sidoarjo. Usaha lama: Warung Bu Sri dan Kantin Pak Darto (toko, Lowokwaru), Roti Mas Anton (penitip), Keripik Bu Lilis (penitip, Batu), Jastip Mbak Laras, Toko Rina dan Kue Bolu Dewi (ajuan), dan Kedai Kopi Senja. Usaha tambahan ada di `neighbors.go` dan `neighbor_jastip.go` |
| Foto | Setiap usaha demo punya logo (`ORG_LOGO`) dan dua sampai empat foto usaha (`org_photos`, `ORG_PHOTO`), dan setiap penitip punya tiga produk dengan foto (`PRODUCT_PHOTO`), kategori, serta harga jual dan harga setor saran (`suggested_retail_price`, `suggested_deposit_price`). Foto asli dari Unsplash ditanam di `api/internal/demo/aset` (`gallery.go`) dan diunggah lewat layanan berkas, jadi melewati batas ukuran dan jenis yang sama dengan unggahan pengguna. Nama berkas mengikuti slug usaha (`<slug>-logo.jpg`, `<slug>-1.jpg`) dan produk (`produk-<slug>.jpg`). Sumber dan lisensi di `docs/ASET-FOTO.md` |
| Alamat kirim | Dimas punya alamat Rumah (Jakarta Selatan) dan Kantor (Jakarta Pusat), Ayu satu alamat di Surabaya |
| Jadwal | Warung Bu Sri dan Kantin Pak Darto buka 06.00 sampai 21.00, terima titipan 06.00 sampai 09.00, libur setiap Minggu. Warung Bu Sri mengumumkan libur terjadwal sehari pada hari buka ketujuh setelah hari ini |
| Titip jual | Roti Manis harga setor Rp1.750 ke dua toko setiap hari kecuali Minggu dengan Hitung Sisa setiap malam. Sisa hari terakhir tetap di rak, jadi Stok tidak kosong. Keripik Pedas 30 bungkus di Warung Bu Sri dengan komisi 20%, Hitung Sisa setiap Sabtu, Setoran mingguan terbit Senin dan dibayar tunai |
| Titip jual tambahan | Enam kemitraan setor tetap yang dihitung per Hitung Sisa: Kios Bumbu Cak Hadi menerima Sambal Bawang dan Kopi Bubuk Robusta, Kios Pasar Bu Yuni menerima Nastar dan Sambal Terasi, Toko Rina menerima Keripik Apel dari Keripik Bu Lilis, dan Kedai Kopi Senja menerima Kopi Biji Arabika. Masing-masing diantar, dihitung, dan dibayar tunai pada hari buka keempat sebelum hari ini, lalu diantar lagi pada hari buka kedua sebelum hari ini, jadi Stok dan laporan semua toko berisi |
| Setoran | Lunas tunai kecuali tiga hari terakhir. Warung Bu Sri juga punya satu Setoran yang belum dibayar sekitar sepuluh hari (lewat tempo lama) dan satu yang dibayar separuh. Hitungan hari terakhir belum disetujui penitip |
| Sanggahan | Satu Hitung Sisa Warung Bu Sri ditolak penitip ("jumlah kembali salah") lalu disetujui toko, sehingga Setoran pengganti terbit dan dibayar. Satu lagi dari kemarin masih terbuka dan menunggu jawaban toko |
| Ajuan dan dokumen | Kue Bolu Dewi mengajukan Bolu Pandan ke Warung Bu Sri dan sudah disepakati (perjanjian bersegel untuk toko). Roti Mas Anton mengajukan Roti Manis ke Toko Rina, Toko Rina menawar harga setor Rp1.700, dan ajuan menunggu jawaban penitip |
| Antar | Rencana antar Roti Mas Anton ke Warung Bu Sri pada hari buka berikutnya sudah dikonfirmasi, dan ke Kantin Pak Darto pada hari buka sesudahnya menunggu jawaban toko |
| Pembukuan | Buku Roti Mas Anton (PT perorangan), Warung Bu Sri, dan Jastip Mbak Laras aktif sejak tanggal 1 dua bulan sebelum riwayat dimulai, dengan modal awal kas. Jurnal cepat bulanan (penjualan pasar, listrik, upah, bensin, penjualan langsung warung) di setiap bulan sampai hari ini. Oven Rp6.000.000 garis lurus, motor antar Rp18.000.000 saldo menurun, lemari pendingin Warung Bu Sri Rp4.500.000. Sembilan bahan, resep Roti Manis 40 buah per adonan, produksi harian. Bulan pertama ditutup untuk penitip dan toko, PPh final bulan pertama sudah disetor dengan NTPN contoh, penyusutan dan perkiraan PPh semua bulan yang sudah lewat diposting, dan Laporan Keuangan bulan lalu terbit sebagai dokumen penitip |
| Jastip | Tiga sesi Jastip Mbak Laras. Sesi Batu ke Surabaya selesai: pesanan Dimas lunas, dikirim, diterima, diberi ulasan bintang 5 yang dibalas jastiper, dan pesanan Ayu dibatalkan pemesan dengan pengembalian dana yang sudah dikonfirmasi. Sesi Malang ke Jakarta akhir bulan sedang belanja: pesanan Ayu punya Tagihan Akhir dalam masa tinjau, dan satu barang Dimas di atas batas harga menunggu persetujuan (sesi ini memakai batas setuju 24 jam). Sesi Malang ke Jakarta yang baru menerima pesanan: Dimas menunggu pembayaran awal, dan pembayaran awal Ayu menunggu konfirmasi jastiper. Lima jastiper lain masing-masing punya satu sesi terbuka dengan tiga barang katalog dan batas pesan tiga sampai tujuh hari lagi, jadi `/cari/jastip` menampilkan enam sesi |
| Kotak Tugas | Jastiper: konfirmasi pembayaran Ayu dan dua tugas menunggu pemesan. Dimas: bayar pembayaran awal dan setujui harga barang. Ayu: periksa Tagihan Akhir |

## Akun demo

Semua akun memakai kata sandi `coba-tepati-2026`.

| Email | Peran | Usaha | Kota |
|---|---|---|---|
| `toko@demo.tepati.id` | Toko (utama) | Warung Bu Sri | Kota Malang |
| `darto@demo.tepati.id` | Toko | Kantin Pak Darto | Kota Malang |
| `rina@demo.tepati.id` | Toko | Toko Rina | Kota Batu |
| `yoga@demo.tepati.id` | Toko | Kedai Kopi Senja | Kota Malang |
| `hadi@demo.tepati.id` | Toko | Kios Bumbu Cak Hadi | Kota Surabaya |
| `yuni@demo.tepati.id` | Toko | Kios Pasar Bu Yuni | Kabupaten Sidoarjo |
| `penitip@demo.tepati.id` | Penitip (utama) | Roti Mas Anton | Kota Malang |
| `lilis@demo.tepati.id` | Penitip | Keripik Bu Lilis | Kota Batu |
| `dewi@demo.tepati.id` | Penitip | Kue Bolu Dewi | Kota Malang |
| `tini@demo.tepati.id` | Penitip | Sambal Mbok Tini | Kabupaten Sidoarjo |
| `slamet@demo.tepati.id` | Penitip | Kopi Dampit Pak Slamet | Kabupaten Malang |
| `wati@demo.tepati.id` | Penitip | Kue Kering Bu Wati | Kota Surabaya |
| `jastiper@demo.tepati.id` | Jastiper (utama) | Jastip Mbak Laras | Kota Malang |
| `bayu@demo.tepati.id` | Jastiper | Jastip Mas Bayu | Kota Surabaya |
| `nisa@demo.tepati.id` | Jastiper | Jastip Kak Nisa | Kota Batu |
| `rizal@demo.tepati.id` | Jastiper | Jastip Bang Rizal | Kota Malang |
| `putri@demo.tepati.id` | Jastiper | Jastip Mbak Putri | Kabupaten Sidoarjo |
| `galih@demo.tepati.id` | Jastiper | Jastip Mas Galih | Kota Malang |
| `pemesan@demo.tepati.id` | Pemesan (utama) | Tanpa usaha, Dimas Saputra | Alamat kirim Jakarta |
| `ayu@demo.tepati.id` | Pemesan | Tanpa usaha, Ayu Lestari | Alamat kirim Surabaya |

Halaman masuk hanya punya tombol masuk cepat untuk empat akun utama (`app/src/lib/features/akun/demo.ts`). Akun lain dimasukkan manual dengan email dan kata sandi di atas.

## Belum dikerjakan

- Setel ulang selektif yang hanya menghapus data `is_demo`. Saat ini setel ulang mengosongkan semua data, termasuk akun yang didaftarkan sendiri. Lihat ADR 0005.
- Bagian 30.1 yang belum dibenihkan: sanggahan berlawanan putaran, naik eskalasi, dan selesai karena diam; satu kemitraan sedang diakhiri; tutup darurat kemarin; Surat Jalan lewat kurir dan antar gagal; jastiper tingkat 2 dan yang beku; wanprestasi J5; katalog jastip yang tertaut produk penitip; sambal bulanan dan direktori 12 toko serta 8 penitip (saat ini enam toko dan enam penitip).
- Toko di Jayapura untuk uji zona waktu.

## Uji

- Integrasi: `TestSpec30_1_DemoSeedBuildsBalancedBooksAndOpenJastip` (neraca saldo seimbang, setoran lunas dan terbuka, sesi jastip terbuka), `TestSpec30_1_ResetRemovesDemoDataButKeepsRegions`, `TestSpec30_1_DemoFillsEveryMenuScreen` (setiap layar menu punya data: tiga fase sesi, pesanan batal, Tagihan Akhir ditinjau, pengembalian dana, ulasan berbalas, sanggahan terbuka dan selesai, Setoran sebagian dan lewat tempo, ajuan, rencana antar, libur terjadwal, alamat kirim, aset, periode tutup, PPh disetor, jurnal tiga bulan, dokumen toko dan penitip, pemberitahuan pemesan), `TestFR_DSH_01_DemoJastipTasksForJastiperAndBuyer`, `TestBR_RPT_03_DemoDashboardMatchesSettlementsAndJournal`, `TestBR_RPT_03_DemoSalesReportMatchesDashboard`, `TestSpec30_1_DemoBusinessesAndProductsHaveRealPhotos` (setiap usaha demo punya logo dan minimal dua foto publik, setiap produk punya foto), dan `TestSpec30_1_DemoHasSixBusinessesPerRoleEachWithItsOwnAccount` (tepat enam toko, enam penitip, dan enam jastiper; setiap pemilik akun demo aktif, terverifikasi, dan memakai kata sandi demo; setiap jastiper punya sesi terbuka berkatalog; setiap penitip punya minimal tiga produk berharga dan berfoto; setiap toko punya stok titipan).
