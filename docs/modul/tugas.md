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
- Urutan dan ikon empat kelompok ada di `features/tugas/groups.ts` (`TASK_GROUPS`, `TASK_GROUP_ICONS`), dipakai `KotakTugas` dan saringan.
- `/app/tugas` punya saringan "Kelompok" (`?kelompok=`, FR-DSH-03) yang disaring di `load` (`filterTasks`). Bila tidak ada tugas, halaman menampilkan keadaan kosong "Tidak ada tugas. Semua catatan sudah beres." dengan "Kembali ke beranda"; bila saringan tidak cocok, "Tampilkan semua". Kalimat kosong milik `KotakTugas` sendiri hanya tampil di beranda.

## Beranda per peran

- `routes/app/+page.server.ts` menunggu Kotak Tugas (`/tasks`) dan mengalirkan `home` sebagai janji. Pemuatnya dipilih lewat `HOME_LOADERS: Record<Role, HomeLoader>`: penitip dan toko memanggil `/dashboard` dan `/delivery-plans` (toko juga `/partnerships`), jastiper `/jastip/summary`, pemesan `/jastip/buyer-summary` dan `/public/jastip`. Semua lewat `loadOptional`, jadi beranda tetap tampil bila ringkasan gagal.
- `features/dasbor/Dasbor.svelte` menaruh Kotak Tugas lebih dulu untuk semua peran, lalu `Kerangka` selama ringkasan dimuat, lalu satu cabang per peran: `DasborUsaha` (penitip dan toko, dibedakan lewat peta di `usaha.ts` dan `metrik.ts`), `DasborJastiper`, atau `DasborPemesan`. Bila ringkasan kosong atau gagal, tampil "Ringkasan belum bisa dimuat."
- Di layar `desktop:` angka kunci berada di baris pertama, grafik harian di samping Kotak Tugas, lalu saran dan peringkat. Di bawahnya urutan DOM sama dengan urutan baca.
- Kotak Tugas jastiper dan pemesan masih kosong, jadi di `desktop:` grafik harian jastiper dan Pesanan berjalan pemesan memanjang dua baris, dan kolom kanan diisi Sesi berjalan atau "Uang di jastiper" di bawah Kotak Tugas.
- Angka kunci di `kpi.ts`, saran di `saran.ts` (satu pembangun per kode INS), tanggal grafik di `series.ts` (tanggal lokal dari API diformat dalam UTC supaya tidak bergeser satu hari; rentang 30 hari diberi label tiap 7 hari dari hari ini, dan periode yang melewati pergantian tahun menulis tahun di kedua tanggal).
- Kotak Tugas jastiper dan pemesan masih kosong karena `task.sql` belum punya jenis tugas jastip.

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
- Beranda: `app/src/lib/features/dasbor/*.test.ts` (angka kunci, saran, tanggal grafik, metrik, linimasa, Hitung cepat) dan `e2e/tests/aksesibilitas/e2e-26-beranda-peran.spec.ts` (axe pada beranda empat peran, grafik sebagai tabel, angka dasbor sama dengan Setoran).
