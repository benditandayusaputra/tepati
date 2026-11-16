# Segel berantai dan foto bertanda

Catatan ini menjelaskan `api/internal/platform/seal`, pemakaian segel di modul jadwal dan dokumen, serta `app/src/lib/domain/photo-stamp.ts` dan `app/src/lib/features/berkas`. Rujukan spesifikasi: FR-SIG-01 sampai 04, BR-SIG-01 sampai 10.

## Entri segel

- Satu rantai per kemitraan, sesi jastip, pesanan jastip, dan buku usaha (`chain_type`, `chain_id`, BR-SIG-01).
- Hash entri adalah SHA-256 dari baris-baris: versi `tepati-seal-v1`, jenis dan ID rantai, nomor urut, peristiwa, jenis, ID, dan nomor entitas, hash isi kanonik, pelaku, waktu kejadian RFC 3339 dalam mikrodetik, dan hash entri sebelumnya (BR-SIG-02).
- Hash entri ditandatangani Ed25519. Kunci privat dari `SEAL_PRIVATE_KEY`, kunci publik diterbitkan di `/cek` lewat `GET /public/seal-keys` (FR-SIG-03).
- Kode segel pendek `XXXX-XXXX` adalah base32 dari lima bait pertama hash entri.
- Penambahan memakai kunci nasihat per rantai di transaksi peristiwanya, sehingga segel dan peristiwa jadi atau batal bersama (BR-SIG-03).
- Pemicu `seals_append_only` menolak ubah dan hapus, kecuali hapus saat `tepati.demo_reset = 'on'` untuk reset demo (BR-SIG-04).

## Pemeriksaan

- `Checker.VerifyEntity` dipanggil setiap dokumen dibuka (FR-SIG-02).
- `Checker.VerifyAllChains` berjalan setiap hari pukul 00.20 WIB dari `cmd/api` (FR-SIG-04). Rantai yang putus, entri yang diubah, atau urutan yang bolong dicatat sebagai peristiwa keamanan `seal_invalid`.

## Foto bertanda

- `photoStampText` menyusun "Tepati, {nomor dokumen}, {tahap}, {tanggal} {jam} {zona}". Tahap KIRIM, TIBA, TERIMA, atau GAGAL hanya untuk serah terima (BR-SIG-07).
- `prepareImage` menggambar foto ke kanvas, membubuhkan tanda di sudut kiri bawah, dan mengodekan ulang JPEG, sehingga metadata lokasi terbuang.
- `AmbilFoto.svelte` memakai keduanya, lalu mengunggah dengan sumber `CAMERA` atau `GALLERY`. Server mengodekan ulang lagi dan menyimpan SHA-256 serta sidik 64 bit (BR-SIG-08, BR-SIG-09). Dua gambar mirip bila jarak Hamming 6 atau kurang (BR-SIG-10).

## Belum dikerjakan di kartu ini

- Waktu ambil di perangkat dan kelompok jarak foto serah terima (BR-SIG-13) dibuat bersama Surat Jalan (K-23).
- Rantai buku per usaha dan pemeriksaan jurnal seimbang (BR-SIG-14) dibuat bersama jurnal (K-31).
- Paket Bukti (FR-SIG-05 sampai 07) menyusul di tahap sanggahan.

## Uji

- `platform/seal/entry_test.go` untuk bentuk entri dan kode.
- `platform/seal/writer_integration_test.go`: `TestBR_SIG_03_AppendBuildsVerifiableChain`, `TestBR_SIG_04_SealsAreAppendOnly`, dan `TestFR_SIG_04_DailyCheckDetectsBrokenChain` (rantai putus terdeteksi).
- `app/src/lib/domain/photo-stamp.test.ts` untuk BR-SIG-07.
