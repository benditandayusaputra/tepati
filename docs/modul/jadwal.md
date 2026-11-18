# Modul jadwal: jam buka, pengumuman tutup, ketepatan, kalender

Catatan ini menjelaskan kode di `api/internal/schedule` dan layar di `app/src/routes/app/jadwal`, `app/src/routes/t/[slug]`. Rujukan spesifikasi: FR-JDW-01 sampai 03, FR-JDW-06 sampai 08, BR-JDW-01 sampai 10.

## Tujuan

1. Toko menyimpan jam buka dan jam terima per hari dalam zona toko. Perubahan berlaku paling cepat besok dan disimpan sebagai versi baru (BR-JDW-02).
2. Pengumuman tutup dinomori `PT-<YYYYMM>-<4 angka per toko>` dan disegel di rantai setiap kemitraan aktif (BR-JDW-10).
3. Ketepatan pemberitahuan dihitung per kemitraan saat pengumuman dicatat, disimpan, dan tidak dihitung ulang (BR-JDW-03).

## Aturan ketepatan

`domain/timeliness.go`. Batas pemberitahuan dari Kesepakatan (`notice_cutoff_days`, `notice_cutoff_time` dalam menit). Hari buka pertama yang terdampak dicari dari jam buka. Batasnya adalah hari itu dikurangi jumlah hari, pada jam batas, di zona toko.

| Keadaan | Hasil |
|---|---|
| Diumumkan sebelum atau tepat pada batas | `ON_TIME` |
| Setelah batas, sebelum jam buka pertama yang terdampak | `LATE` |
| Pada atau setelah jam buka pertama yang terdampak | `AFTER_START` |
| Tidak ada hari buka yang terdampak | `NONE` |

Mengubah pengumuman membuat nomor baru yang menggantikan yang lama. Bila perubahan hanya memendekkan rentang, ketepatan lama diwarisi. Bila tidak, ketepatan dihitung lagi saat itu. Pembatalan juga bernomor baru dan disegel. Pengumuman yang sudah mulai tidak bisa diubah atau dibatalkan (`CLOSURE_STARTED`).

## Lapisan

| Lapisan | Berkas | Isi |
|---|---|---|
| Domain | `hours.go`, `closure.go`, `timeliness.go`, `calendar.go` | Validasi rentang, jenis tutup dan alasan wajib (BR-JDW-04), ketepatan, kalender 14 hari, status publik |
| Usecase | `hours.go`, `closures.go` | Transaksi tunggal: pengumuman, status per kemitraan, segel, dan audit |
| Penyimpanan | `adapter/store` | sqlc `scheduledb`. Tabel `store_closures` hanya-tambah lewat pemicu |
| HTTP | `adapter/http` | `/schedule/hours`, `/schedule/closures`, `/schedule/stores/:id/calendar`, `/public/stores/:slug/status` |

## Antarmuka

- `/app/jadwal` untuk toko: kepala berilustrasi (IL-03) dengan ringkasan jam buka, jam mingguan, dan daftar pengumuman dengan tombol batal. Setiap hari punya pilihan Tutup, Jam tertentu, atau 24 jam, dan ada tombol "Buka 24 jam setiap hari".
- Buka 24 jam disimpan sebagai rentang 00.00 sampai 24.00 (`0` sampai `1440` menit) tanpa kolom baru, jadi aturan ketepatan dan kalender tidak berubah. Jam terima titipan tetap bisa dibatasi. Pembacaan mode ada di `app/src/lib/features/jadwal/hours.ts`.
- `/app/jadwal/tutup` mengumumkan tutup dan langsung menampilkan ketepatan per mitra.
- `/app/jadwal/toko/[id]` kalender 14 hari untuk penitip mitra. Pihak lain mendapat 404.
- `/t/[slug]` status publik "Buka", "Tutup hari ini", atau "Tutup sementara sampai ...".

## Pengikut pengumuman

`Service.Followers` dipanggil di transaksi pengumuman. Modul antar membatalkan rencana yang terdampak dan mengirim pemberitahuan mendesak ke semua penitip aktif (lihat `antar.md`). Toko melihat tanda terkirim dan dibaca kabar tutup di `/app/jadwal` dari `GET /notifications/receipts/closures`.

`usecase.Service.StoreDays` dipakai modul titipan untuk menghitung batas 48 jam yang melewati hari tutup toko (BR-DRP-15).

## Uji

- Domain: `schedule/domain/*_test.go`.
- Integrasi: `schedule/usecase/schedule_integration_test.go`, termasuk `TestBR_JDW_03_TimelinessAtZoneBoundaries` di batas WIB, WITA, dan WIT, `TestBR_JDW_10_ClosureIsNumberedAndSealed`, dan isolasi `TestFR_JDW_06_PartnerSeesCalendarStrangerGetsNotFound`.
- E2E: `e2e-08-umumkan-tutup` (Alur I dengan spanduk mendesak dan rencana batal), `e2e-11-tenggat-libur`, `e2e-12-basi-saat-tutup`.
