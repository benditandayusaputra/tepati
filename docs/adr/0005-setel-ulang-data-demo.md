# ADR 0005: setel ulang data demo dengan mengosongkan semua tabel

## Konteks

Spesifikasi 30.1 meminta data demo disetel ulang setiap malam. Skema sudah punya penanda `is_demo` dan pengecualian `tepati.demo_reset` di pemicu hanya-tambah. Menghapus hanya baris milik usaha demo berarti menelusuri lebih dari 60 tabel yang saling berkunci asing tanpa `ON DELETE CASCADE`, termasuk tabel tanpa kunci asing seperti tenggat dan sumber jurnal. Kesalahan urutan atau baris yatim bisa membuat mesin tenggat gagal di produksi.

## Keputusan

Setel ulang memakai fungsi `demo_reset()` yang menjalankan `TRUNCATE ... CASCADE` untuk semua tabel di skema aktif, kecuali tabel referensi wilayah, kategori, dan versi migrasi. Perintah hanya berjalan bila `DEMO_RESET_ALLOWED=true`. Data demo dibuat ulang lewat usecase asli, bukan SQL langsung, supaya jurnal dan segel sama dengan pemakaian nyata.

## Akibat

- Lingkungan yang menjalankan setel ulang adalah lingkungan demo. Akun yang didaftarkan sendiri juga ikut terhapus setiap malam, dan hal ini harus ditulis di halaman akun contoh.
- Setel ulang selektif tetap mungkin nanti dengan memanfaatkan `is_demo` dan `tepati.demo_reset`, tanpa mengubah perintah `demo`.
