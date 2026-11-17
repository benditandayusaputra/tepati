# Modul Konfirmasi Langsung dan antrean luring

Catatan ini menjelaskan `api/internal/kernel/inperson.go`, `api/internal/klg`, penerapannya di modul titipan, serta `app/src/lib/domain/inperson.ts`, `app/src/lib/features/klg`, dan `app/src/lib/offline`. Rujukan spesifikasi: bagian 16 (FR-KLG, BR-KLG) dan FR-PWA-06 sampai 09.

## Algoritma

- `K = HMAC-SHA256(KLG_MASTER, user_id || "|" || key_version)` (BR-KLG-01).
- Muatan kanonik Titipan Masuk: `{v, type, client_id, partnership_id, lines[{product_id, qty}]}` dengan baris diurutkan menurut `product_id`, lalu `h = SHA-256(kanonik)`.
- Kode 8 angka dari `HMAC-SHA256(K, "KLG1" || h || langkah)` dengan pemotongan dinamis. Langkah 10 menit, server menerima langkah waktu catat dan satu langkah di sebelahnya (BR-KLG-02).
- Go dan TypeScript diuji dengan vektor emas yang sama di `api/testdata/golden/inperson.json` (BR-KLG-10).
- `KLG_MASTER` opsional. Bila kosong, kunci induk diturunkan dari `PASSWORD_PEPPER` dengan HMAC berlabel. Isi variabel ini di produksi agar rotasi pepper tidak mengubah kunci.

## Alur

1. Penyetuju membuka `/app/pindai` saat ada sinyal. Kunci `K` diambil dari `GET /in-person/key` dan disimpan di IndexedDB. Kunci dihapus saat halaman masuk dibuka (BR-PWA-02). Kunci dicabut lewat `POST /in-person/key/revoke`, keluar dari semua perangkat, atau ganti kata sandi (BR-KLG-06).
2. Toko mengisi Titipan Masuk, menekan Minta konfirmasi langsung, lalu menampilkan QR tantangan berisi muatan, nama barang, dan nama pencatat.
3. Penyetuju memindai QR dari foto. Aplikasi memastikan kemitraannya milik penyetuju, menampilkan ringkasan, lalu menghitung kode setelah Sesuai.
4. Toko mengetik kode. Catatan masuk antrean IndexedDB dan terkirim sendiri saat sinyal kembali.
5. Server menyusun ulang muatan dari catatan, mencocokkan kode dengan kunci setiap anggota usaha penitip, lalu menandai titipan `CONFIRMED` dengan metode `IN_PERSON` atas nama penyetuju. Kode yang tidak cocok membuat titipan tetap menunggu persetujuan biasa dan kedua pihak diberi tahu (BR-KLG-05).

## Antrean luring

- `/app/antrean` menampilkan catatan, status, waktu dicatat, waktu terkirim, Kirim sekarang, Tinjau, dan Buang. Jumlahnya tampil di kepala aplikasi (FR-PWA-08).
- Catatan dikirim berurutan per kemitraan. Catatan yang ditolak server menahan catatan berikutnya pada kemitraan yang sama (BR-PWA-04).
- Waktu dicatat perangkat yang lebih dari 5 menit di depan jam server diganti waktu diterima (BR-PWA-07). Halaman titipan menampilkan waktu dicatat dan waktu diterima server (FR-PWA-09).

## Belum dikerjakan

- Konfirmasi Langsung untuk Hitung Sisa, bukti terima, dan pembayaran tunai. Algoritma dan antrean sudah umum, tetapi baru dipasang di Titipan Masuk.
- Kode tantangan 10 karakter untuk diketik (FR-KLG-01) dan pemindaian kamera langsung. Saat ini QR dibaca dari foto.
- Batas lima kode salah per dokumen (BR-KLG-04), karena belum ada jalur mengulang kode untuk titipan yang sudah tersimpan.
- Peringatan selisih jam HP (BR-KLG-08). Foto luring, antrean Hitung Sisa dan bukti terima, serta service worker sudah ada, lihat `publik.md`.

## Uji

- Unit Go: `TestBR_KLG_10_GoldenVectorsMatchTypeScript`, `TestBR_KLG_02_03_CodeBoundToPayloadAndNeighborSteps`, `TestBR_PWA_07_DeviceTimeTooFarAheadUsesReceivedTime`.
- Unit TypeScript: `inperson.test.ts`, `challenge.test.ts`, `order.test.ts`.
- Integrasi: `TestFR_KLG_06_07_ValidCodeConfirmsDropForApprover`, `TestBR_KLG_03_05_ChangedQuantityLeavesDropWaiting`.
- E2E: `e2e/tests/titipan/e2e-04-alur-c.spec.ts`.
