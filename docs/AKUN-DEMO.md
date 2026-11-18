# Akun demo Tepati

Semua akun memakai kata sandi yang sama dan emailnya sudah terverifikasi. Dari beranda, tombol "Sebagai toko", "Sebagai penitip", dan "Sebagai jastiper" membuka halaman masuk yang sudah terisi.

| Peran | Email | Kata sandi | Usaha |
|---|---|---|---|
| Toko | `toko@demo.tepati.id` | `coba-tepati-2026` | Warung Bu Sri, Lowokwaru, Kota Malang |
| Penitip | `penitip@demo.tepati.id` | `coba-tepati-2026` | Roti Mas Anton, Lowokwaru, Kota Malang |
| Jastiper | `jastiper@demo.tepati.id` | `coba-tepati-2026` | Jastip Mbak Laras, Klojen, Kota Malang |
| Pemesan | `pemesan@demo.tepati.id` | `coba-tepati-2026` | Dimas Saputra, tanpa usaha |

Semua nama orang dan usaha adalah rekaan. Data diatur ulang setiap malam pukul 02.00 WIB. Akun yang Anda daftarkan sendiri dan passkey yang Anda tambahkan juga ikut terhapus saat itu.

Akun demo dipakai bersama, jadi kata sandi dan emailnya tidak bisa diganti. Nama, foto profil, dan alamat kirim di Pengaturan tetap bisa diubah, dan perubahan itu terlihat oleh pemakai lain akun yang sama sampai setel ulang malam. Untuk mencoba ganti kata sandi dan ganti email, daftarkan akun sendiri.

## Yang bisa dicoba

**Sebagai toko (Warung Bu Sri)**

1. Beranda aplikasi menampilkan tugas hari ini. Buka Catat, pilih Roti Mas Anton, lalu catat Titipan Masuk dengan foto.
2. Buka Hitung Sisa untuk Roti Mas Anton. Isi sisa di rak, lalu simpan. Setoran terbit otomatis.
3. Buka Setoran untuk melihat setoran yang belum dibayar dari tiga hari terakhir.
4. Buka Jadwal untuk mengumumkan tutup dan melihat jam buka.
5. Matikan sinyal di peramban, catat Hitung Sisa, lalu nyalakan lagi. Catatan di Antrean terkirim sendiri.

**Sebagai penitip (Roti Mas Anton)**

1. Setujui Hitung Sisa terakhir dari Warung Bu Sri dan Kantin Pak Darto, atau tolak dengan alasan untuk membuka sanggahan.
2. Buka Buku: laporan laba rugi dan posisi keuangan, jurnal otomatis dari setiap hitungan, HPP Roti Manis dari resep, dan aset oven.
3. Buka Cari toko untuk melihat toko terdekat di Malang dan Batu.
4. Buka Pindai untuk menyetujui Titipan Masuk lewat kode QR, juga saat luring.

**Sebagai jastiper (Jastip Mbak Laras)**

1. Buka Jastip untuk melihat sesi Malang ke Jakarta, batas dana titipan, dan pesanan Dimas.
2. Konfirmasi pembayaran awal setelah pemesan mencatatnya, lalu catat belanja dengan foto struk dan terbitkan Tagihan Akhir.

**Sebagai pemesan (Dimas)**

1. Buka pesanan jastip, catat pembayaran DP dengan foto bukti transfer, lalu tunggu jastiper mengonfirmasi.

**Tanpa masuk**

- `/cek` untuk mencocokkan PDF dokumen bersegel.
- `/jastip` untuk melihat sesi yang menerima pesanan.
- `/p/roti-mas-anton/ROT-0001` untuk halaman produk yang dibuka dari QR kemasan.

## Menyetel ulang sendiri

Di komputer pengembang, `make demo-reset` mengosongkan basis data lokal lalu membuat ulang data demo. Rinciannya ada di [modul/demo.md](modul/demo.md).
