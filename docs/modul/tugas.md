# Modul tenggat, pemberitahuan, dan Kotak Tugas

Catatan ini menjelaskan kode di `api/internal/platform/deadline`, `api/internal/platform/notify`, `api/internal/notify`, `api/internal/task`, serta `app/src/lib/features/tugas` dan layar `app/src/routes/app/tugas` dan `app/src/routes/app/pemberitahuan`. Rujukan spesifikasi: FR-DSH, FR-NTF.

## Mesin tenggat

- Tenggat disimpan di tabel `deadlines` dan dijadwalkan di transaksi usecase yang sama. Penjadwalan ulang untuk subjek dan jenis yang sama menimpa tenggat yang masih menunggu.
- Penjadwalan mengirim `pg_notify('tepati_deadlines')`. `Engine.Run` mendengar kanal itu dan tidur sampai tenggat terdekat, paling lama 5 menit.
- `RunDue` mengambil satu tenggat jatuh tempo dengan `FOR UPDATE SKIP LOCKED` dan menjalankan penangannya di savepoint. Bila gagal, dicoba lagi dengan jeda yang makin panjang.
- Hanya mesin ini yang memutuskan tenggat. `POST /__test/clock` di biner uji ikut menjalankan tenggat yang jatuh tempo.

Penangan yang terdaftar di `cmd/api/consignment.go`: ajuan kedaluwarsa, titipan dianggap diterima, Surat Jalan dibatalkan setelah 72 jam, Hitung Sisa dianggap sesuai, setoran berkala, dan pembayaran dianggap diterima.

## Pemberitahuan dalam aplikasi

- `notify.Send` dan `SendToOrganization` menulis pemberitahuan di transaksi kejadiannya, lalu `pg_notify('tepati_notifications', userID)`.
- `Hub` mendengar kanal itu dan meneruskan ke pelanggan SSE di `GET /notifications/stream` (kejadian `notification` berisi jumlah belum dibaca dan pemberitahuan terbaru).
- Di peramban, `NotificationStream` memakai SSE dan beralih ke polling 30 detik bila sambungan putus. `Lonceng` menampilkan jumlah belum dibaca dan spanduk untuk pemberitahuan mendesak.
- Proxy SvelteKit meneruskan aliran tanpa penyangga (`x-accel-buffering: no`).

## Kotak Tugas

- Satu kueri `UNION` di `db/queries/task.sql` mengumpulkan tugas yang menunggu pengguna: tinjau titipan, tandai tiba, bukti terima, tinjau Hitung Sisa, tanggapan ajuan, tinjau pembayaran, dan bayar setoran, lengkap dengan tenggat.
- Layar menampilkan hitung mundur dari `app/src/lib/domain/countdown.ts`.

## Belum dikerjakan

- Pemberitahuan dorong, email, dan tanda terkirim (K-26).

## Uji

- Integrasi: `TestFR_DSH_01_NTF_01_DropShowsTaskStockAndNotification`, dan semua uji tenggat di modul lain (`TestBR_PRP_08_...`, `TestBR_DRP_08_...`, `TestEC_80_...`, `TestFR_STL_02_...`).
- Domain: `TestFR_DSH_03_KindsHaveGroupTitleAndLink`, `app/src/lib/domain/countdown.test.ts`.
- E2E: `e2e/tests/titipan/e2e-09-alur-j.spec.ts` memeriksa pemberitahuan tiba di konteks toko dalam 3 detik.
