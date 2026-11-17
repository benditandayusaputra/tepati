# Modul tenggat, pemberitahuan, dan Kotak Tugas

Catatan ini menjelaskan kode di `api/internal/platform/deadline`, `api/internal/platform/notify`, `api/internal/notify`, `api/internal/task`, serta `app/src/lib/features/tugas` dan layar `app/src/routes/app/tugas` dan `app/src/routes/app/pemberitahuan`. Rujukan spesifikasi: FR-DSH, FR-NTF.

## Mesin tenggat

- Tenggat disimpan di tabel `deadlines` dan dijadwalkan di transaksi usecase yang sama. Penjadwalan ulang untuk subjek dan jenis yang sama menimpa tenggat yang masih menunggu.
- Penjadwalan mengirim `pg_notify('tepati_deadlines')`. `Engine.Run` mendengar kanal itu dan tidur sampai tenggat terdekat, paling lama 5 menit.
- `RunDue` mengambil satu tenggat jatuh tempo dengan `FOR UPDATE SKIP LOCKED` dan menjalankan penangannya di savepoint. Bila gagal, dicoba lagi dengan jeda yang makin panjang.
- Tenggat yang dijadwalkan ulang oleh penangannya sendiri tetap `PENDING` dengan waktu baru. Mesin hanya menandai `DONE` bila waktu tenggat tidak berubah selama penangan berjalan (`TestFR_STL_02_HandlerThatReschedulesItselfStaysPending`).
- Hanya mesin ini yang memutuskan tenggat. `POST /__test/clock` di biner uji ikut menjalankan tenggat yang jatuh tempo.

Penangan yang terdaftar di `cmd/api/consignment.go`: ajuan kedaluwarsa, titipan dianggap diterima, Surat Jalan dibatalkan setelah 72 jam, Hitung Sisa dianggap sesuai, setoran berkala, pembayaran dianggap diterima, giliran sanggahan 72 jam, dan eskalasi sanggahan 14 hari.

## Pemberitahuan dalam aplikasi

- `notify.Send` dan `SendToOrganization` menulis pemberitahuan di transaksi kejadiannya, lalu `pg_notify('tepati_notifications', userID)`.
- `Hub` mendengar kanal itu dan meneruskan ke pelanggan SSE di `GET /notifications/stream` (kejadian `notification` berisi jumlah belum dibaca dan pemberitahuan terbaru).
- Di peramban, `NotificationStream` memakai SSE dan beralih ke polling 30 detik bila sambungan putus. `Lonceng` menampilkan jumlah belum dibaca dan spanduk untuk pemberitahuan mendesak.
- Proxy SvelteKit meneruskan aliran tanpa penyangga (`x-accel-buffering: no`).

## Kotak Tugas

- Satu kueri `UNION` di `db/queries/task.sql` mengumpulkan tugas yang menunggu pengguna: tinjau titipan, tandai tiba, bukti terima, tinjau Hitung Sisa, tanggapan ajuan, tinjau pembayaran, dan bayar setoran, lengkap dengan tenggat.
- Layar menampilkan hitung mundur dari `app/src/lib/domain/countdown.ts`.

## Pemberitahuan dorong

- Kunci VAPID diturunkan dari `PASSWORD_PEPPER` (`platform/webpush.DeriveKeys`). `GET /push/key` memberi kunci publik.
- `POST /push/subscriptions` menyimpan langganan. Endpoint hanya dari layanan dorong yang dikenal (`domain.IsAllowedEndpoint`). Loopback hanya di lingkungan uji.
- `Hub.Observe` memanggil `PushService.Dispatch` setiap ada pemberitahuan baru. Pemberitahuan mendesak dan jenis bertanda D diklaim sekali (`pushed_at`) lalu dikirim ke semua perangkat. Langganan yang dijawab 404 atau 410 dihapus.
- `static/sw.js` menampilkan pemberitahuan dan memanggil `POST /notifications/:id/delivered`. Aliran SSE juga mencatat terkirim saat pemberitahuan sampai di tab yang terbuka.
- Pengaturan di `/app/pengaturan` (tombol aktifkan dan uji kirim). E2E-23 memakai langganan tiruan ke `/__test/push-sink/:id` dan `ServiceWorker.deliverPushMessage` lewat CDP.

## Belum dikerjakan

- Email untuk semua peristiwa bertanda E dan cache service worker untuk luring.

## Uji

- Integrasi: `TestFR_DSH_01_NTF_01_DropShowsTaskStockAndNotification`, dan semua uji tenggat di modul lain (`TestBR_PRP_08_...`, `TestBR_DRP_08_...`, `TestEC_80_...`, `TestFR_STL_02_...`).
- Domain: `TestFR_DSH_03_KindsHaveGroupTitleAndLink`, `app/src/lib/domain/countdown.test.ts`.
- E2E: `e2e/tests/titipan/e2e-09-alur-j.spec.ts` memeriksa pemberitahuan tiba di konteks toko dalam 3 detik.
