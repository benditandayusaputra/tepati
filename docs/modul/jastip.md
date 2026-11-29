# Modul jastip: sesi, pesanan, belanja, Tagihan Akhir, pengembalian dana

Catatan ini menjelaskan kode di `api/internal/jastip` dan layar di `app/src/routes/app/jastip`, `app/src/routes/jastip/[kode]`. Rujukan spesifikasi: bagian 17, BR-JST-01 sampai 03, 07 sampai 13, 18 sampai 33, 35 sampai 38, 42 sampai 46, 50, 51, 54, 55, 60, 61, FR-JST-02, 06, 07, 09, 13 sampai 16, 23, 24, 30, 32, 33, 39, 50, 51, kasus J1 sampai J7, EC-33, EC-34, EC-50, EC-51, EC-55, AK-5, AK-6.

## Alur

1. Jastiper membuat sesi (draf), mengisi katalog, lalu menandatangani **Syarat Sesi** dengan konfirmasi identitas. Syarat Sesi terbit sebagai dokumen `JASTIP_SESSION_TERMS` (`SSJ-...`) lewat `document.Service.Issue`.
2. Pemesan membuka `/jastip/<kode>`, mengisi jumlah dan batas harga, menekan **Hitung perkiraan** (`POST /jastip/quote`, rumus hanya di Go), lalu menandatangani Perjanjian Pesanan. Pesanan langsung `AGREED`, atau `ACTIVE` bila bayar saat terima.
3. Pemesan **Bayar** sebesar kewajiban saat itu (BR-JST-28). Jastiper **Uang diterima**. Pembayaran awal penuh mengubah pesanan menjadi `ACTIVE`.
4. Jastiper mencatat belanja per baris: terbeli dengan total struk dan foto struk, atau tidak tersedia. Total di atas `jumlah × batas` menjadi `AWAITING_APPROVAL` dengan tenggat jendela persetujuan dan pemberitahuan mendesak. Diam berarti ditolak (BR-JST-38).
5. **Terbitkan Tagihan Akhir** `TA-<YYYYMM>-<4 angka per jastiper>` hanya bila tidak ada baris tertunda (BR-JST-43). Pemesan **Setujui tagihan** atau diam 48 jam (BR-JST-45). Saldo negatif menimbulkan kewajiban pengembalian dana 48 jam (BR-JST-32).
6. Pelunasan, **Catat kirim** (hanya setelah lunas, `BALANCE_NOT_PAID`), **Barang diterima**, ulasan dan balasan.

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
| `JASTIP_SESSION_CLOSE` | sesi | Pada batas pesan, `OPEN` menjadi `CLOSED`. Tidak berbuat apa pun bila batas sudah diperpanjang |
| `JASTIP_SESSION_SHOP` | sesi | Pada mulai belanja, `OPEN` atau `CLOSED` menjadi `SHOPPING` |
| `JASTIP_SESSION_DELIVER` | sesi | Pada selesai belanja, sesi menjadi `DELIVERING`, lalu dicek apakah sudah selesai |
| `JASTIP_SETTLE_FIRST`, `JASTIP_SETTLE_SECOND` | pesanan | Hari ke-2 dan ke-5 setelah Tagihan Akhir disetujui, pemesan yang belum melunasi diingatkan (BR-JST-51) |

## Jurnal jastiper

Port `Journal` diteruskan ke modul pembukuan: pembayaran pemesan kas / 2104, pengembalian 2104 / kas, Nota Belanja 1202 / kas (1306 untuk harga pas), ongkir `ACTUAL_CAPPED` 1202 / kas (lainnya 6109), barang diterima 2104 / 1202, 4104, 4106. Hasilnya AK-5: saldo 2104 dan 1202 nol dan pendapatan hanya upah. Dua peristiwa baru: `JASTIP_ORDER_DEFAULTED` (wanprestasi, 1306 / 1202 untuk barang terbeli lalu 2104 / 4104 dan 7101 untuk upah dan kompensasi yang ditahan, AK-6) dan `JASTIP_LATE_CANCELLED` (batal karena terlambat, barang tetap pada jastiper, 1306 / 1202). Untuk harga pas barang sudah di 1306 sejak Nota Belanja, jadi tidak dipindah lagi. Ongkir `ACTUAL_CAPPED` yang sudah di 1202 tetap di sana sampai alur resi kurir ada.

## Ringkasan beranda jastiper dan pemesan

Dua endpoint baca untuk beranda (19.2), di `usecase/summary.go` dan `adapter/http/summary.go`. Jendela 30 hari lokal, batas hari dan isian harian dari `report/domain` (`Window`, `Period.Bounds`, `FillDays`), sehingga aturan hari hanya punya satu pelaksana.

- `GET /jastip/summary` (pemilik usaha JASTIPER): tingkat, batas dan dana titipan (angka yang sama dengan meter `/jastip/dashboard`), jumlah pesanan dan nilai per hari, uang diterima (pembayaran dikurangi pengembalian `CONFIRMED`), upah dari pesanan `COMPLETED`, sesi berjalan dengan pesanan, unit dipesan dan unit terbeli, wajib dikembalikan, dan saran INS-11 serta INS-12. Saat jastiper dibekukan, tidak ada sesi yang dianggap buka, jadi INS-11 tidak muncul. Bukan jastiper: 404 bila tidak punya usaha, 409 `JASTIPER_ONLY` bila punya usaha jenis lain.
- `GET /jastip/buyer-summary` (pengguna mana pun): belanja 30 hari, dana yang masih ditahan per jastiper (predikat sama dengan `HeldFunds`, jadi totalnya cocok dengan meter jastiper), dan pesanan berjalan. Jendela 30 hari memakai zona `Asia/Jakarta` karena pemesan tidak punya zona usaha.
- Wajib dikembalikan dihitung dari `obligationsOf` per pesanan (N+1 sengaja, N kecil): pesanan dengan `refund_due_at` ditambah pesanan `EXPIRED` atau `CANCELLED` yang masih memegang uang pemesan. Setiap pembatalan lewat layar mengisi `refund_due_at`; baris lama tanpa tanggal ikut dihitung tetapi tidak mengisi `next_due_at` dan tidak memicu INS-12.
- Isolasi: kueri jastiper dibatasi `jastiper_org_id` milik pemanggil, kueri pemesan dibatasi `buyer_user_id` pemanggil.

## Laporan jastip dan pengeluaran pemesan

Dua endpoint laporan per rentang di `usecase/report.go` dan `adapter/http/report.go`. Rentang dari `report/domain.RangeRequest` (lihat `laporan.md`).

- `GET /jastip/report` (FR-RPT-07): per sesi, pesanan yang disepakati pada rentang menurut status sekarang: berjalan (`AGREED`, `ACTIVE`, `BILLED`, `FULFILLING`), selesai, dibatalkan, kedaluwarsa, dan wanprestasi (`DEFAULTED`, `defaulted_orders`), sehingga jumlah pesanan selalu sama dengan jumlah kelimanya. `compensation_amount` menjumlah kompensasi wanprestasi yang ditahan dari pesanan yang dinyatakan wanprestasi pada rentang (`ended_at`). Nilai barang, upah, dan ongkir dari pesanan `COMPLETED` yang diterima pada rentang, jadi upah sama dengan `fee_earned` ringkasan. Pengembalian dana dari pembayaran `REFUND` `CONFIRMED`. Sesi muncul bila punya salah satu angka itu. Bukan jastiper: 404 tanpa usaha, 409 `JASTIPER_ONLY` untuk usaha lain.
- `GET /jastip/buyer-report` (FR-RPT-09): pembayaran dan pengembalian `CONFIRMED` milik pemanggil per jastiper dan per bulan (zona `Asia/Jakarta`), ditambah dana yang masih di jastiper per hari ini (predikat `BuyerHeldFunds`). Bersih sama dengan `spent` ringkasan pemesan.
- Uji: `report_integration_test.go` (`TestFR_RPT_07_SessionReportFeeMatchesSummary`, `TestBR_RPT_02_SessionReportIgnoresOtherJastiper`, `TestFR_RPT_09_BuyerReportSpentEqualsBuyerSummary`, `TestBR_RPT_01_BuyerReportShowsOnlyOwnPayments`, `TestBR_RPT_01_JastiperReportForOtherCallers`, `TestFR_RPT_07_SessionReportCountsDefaultedAndCompensation`).

## Siklus sesi

`DRAFT` menjadi `OPEN` saat Syarat Sesi ditandatangani. `Open` memeriksa ulang jadwal (draf hasil duplikat atau draf lama tidak boleh buka dengan tanggal lewat) dan menjadwalkan tiga tenggat fase serta `JASTIP_UNDECIDED`. `DELIVERING` menjadi `COMPLETED` saat semua pesanan berstatus akhir: `COMPLETED` dan `EXPIRED` selalu, `CANCELLED` dan `DEFAULTED` setelah pengembalian dananya beres, dan `FULFILLING` dengan Tagihan Akhir tanpa barang yang tidak lagi berutang ke siapa pun (Alur G). Pemeriksaan `completeIfDone` dipanggil dari `FinishShopping`, `Receive`, `afterRefund`, pembatalan, wanprestasi, dan `expireUnpaid`. Kuota penuh tidak disimpan sebagai `CLOSED`: sesi penuh tidak tampil di Cari jastip dan halaman publik menyebutnya tidak menerima pesanan (BR-JST-10).

## Ubah sesi

- `DRAFT`: ubah penuh dengan isian yang sama dengan buat sesi (`PUT /jastip/sessions/:id`), ubah dan hapus barang katalog (`PUT`, `DELETE /jastip/items/:id`).
- `OPEN` atau `CLOSED` sebelum belanja mulai: hanya deskripsi, batas pesan yang lebih lambat (paling cepat 1 jam dari sekarang, tidak melewati mulai belanja), dan kuota yang lebih besar (`POST /jastip/sessions/:id/adjust`, BR-JST-11). Melebarkan sesi `CLOSED` membukanya lagi. Jadwal belanja, upah, ongkir, dan skema bayar terkunci; perubahannya butuh Perubahan Pesanan yang belum dikerjakan.
- **Tutup pesanan sekarang** (`close`), **Duplikat sebagai draf** (`duplicate`, jadwal digeser hari utuh sampai batas pesan paling cepat 24 jam lagi, katalog ikut disalin, FR-JST-09).

## Pembatalan dan wanprestasi

| Siapa | Kapan | Kode |
|---|---|---|
| Pemesan | `AGREED` atau `ACTIVE`, belum ada barang terbeli, sebelum mulai belanja | `BUYER` |
| Pemesan | `ACTIVE`, `BILLED`, atau `FULFILLING`, belum dikirim, mulai tengah malam zona sesi hari setelah perkiraan tiba + 3 hari (BR-JST-50) | `LATE` |
| Jastiper | `AGREED` atau `ACTIVE`, belum ada barang terbeli; konfirmasi identitas bila sudah ada uang (BR-JST-55) | `JASTIPER` |
| Jastiper, batal sesi | Draf, buka, atau tutup sebelum belanja, tanpa barang terbeli atau tagihan di sesi; selalu dengan konfirmasi identitas (BR-JST-12) | `JASTIPER` per pesanan |

`POST /jastip/orders/:id/cancel` memutuskan jenisnya di server (`domain.CancelKindOf`) dan `actions.cancel_kind` di tampilan pesanan memakai fungsi yang sama. Setiap pembatalan dengan uang mengisi `refund_due_at` = sekarang + 48 jam dan menjadwalkan `JASTIP_REFUND`, jadi pengembalian yang telat ikut lewat tempo dan beku seperti tagihan. Batal karena terlambat mengembalikan semua yang dibayar dan barang tetap pada jastiper. Pemesan bisa membatalkan baris yang masih `PENDING` (`POST /jastip/lines/:id/cancel`), baris itu tidak masuk tagihan dan membebaskan kuota.

Wanprestasi (BR-JST-51, EC-50, J5): 7 hari setelah Tagihan Akhir disetujui dan pelunasan belum dibayar, jastiper boleh **Nyatakan wanprestasi**. `domain.DefaultSettlement` menahan upah dulu lalu kompensasi, sisanya dikembalikan dalam 48 jam. Pesanan `DEFAULTED` ikut meter dana titipan sampai pengembaliannya beres.

## Tolak uang

`POST /jastip/payments/:id/reject` (jastiper, FR-JST-30) dan `POST /jastip/refunds/:id/reject` (pemesan, FR-JST-32) menyimpan alasan. Pembayaran awal yang ditolak setelah tenggatnya membuat pesanan langsung `EXPIRED`; pengembalian yang ditolak setelah jatuh tempo langsung lewat tempo. Bukti bayar dan bukti pengembalian dibagi ke pemesan dan anggota usaha jastiper (`IsFileSharedWithUser`), tidak ke orang lain.

## Ulasan

Pemesan mengulas pesanan `COMPLETED` sampai 30 hari setelah diterima, dan bisa mengubahnya 7 hari setelah dikirim (BR-JST-60). Jastiper membalas sekali (FR-JST-51). Profil publik menampilkan 10 ulasan terakhir tanpa nama pemesan dan rata-rata bintang mulai 3 ulasan (BR-JST-61).

## Cari jastip

`GET /public/jastip` menerima `handover`, `deposit=1`, `min_tier` (2 atau 3), `arrive_by`, dan `sort` (`deadline`, `arrival`, `tier`); nilai yang tidak dikenal diabaikan. Sesi jastiper beku dan sesi penuh tidak tampil. Kartu memuat tingkat, sisa kuota, sisa batas dana titipan, dan rating.

## Daftar dan uang

- `GET /jastip/orders`: semua pesanan semua sesi milik jastiper, dengan jumlah pembayaran menunggu dan bagian dana titipan per pesanan (`held`, predikat sama dengan `HeldFunds`).
- `GET /jastip/money`: wajib dikembalikan (dari `refundsOwed` ringkasan), semua pembayaran dan pengembalian, dan pesanan yang memakai dana titipan.
- `GET /jastip/sessions/:id/shopping`: baris pesanan `ACTIVE` sampai `COMPLETED` per tempat dan barang beserta catatan baris (alasan Tidak tersedia, tampil di kartu baris belanja), dengan jendela Nota Belanja (`domain.ShoppingWindowOpen`, BR-JST-35).
- `GET /jastip/my-orders`: semua pesanan pemesan dalam bentuk `RunningOrder` ringkasan beranda.

## Halaman

`/app/jastip` meneruskan jastiper ke `/app/jastip/sesi` dan pengguna lain ke `/app/jastip/pesanan`. Jastiper: `/app/jastip/sesi`, `/app/jastip/sesi/baru`, `/app/jastip/sesi/[id]`, `/app/jastip/sesi/[id]/ubah`, `/app/jastip/sesi/[id]/belanja`, `/app/jastip/pesanan`, `/app/jastip/uang`. Bersama: `/app/jastip/pesanan/[id]`. Publik: `/jastip` (dengan saringan di alamat), `/jastip/[kode]`, `/j/[slug]`. Halaman Belanja digabung ke Sesi: tab Berjalan mendahulukan sesi yang sedang belanja. Halaman daftar memuat data sambil menampilkan kerangka; halaman ber-ID memuat dulu agar ID orang lain tetap 404.

## Uji

- Domain: `jastip/domain/money_test.go` (J1 sampai J7, BR-JST-19, BR-JST-51, EC-34, validasi sesi), `lifecycle_test.go` (FR-JST-06, FR-JST-09, BR-JST-11, BR-JST-35, 17.13), `ending_test.go` (17.13, BR-JST-50, 51, 55, 60, 61, FR-JST-50), `ledger/domain/jastip_test.go` (AK-5, AK-6, 18A.4 batal terlambat).
- Integrasi K-52: `session_changes_integration_test.go` (BR-JST-08, FR-JST-06, BR-JST-12, EC-55, 17.13, FR-JST-09, siklus 17.2), `ending_integration_test.go` (17.13, BR-JST-55, FR-JST-39, EC-51, BR-JST-32), `default_integration_test.go` (EC-50 dengan AK-6, BR-JST-51, FR-JST-30, FR-JST-32, FR-JST-50, BR-JST-60, FR-JST-51), `lists_integration_test.go` (FR-JST-23, 24, 33, 02, 13, BR-JST-10, 61), `isolation_integration_test.go` (BR-AUTHZ-02 untuk setiap endpoint baru dan bukti bayar).
- Integrasi ringkasan: `jastip/usecase/summary_integration_test.go` (`TestFR_DSH_19_2_JastiperSummaryMeterMatchesDashboard`, `TestBR_RPT_02_JastiperSummaryIgnoresOtherJastiper`, `TestBR_RPT_01_BuyerSummaryShowsOnlyOwnOrders`, `TestBR_RPT_01_SummaryNeedsJastiperOwner`, `TestFR_RPT_09_BuyerHeldEqualsJastiperMeterForSoleBuyer`, `TestINS_12_RefundOwedListedWithDueDate`, `TestFR_DSH_19_2_CancelledPaidOrderCountsAsRefundOwed`, `TestINS_11_FrozenJastiperGetsNoShareSuggestion`).
- Integrasi: `jastip/usecase/*_integration_test.go` (Alur F dengan jurnal AK-5, Alur G sampai beku dan dicairkan, EC-33 balapan kuota, EC-34, isolasi pesanan dan sesi).
- Integrasi publik: `TestFR_PUB_04_JastiperProfileShowsTrustLimitAndOpenSessions`, `TestFR_PUB_06_OpenSessionListDropsSessionsPastDeadline`, `TestBR_AUTHZ_02_SessionDetailIsNotFoundForOtherBusinesses`.
- E2E: `tests/jastip/e2e-17-alur-f`, `e2e-18-alur-g` (keduanya lewat menu), `e2e-19-batas-dana`, `e2e-44-kelola-sesi`, `e2e-45-batal-pemesan`, `e2e-46-wanprestasi`, `e2e-47-cari-jastip`, `tests/keamanan/e2e-24-isolasi`.

## Belum dikerjakan

- Perubahan Pesanan (FR-JST-08, BR-JST-11, EC-54): jadwal, upah, ongkir, dan skema terkunci setelah sesi dibuka.
- Lapor masalah per barang, dianggap diterima 72 jam untuk uang dan susulan 14 hari, barang dianggap diterima dan "Belum sampai", ketemuan dengan Konfirmasi Langsung dan tidak datang tiga kali, `UNRESOLVED` setelah 30 hari dan Paket Bukti.
- Rekening tujuan pengembalian diisi pemesan, laporkan dan sembunyikan ulasan, reputasi pemesan, angka reputasi lain dan urutan "reputasi", hitung ulang tingkat dan batas sesi berjalan.
- Isian sesi tanpa kolom (masa tenggang, kota asal dan tujuan, tempat, asuransi, terima otomatis, cara bayar), cari per kota dan kategori, katalog dengan foto, kategori, varian, harga pas, dan kuota barang.
- Resi ongkir di atas atau di bawah ongkir terkunci, konfirmasi identitas untuk persetujuan di atas Rp100.000, koreksi baris oleh jastiper, saringan kata terlarang, jastiper memesan di sesinya sendiri, foto barang per baris dan tanggal kedaluwarsa makanan.
- Jenis tugas jastip di Kotak Tugas dan toast "Coba lagi" untuk aksi yang gagal.
- Harga beli privat dan margin harga pas di laporan jastip (FR-RPT-08, belum ada kartu pemiliknya).
- Perjanjian Pesanan belum terbit sebagai PDF terpisah. Penandatanganan pemesan dicatat lewat konfirmasi identitas.
