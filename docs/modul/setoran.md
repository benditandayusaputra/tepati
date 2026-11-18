# Modul Hitung Sisa dan setoran

Catatan ini menjelaskan kode di `api/internal/count`, `api/internal/settlement`, serta layar `app/src/routes/app/hitung` dan `app/src/routes/app/setoran`. Rujukan spesifikasi: FR-CNT, BR-CNT, FR-STL, BR-STL, bagian 13, dan tabel 14.5.

## Hitung Sisa

1. Toko atau penitip menghitung sisa per produk. Terjual = stok tercatat dikurangi sisa, ditarik, dan rusak, dialokasikan ke batch secara FEFO (contoh bagian 13).
2. Hitung yang dibuat bersamaan dengan stok yang sudah berubah ditolak `STOCK_CHANGED`. Hitung tidak boleh melebihi stok (`COUNT_EXCEEDS_STOCK`). Surat Jalan yang belum diterima harus selesai dulu (BR-DRP-10, EC-10, `PENDING_DROP_FIRST`).
3. Pihak lain punya 48 jam untuk menyanggah, lewat itu dianggap sesuai (FR-CNT-08).
4. Barang kedaluwarsa karena kesalahan toko tetap dibayar (BR-CNT-15).

## Setoran

- Jadwal `ON_COUNT`: setoran terbit di transaksi Hitung Sisa lewat port `SettlementIssuer`.
- Jadwal berkala: mesin tenggat berjalan setiap jam pada menit ke-10 per zona waktu. Mingguan dan bulanan hanya ditutup pada putaran pukul 00.10 setelah periode berakhir.
- Jadwal harian (`DAILY`) untuk toko yang buka 24 jam: Kesepakatan menyimpan `settlement_cutoff_minute` (jam bulat 00.00 sampai 23.00). Periodenya 24 jam yang berakhir di jam tutup buku, dan setoran terbit pada putaran jam itu, misalnya pukul 07.10 untuk tutup buku 07.00. Basis data mewajibkan jam tutup buku hanya untuk jadwal harian (`agreements_daily_cutoff`). Periode tidak boleh tumpang tindih (`EXCLUDE` pada `tstzrange`). Batas periode mengikuti zona usaha (BR-STL-14).
- Uang per model setor dan komisi (BR-STL-04) dihitung di Go dengan vektor emas `api/testdata/golden/consignment.json` yang sama dengan pratinjau di `app/src/lib/domain/consignment.ts`.
- Pembayaran: transfer wajib bukti `PAYMENT_PROOF` dan tidak boleh melebihi sisa. Tunai dibulatkan dengan toleransi bernama. Kelebihan tunai menjadi saldo kredit untuk setoran berikutnya. Kekurangan kecil ditutup dengan penghapusan (BR-STL-06, 08, 09).
- Penitip mengonfirmasi atau menolak pembayaran (BR-STL-12). Pembayaran yang tidak ditanggapi dianggap diterima lewat mesin tenggat. Kredit tidak pernah membuat tagihan negatif (BR-STL-05).
- Jatuh tempo mengikuti hari bayar di Kesepakatan, lewat itu berstatus terlambat (FR-STL-03).

## Setoran pengganti dan susulan

- `REPLACEMENT` dibuat saat sanggahan toko menahan alokasi atau mengurangi nilai. Setoran lama `REPLACED`, atau `VOID` bila tidak ada alokasi tersisa. Pembayaran yang masih menunggu ikut pindah dan potongan kredit dikembalikan sebagai saldo.
- `SUPPLEMENTARY` dibuat untuk koreksi yang menambah hak penitip dan untuk alokasi yang dilepas setelah sanggahan selesai.
- Setoran `DISPUTED` tidak bisa dibayar. Jatuh tempo diperpanjang sebanyak hari disanggah (BR-STL-21).
- Rincian di `sanggahan.md`.

## Daftar Hitung Sisa dan Setoran

- `GET /counts` menerima `q`, `mitra`, `status`, `from`, `to`, dan `cursor` (FR-CNT-11). `GET /settlements` menerima yang sama ditambah `umur` (`OVERDUE`, `DUE_SOON`) (FR-STL-13). Keduanya berhalaman 25 baris dan setiap baris membawa `store_timezone`. Aturan bersama di `daftar.md`.
- Dengan `umur`, daftar Setoran hanya memuat Setoran terbuka, tanpa halaman, digolongkan dengan predikat dasbor `OpenSettlement.HasAge`. Status `REPLACED` atau `PAID` tidak pernah masuk golongan umur.
- Layar `/app/hitung` dan `/app/setoran` menampilkan daftar dengan saringan. Tab Hitung Sisa dan Setoran di detail mitra menampilkan 25 terbaru dengan tautan ke daftar lengkap.

## Belum dikerjakan

- Kompensasi dan biaya tambahan masih 0. Tabel `settlement_charges` dan `settlement_adjustments` sudah ada.
- Hitung Sisa tatap muka (KLG) belum ada di layar.
- Setoran berkala yang terlewat saat server mati pukul 00.10 belum disusul otomatis.

## Uji

- Domain: `TestBR_CNT_08_ExampleSection13`, `TestBR_STL_04_Table14_5`, `TestBR_STL_06_08_09_CashRoundingCases`, `TestBR_STL_05_CreditNeverMakesBillNegative`, `TestBR_STL_14_PeriodBoundariesPerZone`, `TestBR_STL_14_DailyClosesAtCutoffHour`, `TestBR_STL_14_WeeklyClosesOnlyInMidnightRun`.
- Vektor emas: `TestBR_STL_17_MoneyGoldenVectorsShared` dan `app/src/lib/domain/consignment.test.ts`.
- Integrasi: `TestFR_STL_01_AlurC_CountIssuesSettlementOnCount`, `TestBR_CNT_ConcurrentCountsSecondGetsStockChanged`, `TestBR_DRP_10_EC_10_PendingWaybillBlocksStoreCount`, `TestFR_STL_02_WeeklySettlementIssuedMondayAfterPeriod`, `TestBR_STL_14_DailySettlementIssuedAtCutoffHour`, `TestBR_STL_10_PaymentFlow`, `TestBR_STL_08_CashOverpaymentBecomesCreditForNextSettlement`, `TestBR_STL_09_ShortCashClosedWithWriteOff`, `TestBR_STL_12_ConsignorRejectsThenConfirms`, `TestBR_STL_IsolationOtherBusinessGetsNotFound`.
- Integrasi daftar: `TestFR_CNT_11_ListFiltersPartnerDateAndStatus`, `TestSpec26_8_CountListAfterCursorSkipsNewer`, `TestBR_AUTHZ_02_CountListWithForeignPartnerIsEmpty`, `TestFR_STL_13_ListFiltersByStatusAgeAndText`, `TestBR_ORG_08_SettlementListDatesUseStoreZone`, `TestSpec26_8_SettlementListPagesWithoutGapsOrRepeats`, `TestBR_AUTHZ_02_SettlementListWithForeignPartnerIsEmpty`.
