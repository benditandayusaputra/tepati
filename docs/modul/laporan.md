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

## Laporan per rentang (K-50)

Halaman `/app/laporan` membaca lima endpoint, semuanya dari server SvelteKit (peramban tidak memanggilnya langsung). Kueri: `preset=TODAY|LAST_7|LAST_30|THIS_MONTH|LAST_MONTH` atau `from` dan `to` (tanggal lokal ISO). Tanpa keduanya berarti `LAST_30`, yang sama persis dengan jendela dasbor. Bila `from` atau `to` ada, `preset` diabaikan.

| Endpoint | Isi | 404 | 409 |
|---|---|---|---|
| `GET /reports/sales` | Total, per mitra, per produk, per hari (FR-RPT-01 sampai 05) | bukan pemilik usaha titip jual | |
| `GET /reports/settlements` | Setoran per status, lewat tempo, per mitra, umur (FR-RPT-06) | sama | |
| `GET /reports/disputes` | Sanggahan dibuka, selesai, rata-rata jam selesai, hasil (FR-RPT-10) | sama | |
| `GET /jastip/report` | Pesanan dan uang per sesi (FR-RPT-07) | tanpa usaha | `JASTIPER_ONLY` |
| `GET /jastip/buyer-report` | Pengeluaran pemesan per jastiper dan per bulan (FR-RPT-09) | | |

Kepemilikan diperiksa sebelum rentang, jadi bukan pemilik selalu mendapat 404. Galat rentang 422 dengan isian: `from` atau `to` `DATE_INVALID`, `to` `RANGE_TOO_LONG` (lebih dari 366 hari), `preset` `PRESET_UNKNOWN`. Aturannya satu, `RangeRequest.PeriodOn` di `report/domain/range.go`, dipakai modul laporan dan modul jastip.

Definisi angka:
- Penjualan, untung toko, dan bagian penitip dari `sale_allocations`. Unit dikembalikan dari `return_allocations` pada tanggal Hitung Sisa (`counts.occurred_at`), bukan dari pergerakan stok. Unit masuk dari pergerakan stok `RECEIVE`. Koreksi pengembalian lewat sanggahan jatuh pada tanggal hitung asalnya.
- Persen dikembalikan `RoundHalfUp(dikembalikan * 10000, masuk)` dalam BPS, 0 bila tidak ada unit masuk, dan bisa di atas 100% bila barang masuk sebelum rentang.
- Penyesuaian nilai (`drop_item_id` kosong) menjadi baris produk tanpa ID. Barisnya hanya memindahkan uang antara untung toko dan bagian penitip, omzet tidak berubah.
- Sudah dibayar (Rekap harian) dari pembayaran `CONFIRMED` menurut `paid_on`, toko ke penitip dikurangi penitip ke toko.
- Setoran per status dan per mitra menghitung Setoran yang terbit pada rentang, tanpa `REPLACED` dan `VOID`. Umur adalah potret semua Setoran yang belum lunas per hari ini (`as_of`), memakai kueri dan pemetaan dasbor. Kompensasi (BR-STL-24) adalah `charges_total` dan tidak masuk omzet.
- Batas hari laporan mengikuti zona usaha pemanggil (BR-RPT-04). Jatuh tempo dan lewat tempo Setoran tetap memakai zona toko (BR-ORG-08), jadi penitip di zona lain bisa melihat penjualan dekat tengah malam pada hari yang berbeda dari toko.

Aplikasi: `features/laporan` membangun satu `ReportSheet` per tab (`lib/domain/laporan.ts`) yang dipakai tabel layar, berkas Excel, dan lembar cetak, sehingga ketiganya tidak bisa berbeda. Tab per peran: penitip Penjualan, Setoran, Sanggahan, Pembukuan; toko ditambah Rekap harian; jastiper Jastip per sesi (termasuk kolom dan angka "Kompensasi wanprestasi" dari `compensation_amount`) dan Pembukuan; pemesan hanya Pengeluaran. Menu: butir Laporan di grup Buku untuk peran usaha, butir Pengeluaran di grup Belanja untuk pemesan.

Uji K-50:
- Domain: `range_test.go` (`TestFR_RPT_11_PresetsResolveFromLocalToday`, `TestBR_RPT_04_CustomRangeAtMost366Days`), `sales_test.go` (`TestFR_RPT_02_BreakDownSalesByPartnerProductAndDay`, `TestBR_RPT_03_ValueAdjustmentRowKeepsProductTotalsEqual`, `TestFR_RPT_04_ReturnedPercentRoundsHalfUp`, `TestFR_RPT_01_PaidPartnerWithoutSalesIsListed`, `TestBR_CNT_15_StoreFaultSalesCountedSeparately`, `TestFR_RPT_03_ProductPartnerNameOnlyWhenSinglePartner`), `settlement_report_test.go`, `dispute_report_test.go`.
- Integrasi: `report/usecase/laporan_integration_test.go` (total sama dengan dasbor dan Setoran, pengembalian, rekap harian, zona usaha, umur, sanggahan dibuka lalu ditarik, isolasi, 404 untuk pengguna biasa dan jastiper, rentang terlalu panjang), `demo/report_integration_test.go` (`TestBR_RPT_03_DemoSalesReportMatchesDashboard`).
- Aplikasi: `lib/domain/laporan.test.ts`, `features/laporan/*.test.ts`. E2E-29 dan E2E-30 di `e2e/tests/laporan`.

## Grafik dasbor dan laporan

- Dasbor usaha: tren harian memakai `GrafikGaris`, produk teratas `GrafikBatang`, pembagian omzet `GrafikDonat`.
- Tab Penjualan: omzet harian `GrafikKolom`, pembagian omzet `GrafikDonat`, produk paling banyak dikembalikan `GrafikBatang`, dan bagi hasil per mitra `GrafikTumpuk` (`partnerShareBars`, enam mitra dengan omzet terbesar, irisan bagian penitip dan untung toko dari server).
- Tab Setoran: tagihan terbayar dan sisa per status sebagai `GrafikTumpuk` (`paymentBars`). Semua angka dari server, aplikasi hanya memformat.
- Uji: `features/laporan/grafik.test.ts`, `lib/domain/grafik-bentuk.test.ts`, `ui/GrafikGaris.test.ts`, `ui/GrafikTumpuk.test.ts`.

## Belum dikerjakan

- Pemberitahuan kedaluwarsa INS-01 yang dicatat waktunya (BR-CNT-11). Dasbor hanya menampilkan saran.
- INS-04, INS-05, INS-07, INS-09, INS-10, INS-13, INS-14, INS-15, INS-17.
- Harga beli privat dan margin jastip harga pas (FR-RPT-08, P0). Belum ada kartu pemiliknya.
- PDF unduhan dari server. Laporan dicetak atau disimpan sebagai PDF lewat dialog cetak peramban.
- Persen laku, saringan grafik harian per mitra atau produk, dan pilihan metrik grafik.
