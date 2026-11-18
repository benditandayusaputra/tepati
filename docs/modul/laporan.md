# Modul laporan: dasbor usaha 30 hari dan mesin saran

Catatan ini menjelaskan kode di `api/internal/report`. Rujukan spesifikasi: bagian 18 (BR-RPT-01 sampai 04, FR-RPT-05, FR-RPT-06), 19.2 dan 19.3 (INS-01, INS-02, INS-03, INS-06, INS-11, INS-12, INS-16).

## Endpoint

`GET /dashboard` untuk pemilik usaha CONSIGNOR atau STORE. Bentuk JSON ada di rancangan K-49 bagian 1.2: `side`, `timezone`, `period`, `totals`, `settlements` (umur Setoran), `net_profit`, `daily` (tepat 30 hari), `top_products` dan `top_partners` (paling banyak 5), `insights` (paling banyak 6).

- 401 tanpa sesi. 404 bila pemanggil tidak memiliki usaha, memiliki usaha JASTIPER, atau hanya anggota STAFF (BR-RPT-01). Yang dicari hanya keanggotaan `OWNER` yang aktif.
- Jastiper dan pemesan memakai `GET /jastip/summary` dan `GET /jastip/buyer-summary` di modul jastip, karena jumlah wajib dikembalikan berasal dari `obligationsOf` di usecase jastip dan depguard melarang usecase memanggil usecase modul lain.

## Waktu dan jendela

- `today` adalah tanggal lokal `Clock.Now()` di zona usaha. Jendela `[today - 29, today]` (`domain.Window`, BR-RPT-04).
- `Period.Bounds(zone)` mengubah hari lokal menjadi rentang instan setengah terbuka `[tengah malam lokal hari pertama, tengah malam lokal sesudah hari terakhir)`. SQL hanya membandingkan `@from_at` dan `@to_at`, pengelompokan per hari memakai satu `AT TIME ZONE @timezone`.
- SQL hanya mengembalikan hari yang ada penjualannya. `domain.FillDays` mengisi hari kosong dengan nol, dicocokkan lewat string `DateOnly`.
- Laba 30 hari memakai `entry_date` jurnal (sudah tanggal lokal) dan `ledgerdomain.IncomeStatementOf`, fungsi yang sama dengan Laporan Keuangan. `null` bila usaha belum mengaktifkan Buku.
- Jatuh tempo Setoran dibandingkan di zona toko lewat `settlementdomain.IsOverdue`.

## Definisi angka

- Penjualan, bagian toko, dan bagian penitip dibaca dari `sale_allocations` apa adanya, termasuk koreksi, penyesuaian nilai, dan alokasi yang ditahan sanggahan. Karena Setoran juga dibaca dari tabel ini, angka dasbor sama dengan Setoran (BR-RPT-03).
- Peringkat produk menggabungkan `drop_items`, jadi alokasi penyesuaian nilai (tanpa baris titipan) tidak masuk peringkat produk. Peringkat mitra tidak punya penggabungan itu dan jumlahnya sama dengan total.
- Umur Setoran: belum lunas berisi semua Setoran terbuka, lewat tempo tanpa sanggahan, dan jatuh tempo dalam 3 hari tanpa sanggahan.
- Indeks `sale_allocations_partnership_occurred_idx` (migrasi 00021) melayani saringan kemitraan dan `occurred_at` pada keempat kueri penjualan, termasuk alokasi yang sudah masuk Setoran.
- Isolasi: setiap kueri dibatasi `@org_id IN (consignor_org_id, store_org_id)`, jadi hanya kemitraan milik pemanggil yang terbaca (BR-RPT-02).

## Mesin saran

Semua aturan saran ada di `report/domain`, satu pelaksana. Usecase hanya menghitung masukan boolean dengan fungsi yang sudah ada (`stockdomain.BatchStatus`, `settlementdomain.IsOverdue`, `stockdomain.AgeDays`, `jastipdomain.SessionOpen`).

| Kode | Tingkat | Aturan |
|---|---|---|
| INS-01 | HIGH | Batch dengan sisa stok sudah lewat kedaluwarsa |
| INS-16 | HIGH | Produk mudah basi yang hari terakhir jualnya jatuh pada hari tutup toko terdekat yang belum dibatalkan atau diganti. Menggantikan INS-02 untuk batch yang sama |
| INS-02 | HIGH atau MEDIUM | Batch mendekati kedaluwarsa. HIGH bila laju jual 14 hari terakhir tidak menghabiskan sisa sebelum hari kedaluwarsa (hari itu masih dihitung hari jual). Kemitraan ACTIVE dan ENDING sama-sama memakai laju jualnya |
| INS-03 | MEDIUM | Sisa stok produk di satu kemitraan kurang dari 3 hari jual. Pembagi adalah umur kemitraan bila lebih muda dari 14 hari. Hanya kemitraan ACTIVE, karena kemitraan ENDING tidak menerima kiriman baru |
| INS-06 | HIGH | Setoran lewat tempo yang tidak disanggah |
| INS-11 | LOW | Sesi jastip terbuka tutup kurang dari 24 jam lagi dan pesanan di bawah setengah kuota |
| INS-12 | HIGH | Pengembalian dana jatuh tempo kurang dari 12 jam lagi, termasuk yang sudah lewat |

Urutan: HIGH, MEDIUM, LOW, lalu nilai terbesar, dipotong 6 (`domain.Rank`).

## Uji

- Domain: `report/domain/*_test.go` (`TestBR_RPT_04_WindowCoversThirtyLocalDays`, `TestBR_ORG_08_PeriodBoundsAreLocalMidnights`, `TestFR_RPT_05_FillDaysZeroFillsThirtyDays`, `TestFR_RPT_06_AgeSettlementsBuckets`, `TestINS_01_...`, `TestINS_02_...`, `TestINS_03_...`, `TestINS_06_...`, `TestINS_11_...`, `TestINS_12_...`, `TestINS_16_...`, `TestSpec19_3_RankPutsHighFirstThenLargerAmountAndCapsAtSix`).
- Integrasi: `report/usecase/*_integration_test.go` (total sama dengan Setoran, laba sama dengan Laporan Keuangan, 30 hari lokal WITA, isolasi toko bersama dan toko tanpa kemitraan termasuk batch kedaluwarsa pihak lain, 404 untuk pengguna biasa, jastiper, dan staf, INS-01, INS-02 dan INS-03 untuk kemitraan ENDING, INS-03, INS-06, INS-16 dengan pengumuman tutup lalu pembatalannya).
- Penerimaan K-49: `demo/dashboard_integration_test.go` `TestBR_RPT_03_DemoDashboardMatchesSettlementsAndJournal` pada data demo.

## Belum dikerjakan

- Pemberitahuan kedaluwarsa INS-01 yang dicatat waktunya (BR-CNT-11). Dasbor hanya menampilkan saran.
- INS-04, INS-05, INS-07, INS-09, INS-10, INS-13, INS-14, INS-15, INS-17.
