# Modul antar: rencana antar, jadwal antar tetap, antar gagal

Catatan ini menjelaskan kode di `api/internal/delivery` dan layar di `app/src/routes/app/antar`. Rujukan spesifikasi: bagian 11A, FR-ANT-01 sampai 08, BR-ANT-01 sampai 08, BR-STL-23, FR-STL-17, EC-93, EC-94.

## Rencana antar

- Penitip mengajukan jendela 30 menit sampai 4 jam di dalam jam terima toko, paling cepat 90 menit dari sekarang (`PLAN_TOO_SOON`, layar menawarkan Surat Jalan langsung). Di luar jam terima `OUTSIDE_RECEIVING_HOURS`, pada hari tutup `STORE_CLOSED`.
- Jendela aktif satu kemitraan tidak boleh bertumpuk. Dijaga `EXCLUDE delivery_plans_no_overlap` di basis data dan dipetakan ke `PLAN_OVERLAP`.
- Toko menjawab siap terima, usulkan jam lain, atau tidak bisa. Batas jawab dihitung `domain.AnswerBy` dan dijalankan mesin tenggat `PLAN_ANSWER` (status `UNANSWERED`). Usulan jam yang tidak dijawab penitip batal lewat `PLAN_PROPOSAL`.
- Peralihan status hanya lewat tabel `transitions` di `domain/plan.go`. Setiap peralihan disegel dan memberi tahu pihak lain.
- Titipan yang tiba di jendela rencana mengubah rencana menjadi `FULFILLED` (`assembly.arrivalRecorder`).
- Toko boleh mencatat penitip tidak datang 60 menit setelah jendela berakhir (`NO_SHOW`).

## Keadaan kosong

"Antar hari ini dan besok" (`DaftarRencana`) menampilkan ilustrasi IL-03 dengan "Lihat toko mitra" ke `/app/antar#mitra-antar`, juga di beranda. "Toko mitra" (`MitraAntar`) tanpa mitra aktif menampilkan "Cari toko". Kedua daftar pendek ini tidak diberi saringan.

## Jadwal antar tetap

Hari dan jam tetap per kemitraan. `GenerateStanding` dijalankan tenggat `PLAN_STANDING` pukul 00.05 di setiap zona usaha dan membuat rencana `SOURCE_STANDING` yang langsung dikonfirmasi, kecuali hari itu toko tutup.

## Toko mengumumkan tutup

`schedule.Service.Followers` memanggil `delivery.AfterClosure` di transaksi pengumuman. Rencana yang terdampak menjadi `CANCELLED_BY_CLOSURE` (BR-JDW-06) dan semua penitip aktif mendapat pemberitahuan mendesak `CLOSURE_ANNOUNCED` yang menaut ke kalender toko. Pembatalan pengumuman mengirim `CLOSURE_CANCELLED` biasa.

## Antar gagal

- Penitip mencatat dengan foto kamera di lokasi dan jarak ke toko dalam ember jarak (BR-ANT-05). Lokasi tidak disimpan mentah.
- `domain.FeeApplies` memutuskan biaya: tutup tepat waktu menolak catatan (`FAILED_DELIVERY_NOT_ALLOWED`), keadaan kahar tanpa biaya, tutup terlambat hanya bila diumumkan setelah barang berangkat. Paling banyak 4 biaya per kemitraan per bulan.
- Toko punya 72 jam untuk menolak. Bila diam, tenggat `FAILED_DELIVERY_CHARGE` membuat biaya berlaku dan biaya ikut Setoran berikutnya sebagai "Kompensasi antar gagal" (BR-STL-23). Bila tidak ada Setoran dalam 7 hari, `SETTLEMENT_CHARGE_FALLBACK` menerbitkan Setoran sendiri.
- Penolakan toko membuka sanggahan dengan subjek `FAILED_DELIVERY`. Hasilnya membatalkan atau memberlakukan biaya.

## Barang mudah basi saat toko tutup

Kueri `StoreFaultClosures` di `count.sql` menandai baris Hitung Sisa bila barang mudah basi kedaluwarsa di dalam tutup toko yang terlambat, setelah mulai, atau tanpa pemberitahuan, bukan keadaan kahar, dan tanpa waktu ambil barang. Formulir Hitung Sisa memilih alasan `EXPIRED_STORE_FAULT` sehingga barang itu tetap dibayar toko (BR-JDW-07, BR-JDW-08).

## Lapisan

| Lapisan | Berkas | Isi |
|---|---|---|
| Domain | `plan.go`, `fee.go` | Validasi jendela, batas jawab, peralihan status, aturan biaya |
| Usecase | `plans.go`, `answers.go`, `lifecycle.go`, `failed.go`, `read.go` | Satu transaksi per aksi: segel, pemberitahuan, tenggat |
| Penyimpanan | `adapter/store` | sqlc `deliverydb`, migrasi `00016_antar.sql` |
| HTTP | `adapter/http` | `/delivery-plans`, `/failed-deliveries` |

## Uji

- Domain: `delivery/domain/*_test.go`, termasuk EC-93 dan EC-94.
- Integrasi: `delivery/usecase/delivery_integration_test.go`.
- E2E: `e2e-08-umumkan-tutup` (Alur I), `e2e-10-antar-gagal`, `e2e-11-tenggat-libur`, `e2e-12-basi-saat-tutup`.

## Belum dikerjakan

- Pengingat rencana antar (FR-ANT-09).
- Sanggahan atas catatan penitip tidak datang.
- Titipan tidak ditandai gagal saat antar gagal dicatat.
- Layar "Cek buka besok" dan ringkasan besok (K-28).
