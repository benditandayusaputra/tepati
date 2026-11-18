# Modul titipan dan stok

Catatan ini menjelaskan kode di `api/internal/drop`, `api/internal/stock`, serta layar `app/src/routes/app/titipan`, `app/src/routes/app/stok`, dan `app/src/routes/app/catat`. Rujukan spesifikasi: FR-DRP, BR-DRP, BR-STK, EC-80 sampai EC-85, dan bagian 12.

## Dua jalan masuk barang

| Jalan | Alur |
|---|---|
| Titipan Masuk dicatat toko | Toko mencatat jumlah per produk. Stok langsung naik sebagai batch baru. Penitip punya 48 jam untuk menyanggah, lewat itu dianggap sesuai (BR-DRP-08). Toko boleh membatalkan dalam 15 menit (FR-DRP-12) |
| Surat Jalan dikirim penitip | Penitip mengirim lewat diri sendiri atau kurir dengan foto kirim dari kamera. Toko menandai tiba (foto dari kurir bila lewat kurir), lalu mengisi bukti terima. Selisih jumlah membuka sanggahan (BR-DRP-19, EC-82) |

- Setiap kejadian (dicatat, foto, tiba, diterima, disanggah, dibatalkan) ditambahkan ke `drop_events` yang hanya-tambah dan disegel di rantai kemitraan. Log perjalanan di layar dibaca dari sana.
- Foto bukti wajib dari kamera, bukan galeri (EC-83, `CAMERA_REQUIRED`). Berkas bukti hanya bisa dibuka kedua pihak.
- Surat Jalan tidak boleh dikirim lebih dari batas sebelum jam terima toko (EC-84, `WAYBILL_TOO_EARLY`). Tandai tiba di hari toko tutup ditolak (`STORE_CLOSED`).
- Batas 48 jam dianggap diterima melewati hari tutup toko (BR-DRP-15), memakai `schedule.StoreDays`.
- Surat Jalan yang tidak pernah tiba dibatalkan otomatis setelah 72 jam (EC-80).
- Serah terima langsung yang mengonfirmasi selisih tidak membuka sanggahan (EC-85).

## Stok

- Setiap penerimaan membuat batch dengan tanggal kedaluwarsa dari umur simpan produk. Pergerakan stok ditulis ke `stock_movements` yang hanya-tambah.
- Pengurangan selalu FEFO lewat `kernel.AllocateFEFO`: batch yang kedaluwarsa paling awal dipakai lebih dulu (BR-STK-02, contoh bagian 12).
- Status batch (aman, segera habis masa, kedaluwarsa) mengikuti ambang BR-STK-04.
- `GET /stock`, `/stock/partnerships/:id`, dan `/stock/partnerships/:id/products/:product` hanya membaca. Usaha yang bukan pihak kemitraan mendapat 404 (BR-AUTHZ-02).
- Bukti terima disimpan lewat antrean luring bersama fotonya, sama seperti Titipan Masuk (lihat `publik.md`).

## Daftar Titipan dan stok gabungan

- `GET /drops` menerima `q`, `mitra`, `status`, `from`, `to`, dan `cursor`, berhalaman 25 baris, dan setiap baris membawa `store_timezone` (FR-DRP-10). Aturan bersama di `daftar.md`.
- `GET /stock` menambah `shelf_life_days`, `nearest_expiry` (kedaluwarsa terdekat dari batch yang masih bersisa, `null` bila tidak ada), dan `status` dari `stockdomain.BatchStatus` pada tanggal lokal usaha (FR-STK-05).
- Layar `/app/titipan` menampilkan daftar dengan saringan. Kartu stok `/app/stok/[mitra]/[produk]` membaca tiga titik akhir yang sudah ada dan menggabungkan mutasi per dokumen sumber dan jenis (FR-STK-04).

## Belum dikerjakan

- Penyelesaian sanggahan lengkap menunggu K-21. Saat ini sanggahan hanya dibuka dan tercatat.
- Batas jarak tempuh ke toko memakai kelompok jarak kasar (BR-DRP-14).

## Uji

- Domain: `TestBR_DRP_15_DeemedWindowSkipsClosedDays`, `TestBR_DRP_21_EC_84_WaybillTooEarly`, `TestBR_DRP_19_ShortfallReason`, `TestBR_STK_02_FEFOExampleSection12`, `TestBR_STK_04_BatchStatusThresholds`.
- Integrasi: `TestFR_DRP_01_StoreRecordsTwentyAndStockRises`, `TestBR_DRP_07_SameKeyCreatesOneDrop`, `TestBR_DRP_08_StoreRecordDeemedAfterFortyEightHours`, `TestE2E_09_EC_82_WaybillShortfallOpensDispute`, `TestEC_80_WaybillNeverArrivesCancelledAfterSeventyTwoHours`, `TestEC_83_GalleryPhotoRejectedForDispatch`, `TestEC_84_WaybillSixHoursBeforeReceivingRejected`, `TestEC_85_InPersonReceiptConfirmsShortfallWithoutDispute`, `TestBR_DRP_01_RulesAndIsolation`.
- Integrasi stok: `TestBR_AUTHZ_02_OutsiderGetsNotFoundForPartnershipStock`, `TestFR_STK_05_CombinedStockShowsNearestExpiryAndStatus`.
- Integrasi daftar: `TestFR_DRP_10_ListFiltersPartnerStatusDateAndNumber`, `TestSpec26_8_DropListPagesWithoutGapsOrRepeats`, `TestBR_AUTHZ_02_DropListWithForeignPartnerIsEmpty`.
- E2E: `e2e/tests/titipan/e2e-09-alur-j.spec.ts`, `e2e/tests/pwa/e2e-22-luring.spec.ts`, `e2e/tests/keamanan/e2e-24-isolasi.spec.ts`.
