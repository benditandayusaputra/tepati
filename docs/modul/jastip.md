# Modul jastip: sesi, pesanan, belanja, Tagihan Akhir, pengembalian dana

Catatan ini menjelaskan kode di `api/internal/jastip` dan layar di `app/src/routes/app/jastip`, `app/src/routes/jastip/[kode]`. Rujukan spesifikasi: bagian 17, BR-JST-01 sampai 03, 07, 13, 18 sampai 33, 35 sampai 38, 42 sampai 46, kasus J1 sampai J7, EC-33, EC-34, AK-5, AK-6.

## Alur

1. Jastiper membuat sesi (draf), mengisi katalog, lalu menandatangani **Syarat Sesi** dengan konfirmasi identitas. Syarat Sesi terbit sebagai dokumen `JASTIP_SESSION_TERMS` (`SSJ-...`) lewat `document.Service.Issue`.
2. Pemesan membuka `/jastip/<kode>`, mengisi jumlah dan batas harga, menekan **Hitung perkiraan** (`POST /jastip/quote`, rumus hanya di Go), lalu menandatangani Perjanjian Pesanan. Pesanan langsung `AGREED`, atau `ACTIVE` bila bayar saat terima.
3. Pemesan **Bayar** sebesar kewajiban saat itu (BR-JST-28). Jastiper **Uang diterima**. Pembayaran awal penuh mengubah pesanan menjadi `ACTIVE`.
4. Jastiper mencatat belanja per baris: terbeli dengan total struk dan foto struk, atau tidak tersedia. Total di atas `jumlah × batas` menjadi `AWAITING_APPROVAL` dengan tenggat jendela persetujuan dan pemberitahuan mendesak. Diam berarti ditolak (BR-JST-38).
5. **Terbitkan Tagihan Akhir** `TA-<YYYYMM>-<4 angka per jastiper>` hanya bila tidak ada baris tertunda (BR-JST-43). Pemesan **Setujui tagihan** atau diam 48 jam (BR-JST-45). Saldo negatif menimbulkan kewajiban pengembalian dana 48 jam (BR-JST-32).
6. Pelunasan, **Catat kirim** (hanya setelah lunas, `BALANCE_NOT_PAID`), **Barang diterima**, ulasan.

## Aturan uang

`domain/money.go` adalah satu-satunya pelaksana rumus 17.7: perkiraan, paling banyak, pembayaran awal (DP dibulatkan ke atas ke ribuan), Tagihan Akhir, upah minimum hanya bila ada barang terbeli, batas harga bawaan +10% dibulatkan ke atas ke Rp1.000, wanprestasi pemesan (J5), dan selisih ongkir terkunci (J6).

## Batas dana titipan dan kuota

- Dana titipan = pembayaran pemesan `PENDING_CONFIRMATION` atau `CONFIRMED` dikurangi pengembalian `CONFIRMED`, untuk pesanan yang belum diterima dan belum final (BR-JST-01). Tingkat 1 Rp1.000.000.
- Penandatanganan pesanan mengunci baris sesi (`FOR UPDATE`), lalu memeriksa sesi masih menerima pesanan, jastiper tidak beku, kuota pesanan dan unit, paling banyak 3 pesanan berjalan per pemesan, dan batas dana titipan (BR-JST-21, BR-JST-25). Yang kalah cepat mendapat `QUOTA_FULL` (EC-33), yang melewati batas mendapat `TRUST_LIMIT_REACHED` (EC-34).

## Tenggat

| Jenis | Subjek | Akibat |
|---|---|---|
| `JASTIP_UPFRONT` | pesanan | `AGREED` tanpa pembayaran tercatat menjadi `EXPIRED` (BR-JST-30) |
| `JASTIP_APPROVAL` | baris | Persetujuan diam menjadi `DECLINED_BY_BUYER` |
| `JASTIP_BILL` | pesanan | Tagihan Akhir dianggap disetujui |
| `JASTIP_UNDECIDED` | sesi | Selesai belanja + 48 jam, baris tertunda menjadi `UNAVAILABLE`, pesanan tanpa barang terbeli mendapat Tagihan Akhir 0 dan pengembalian penuh (BR-JST-42, BR-JST-43) |
| `JASTIP_REFUND` | pesanan | Pengembalian lewat tempo, kedua pihak diberi tahu |
| `JASTIP_FREEZE` | pesanan | 24 jam kemudian semua sesi jastiper dibekukan (`jastiper_profiles.frozen_at`). Dicabut otomatis saat semua pengembalian lewat tempo dikonfirmasi (BR-JST-46) |

## Jurnal jastiper

Port `Journal` diteruskan ke modul pembukuan: pembayaran pemesan kas / 2104, pengembalian 2104 / kas, Nota Belanja 1202 / kas (1306 untuk harga pas), ongkir `ACTUAL_CAPPED` 1202 / kas (lainnya 6109), barang diterima 2104 / 1202, 4104, 4106. Hasilnya AK-5: saldo 2104 dan 1202 nol dan pendapatan hanya upah.

## Ringkasan beranda jastiper dan pemesan

Dua endpoint baca untuk beranda (19.2), di `usecase/summary.go` dan `adapter/http/summary.go`. Jendela 30 hari lokal, batas hari dan isian harian dari `report/domain` (`Window`, `Period.Bounds`, `FillDays`), sehingga aturan hari hanya punya satu pelaksana.

- `GET /jastip/summary` (pemilik usaha JASTIPER): tingkat, batas dan dana titipan (angka yang sama dengan meter `/jastip/dashboard`), jumlah pesanan dan nilai per hari, uang diterima (pembayaran dikurangi pengembalian `CONFIRMED`), upah dari pesanan `COMPLETED`, sesi berjalan dengan pesanan, unit dipesan dan unit terbeli, wajib dikembalikan, dan saran INS-11 serta INS-12. Saat jastiper dibekukan, tidak ada sesi yang dianggap buka, jadi INS-11 tidak muncul. Bukan jastiper: 404 bila tidak punya usaha, 409 `JASTIPER_ONLY` bila punya usaha jenis lain.
- `GET /jastip/buyer-summary` (pengguna mana pun): belanja 30 hari, dana yang masih ditahan per jastiper (predikat sama dengan `HeldFunds`, jadi totalnya cocok dengan meter jastiper), dan pesanan berjalan. Jendela 30 hari memakai zona `Asia/Jakarta` karena pemesan tidak punya zona usaha.
- Wajib dikembalikan dihitung dari `obligationsOf` per pesanan (N+1 sengaja, N kecil): pesanan dengan `refund_due_at` ditambah pesanan `EXPIRED` atau `CANCELLED` yang masih memegang uang pemesan. Yang terakhir belum punya tanggal jatuh tempo, jadi ikut dihitung tetapi tidak mengisi `next_due_at` dan tidak memicu INS-12.
- Isolasi: kueri jastiper dibatasi `jastiper_org_id` milik pemanggil, kueri pemesan dibatasi `buyer_user_id` pemanggil.

## Laporan jastip dan pengeluaran pemesan

Dua endpoint laporan per rentang di `usecase/report.go` dan `adapter/http/report.go`. Rentang dari `report/domain.RangeRequest` (lihat `laporan.md`).

- `GET /jastip/report` (FR-RPT-07): per sesi, pesanan yang disepakati pada rentang menurut status sekarang: berjalan (`AGREED`, `ACTIVE`, `BILLED`, `FULFILLING`), selesai, dibatalkan, kedaluwarsa, dan wanprestasi (`DEFAULTED`, `defaulted_orders`, selalu 0 sampai status itu ada), sehingga jumlah pesanan selalu sama dengan jumlah kelimanya. Nilai barang, upah, dan ongkir dari pesanan `COMPLETED` yang diterima pada rentang, jadi upah sama dengan `fee_earned` ringkasan. Pengembalian dana dari pembayaran `REFUND` `CONFIRMED`. Sesi muncul bila punya salah satu angka itu. Bukan jastiper: 404 tanpa usaha, 409 `JASTIPER_ONLY` untuk usaha lain.
- `GET /jastip/buyer-report` (FR-RPT-09): pembayaran dan pengembalian `CONFIRMED` milik pemanggil per jastiper dan per bulan (zona `Asia/Jakarta`), ditambah dana yang masih di jastiper per hari ini (predikat `BuyerHeldFunds`). Bersih sama dengan `spent` ringkasan pemesan.
- Uji: `report_integration_test.go` (`TestFR_RPT_07_SessionReportFeeMatchesSummary`, `TestBR_RPT_02_SessionReportIgnoresOtherJastiper`, `TestFR_RPT_09_BuyerReportSpentEqualsBuyerSummary`, `TestBR_RPT_01_BuyerReportShowsOnlyOwnPayments`, `TestBR_RPT_01_JastiperReportForOtherCallers`).

## Uji

- Domain: `jastip/domain/money_test.go` (J1 sampai J7, BR-JST-19, EC-34, validasi sesi), `ledger/domain/jastip_test.go` (AK-5, AK-6).
- Integrasi ringkasan: `jastip/usecase/summary_integration_test.go` (`TestFR_DSH_19_2_JastiperSummaryMeterMatchesDashboard`, `TestBR_RPT_02_JastiperSummaryIgnoresOtherJastiper`, `TestBR_RPT_01_BuyerSummaryShowsOnlyOwnOrders`, `TestBR_RPT_01_SummaryNeedsJastiperOwner`, `TestFR_RPT_09_BuyerHeldEqualsJastiperMeterForSoleBuyer`, `TestINS_12_RefundOwedListedWithDueDate`, `TestFR_DSH_19_2_CancelledPaidOrderCountsAsRefundOwed`, `TestINS_11_FrozenJastiperGetsNoShareSuggestion`).
- Integrasi: `jastip/usecase/*_integration_test.go` (Alur F dengan jurnal AK-5, Alur G sampai beku dan dicairkan, EC-33 balapan kuota, EC-34, isolasi pesanan dan sesi).
- Integrasi publik: `TestFR_PUB_04_JastiperProfileShowsTrustLimitAndOpenSessions`, `TestFR_PUB_06_OpenSessionListDropsSessionsPastDeadline`, `TestBR_AUTHZ_02_SessionDetailIsNotFoundForOtherBusinesses`.
- E2E: `tests/jastip/e2e-17-alur-f`, `e2e-18-alur-g`, `e2e-19-batas-dana`, `tests/keamanan/e2e-24-isolasi`.

## Belum dikerjakan

- Penawaran manual, barang di luar katalog, aturan ganti selain tidak tersedia, Perubahan Pesanan (BR-JST-11), pembatalan dan wanprestasi lewat layar (rumusnya ada di domain), laporan masalah barang, balasan ulasan.
- Satu metode serah terima dan satu skema bayar per sesi di layar, ketemuan tanpa Konfirmasi Langsung, penyaring Cari Jastip (daftar `/jastip` sudah ada), perhitungan ulang tingkat, batas jumlah sesi berjalan (BR-JST-09).
- Pembayaran dianggap diterima 72 jam dan pengingat (BR-JST-31), tujuan rekening pengembalian, cara bayar diambil dari daftar jastiper.
- Perjanjian Pesanan belum terbit sebagai PDF terpisah. Penandatanganan pemesan dicatat lewat konfirmasi identitas.
- Laporan jastip: kolom kompensasi wanprestasi (menunggu kolom `default_compensation` dari K-52) dan harga beli privat serta margin harga pas (FR-RPT-08, belum ada kartu pemiliknya).
