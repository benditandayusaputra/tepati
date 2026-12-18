# Akun demo Tepati

Semua akun memakai kata sandi yang sama dan emailnya sudah terverifikasi. Dari beranda, tombol "Sebagai toko", "Sebagai penitip", dan "Sebagai jastiper" membuka halaman masuk yang sudah terisi.

| Peran | Email | Kata sandi | Usaha |
|---|---|---|---|
| Toko | `toko@demo.tepati.id` | `coba-tepati-2026` | Warung Bu Sri, Lowokwaru, Kota Malang |
| Penitip | `penitip@demo.tepati.id` | `coba-tepati-2026` | Roti Mas Anton, Lowokwaru, Kota Malang |
| Jastiper | `jastiper@demo.tepati.id` | `coba-tepati-2026` | Jastip Mbak Laras, Klojen, Kota Malang |
| Pemesan | `pemesan@demo.tepati.id` | `coba-tepati-2026` | Dimas Saputra, tanpa usaha |

Semua nama orang dan usaha adalah rekaan. Data diatur ulang setiap malam pukul 02.30 WIB. Akun yang Anda daftarkan sendiri dan passkey yang Anda tambahkan juga ikut terhapus saat itu.

Akun demo dipakai bersama, jadi kata sandi dan emailnya tidak bisa diganti. Nama, foto profil, dan alamat kirim di Pengaturan tetap bisa diubah, dan perubahan itu terlihat oleh pemakai lain akun yang sama sampai setel ulang malam. Untuk mencoba ganti kata sandi dan ganti email, daftarkan akun sendiri.

## Yang bisa dicoba

Data demo berisi riwayat 30 hari titip jual dan buku sejak dua bulan sebelumnya, jadi setiap halaman di menu sudah terisi.

**Sebagai toko (Warung Bu Sri)**

1. Beranda menampilkan angka 30 hari, grafik omzet roti dan keripik, Kotak Tugas berisi Setoran yang harus dibayar, rencana antar besok yang sudah dikonfirmasi, dan Hitung cepat.
2. Buka Sanggahan untuk menjawab sanggahan Roti Mas Anton yang masih terbuka, atau lihat sanggahan lama yang selesai dengan kesepakatan dan Setoran penggantinya.
3. Buka Setoran untuk melihat Setoran lunas, dibayar sebagian, belum dibayar, dan yang sudah lewat tempo sekitar sepuluh hari.
4. Buka Catat titipan atau Hitung Sisa untuk Roti Mas Anton. Sisa roti kemarin masih ada di Stok.
5. Buka Jadwal toko untuk melihat libur terjadwal minggu depan dan jam buka.
6. Buka Ajuan dan Dokumen untuk perjanjian Bolu Pandan dengan Kue Bolu Dewi yang sudah bersegel.
7. Buka Buku: lemari pendingin di Aset tetap, jurnal bulanan, dan bulan pertama yang sudah ditutup.

**Sebagai penitip (Roti Mas Anton)**

1. Setujui Hitung Sisa terakhir dari Kantin Pak Darto, atau tolak dengan alasan untuk membuka sanggahan.
2. Buka Antar untuk rencana antar besok ke Warung Bu Sri (dikonfirmasi) dan ke Kantin Pak Darto (menunggu jawaban toko).
3. Buka Ajuan untuk menjawab tawaran balik Toko Rina atas harga setor Roti Manis.
4. Buka Buku: laporan laba rugi, posisi keuangan, dan arus kas tiga bulan, jurnal otomatis dari setiap hitungan, HPP Roti Manis dari resep, oven dan motor antar di Aset tetap, PPh final per bulan dengan satu bulan sudah disetor, dan bulan pertama yang sudah ditutup.
5. Buka Dokumen untuk Laporan Keuangan bulan lalu yang sudah terbit dan ajuan ke Toko Rina.
6. Buka Cari toko untuk melihat toko terdekat di Malang dan Batu.

**Sebagai jastiper (Jastip Mbak Laras)**

1. Buka Sesi untuk tiga sesi: satu selesai, satu sedang belanja, dan satu yang masih menerima pesanan.
2. Buka Uang dan konfirmasi pembayaran awal Ayu yang menunggu. Riwayat uang memuat pembayaran, pelunasan, dan satu pengembalian dana.
3. Buka Belanja untuk sesi akhir bulan: satu barang Dimas di atas batas harga menunggu persetujuan, dan Tagihan Akhir Ayu dalam masa tinjau.
4. Buka Pesanan untuk melihat pesanan selesai dengan ulasan bintang 5 yang sudah dibalas, dan pesanan yang dibatalkan pemesan.
5. Buka Buku dan Laporan untuk pendapatan jasa titip dari pesanan yang selesai.

**Sebagai pemesan (Dimas)**

1. Kotak Tugas berisi persetujuan harga barang di atas batas dan pembayaran awal untuk sesi yang baru.
2. Buka Pesanan saya untuk linimasa setiap pesanan, catat pembayaran awal dengan foto bukti transfer, atau setujui harga barang.
3. Buka Pengeluaran untuk laporan pembayaran ke jastiper, dan Pengaturan untuk dua alamat kirim tersimpan.

**Tanpa masuk**

- `/cek` untuk mencocokkan PDF dokumen bersegel.
- `/cari/toko`, `/cari/penitip`, dan `/cari/jastip` untuk mencari mitra di galeri atau peta.
- `/p/roti-mas-anton/ROT-0001` untuk halaman produk yang dibuka dari QR kemasan.

## Menyetel ulang sendiri

Di komputer pengembang, `make demo-reset` mengosongkan basis data lokal lalu membuat ulang data demo. Rinciannya ada di [modul/demo.md](modul/demo.md).
