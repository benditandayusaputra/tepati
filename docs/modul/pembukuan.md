# Modul pembukuan: jurnal, persediaan, aset tetap, laporan SAK EMKM

Catatan ini menjelaskan kode di `api/internal/ledger` dan layar di `app/src/routes/app/buku`. Rujukan spesifikasi: bagian 18A, FR-AKT-01 sampai 22, BR-AKT-01 sampai 47, AK-1 sampai AK-16 (AK-13 sampai AK-16 usulan), EC-100 sampai EC-112.

## Prinsip

- Pembukuan per usaha, hanya untuk pemilik (BR-AKT-13). Usaha tanpa buku aktif tidak mendapat jurnal apa pun (BR-AKT-14).
- Semua laporan dihitung dari jurnal saja (BR-AKT-32).
- Jurnal hanya-tambah. Basis data menolak jurnal tidak seimbang lewat pemicu yang ditunda sampai akhir transaksi, menolak ubah dan hapus baris, dan hanya mengizinkan kolom `confirmation` berubah (BR-AKT-06, BR-AKT-07, BR-AKT-11).
- Nomor `JU-<YYYYMM>-<5 angka per usaha>` menurut tanggal jurnal (BR-AKT-04).
- Jurnal otomatis unik per (usaha, jenis peristiwa, ID sumber) lewat indeks unik `journal_entries_auto_source_key` (BR-AKT-08).
- Peristiwa di periode yang sudah ditutup diposting di hari pertama periode terbuka dengan keterangan (BR-AKT-03, EC-100). Jurnal manual ke periode tertutup ditolak `PERIOD_LOCKED`.

## Jurnal otomatis

Modul lain hanya memanggil port `Journal` miliknya di transaksi peristiwa. `assembly/ledger.go` meneruskannya ke `ledger.Service.Record(event, id)`, lalu modul pembukuan membaca fakta dari basis data dan memposting jurnal di transaksi yang sama (BR-AKT-05).

| Peristiwa | Pemanggil | Jurnal |
|---|---|---|
| `DROP_DEPARTED` | Surat Jalan berangkat | Penitip 1304 / 1303 |
| `DROP_STOCKED` | Titipan masuk stok | Penitip 1305 / 1303 (dicatat toko) atau 1305 / 1304 (Surat Jalan) |
| `DROP_CANCELLED` | Titipan batal | Penitip 1303 / 1304 dan 1305 |
| `COUNT_RECORDED` | Hitung Sisa dicatat | AK-2 untuk penitip dan toko |
| `COUNT_CORRECTED` | Koreksi sanggahan | Jurnal selisih AK-3 |
| `PAYMENT_CONFIRMED` | Pembayaran Setoran diterima | Penitip kas / 1201, toko 2102 / kas |
| `FAILED_DELIVERY_CHARGED` | Kompensasi antar gagal berlaku | Penitip 1201 / 7101, toko 7201 / 2102 |
| `*_CONFIRMED` | Dokumen sumber dikonfirmasi pihak lawan | Status naik ke `COUNTERPARTY_CONFIRMED` |
| `JASTIP_*` | Pembayaran, Nota Belanja, ongkir, barang diterima | Jurnal jastiper AK-5 (lihat `jastip.md`) |

## Biaya persediaan

- `domain.Stock` menjalankan rata-rata tertimbang bergerak dengan pembulatan setengah ke atas, dan saldo yang habis selalu bernilai 0 (BR-AKT-22, AK-9).
- Biaya per batch di toko disimpan di `ledger_batch_costs` milik penitip, dibagi ke kolam `TRANSIT`, `STORE`, `SOLD`, `DISCARDED`, `RESTOCKED`. Perpindahan antar kolam menghasilkan baris jurnal akun kolamnya, sehingga koreksi cukup memindahkan selisih unit (AK-3).
- Barang kembali: alasan kedaluwarsa, rusak, dibuang, dan kedaluwarsa karena toko selalu `DISCARD`. Selain itu `DISCARD` untuk produk mudah basi dan `RESTOCK` untuk lainnya (BR-AKT-09).
- Barang jadi boleh minus karena titipan dicatat toko. Nilai keluar memakai biaya rata-rata terakhir atau HPP standar resep. Produksi yang menutup minus membukukan selisihnya ke 5101 (BR-AKT-20, EC-101).

## Bahan, resep, produksi

- Bahan dibeli per kemasan dan disimpan dalam satuan dasar. Opname membuat penyesuaian ke 6103 (BR-AKT-21).
- HPP standar per unit = biaya satu adonan dibagi hasil, tampil dua desimal (AK-1). Nilai setiap bahan di resep dibulatkan ke rupiah.
- Produksi menolak hasil 0 (`YIELD_ZERO`) dan bahan kurang (`MATERIAL_INSUFFICIENT`) dengan tautan ke layar bahan (EC-103, EC-104).

## Aset tetap

- Garis lurus dengan pembulatan kumulatif dan saldo menurun untuk kelipatan 12 bulan (BR-AKT-27, BR-AKT-28, AK-7, AK-8).
- Penyusutan dicatat per aset dan bulan di `depreciation_lines` (kunci `asset_id, month`). Satu rutin, `postDueDepreciation`, menagih setiap bulan sejak mulai pembukuan yang belum tercatat, satu jurnal DEPRECIATION per bulan bertanggal akhir bulan. Rutin dipanggil tenggat `LEDGER_DEPRECIATION` (00.30 tanggal 1 per zona) dan `AddAsset`, jadi aset yang ditambah belakangan tetap ditagih tepat sekali (BR-AKT-29). Bulan yang sudah punya jurnal sebelum migrasi 00022 bisa mendapat jurnal penyusutan kedua untuk aset yang dulu terlewat.
- Aset dengan tanggal perolehan sebelum mulai pembukuan ditolak `ASSET_BEFORE_START`; aset seperti itu masuk lewat saldo awal.
- Pelepasan (`paid_to` hanya `CASH` atau `BANK`) membukukan laba atau rugi ke 7103 dan ditolak `DISPOSAL_DATE_INVALID` bila tanggalnya di masa depan, sebelum perolehan, atau tidak sesudah bulan penyusutan terakhir yang diposting. Akumulasi berhenti di bulan sebelum pelepasan (BR-AKT-26, EC-105).
- `GET /ledger/assets/:id/schedule` memberi jadwal per bulan berstatus `POSTED`, `UNPOSTED`, atau `PLANNED`.

## Bagan akun dan subakun

- Tabel `ledger_accounts` menyimpan ganti nama akun bawaan (`parent_code` kosong) dan subakun `PPPP.NN` (paling banyak 99 per induk, kode dari server). Subakun mewarisi kelompok induknya. Akun bawaan tidak bisa dinonaktifkan. Subakun hanya bisa dinonaktifkan bila bersaldo 0, dan subakun nonaktif ditolak `ACCOUNT_INACTIVE` di jurnal baru (BR-AKT-01, BR-AKT-02).
- `domain.ParentCode` dipakai di saldo normal, saldo laba, laba per toko, Buku Besar (akun induk ikut menampilkan subakunnya), dan deteksi kas. Jurnal otomatis tetap ke akun bawaan.
- Endpoint: `GET` dan `POST /ledger/accounts`, `PUT /ledger/accounts/:code`, `POST /ledger/accounts/:code/deactivate` dan `/activate`.

## Tutup buku

- `GET /ledger/periods?month=` memberi daftar periksa: empat penghalang (bulan berakhir, penyusutan diposting, tidak ada stok minus, neraca saldo seimbang) dan dua peringatan (Surat Jalan dalam perjalanan, sanggahan terbuka). `ClosePeriod` memakai daftar yang sama (BR-AKT-37).
- Hanya periode tertutup terakhir yang bisa dibuka kembali (`POST /ledger/periods/:month/reopen`), oleh pemilik dengan konfirmasi identitas dan alasan 3 sampai 500 karakter. Pembukaan dicatat di `audit_logs` (`LEDGER_PERIOD_REOPENED`, metadata bulan dan alasan). Menutup lagi menghapus tanda buka kembali (BR-AKT-38).

## Riwayat bahan

`material_movements` mencatat pembelian, pemakaian produksi, dan opname di transaksi yang sama. Jurnalnya memakai ID mutasi atau ID produksi sebagai `source_id` (FR-AKT-04). Migrasi memberi satu baris `OPENING` untuk stok yang sudah ada. Riwayat (`GET /ledger/materials/:id/movements`) diurutkan menurut waktu pencatatan, bukan tanggal kejadian, sehingga saldo berjalan tidak pernah minus (FR-AKT-07, FR-AKT-10).

## PPh final

- Perkiraan dibukukan 8101 / 2105 bertanggal akhir bulan oleh tenggat tanggal 1 yang sama dengan penyusutan dan disimpan di `tax_estimates`. Catat setor (`POST /ledger/tax/payments`, NTPN 16 huruf atau angka, tanggal setelah masa berakhir dan tidak lewat hari ini) membukukan 2105 sebesar perkiraan, selisih ke 8101, dan kas sebesar yang dibayar. Jurnalnya MANUAL, sehingga tanggal di periode tertutup ditolak `PERIOD_LOCKED` (BR-AKT-41 sampai 44, AK-10, AK-16). Pembalikan setor membuka masa itu untuk setor baru.
- Bentuk `OTHER` tidak berhak (EC-110). Peringatan batas Rp4.800.000.000 di 80% dan 100% (BR-AKT-43). INS-17 tampil di Ringkasan buku.

## Laporan dan harga

- Laba Rugi, Posisi Keuangan (laba tahun berjalan dan saldo laba awal tahun dihitung dari jurnal), Neraca Saldo, Buku Besar, Jurnal Umum, laba per toko dengan komponen (BR-AKT-45, FR-AKT-15), rasio terkonfirmasi (BR-AKT-12).
- Arus kas metode langsung (`GET /ledger/cash-flow`): kas bersih tiap jurnal dibagi ke baris lawan non-kas secara proporsional dengan pembulatan kumulatif. Pindah antar kas bukan arus, jurnal saldo awal menambah kas awal (FR-AKT-22, AK-13, AK-14).
- Umur piutang dan utang FIFO per akun dan pihak (`GET /ledger/aging`), batas 30, 60, dan 90 hari. Kelebihan bayar menjadi sisa negatif di kelompok pertama (18A.8 butir 5, AK-15).
- Catatan atas Laporan Keuangan 8 butir dibangun sekali di `domain.NotesOf` untuk layar (`GET /ledger/notes`), PDF LK, dan Excel. Butir 8 dikirim lewat `POST /ledger/statements/issue` (`notes`). Jurnal saldo awal di dalam periode tampil sebagai tambahan aset tetap (FR-AKT-14).
- `GET /ledger/summary` memberi KPI Ringkasan buku, pendapatan 6 bulan, total neraca saldo, dan INS-17.
- Perubahan bentuk: `GET /ledger/entries` kini `{entries, total, page, size}` dengan `q`, `page`, `size` (20 per halaman, paling banyak 5.000 untuk ekspor). `GET /ledger/partners` kini `{partners, total}` dengan komponen laba. `GET /ledger/assets` menambah `disposed_on` dan `disposal_proceeds`.
- Ekspor Excel jurnal, buku besar, neraca saldo, laporan keuangan, umur, dan laba per toko dibangun di peramban dari JSON halaman, kecuali jurnal yang dibangun di rute server `/app/buku/jurnal/unduh` (FR-AKT-18, BR-AKT-36).
- Laporan Keuangan resmi diterbitkan sebagai dokumen `FINANCIAL_STATEMENT` bernomor `LK-` lewat `document.Service.Issue` dengan konfirmasi identitas. Cek Dokumen tidak menampilkan angka (BR-AKT-35).
- Harga saran dan peringatan harga memakai vektor emas `api/testdata/golden/pricing.json` yang sama di Go dan `app/src/lib/domain/pricing.ts`. Peringatan di Ajuan hanya tampil di formulir penitip (BR-AKT-47).

## Halaman laporan keuangan

- `/app/buku/laporan` memuat periode terpilih dan periode pembanding (`previousPeriod` di `features/buku/period.ts`): rentang yang mulai tanggal 1 dibandingkan dengan jumlah bulan yang sama tepat sebelumnya (bulan berjalan dengan bulan lalu penuh, triwulan, tahun), rentang lain dengan jumlah hari yang sama tepat sebelumnya. Pembanding dimuat dengan `loadOptional` dan hanya tampil bila periode itu punya jurnal atau aset.
- Ringkasan atas: empat KPI (pendapatan usaha, laba bersih, jumlah aset, kas dan bank akhir) dengan angka periode lalu, lalu grafik ringkasan laba rugi (`GrafikKolom`), struktur posisi keuangan (`GrafikTumpuk`), dan beban usaha terbesar (`GrafikBatang`). Grafik disembunyikan saat cetak.
- Laba Rugi, Posisi Keuangan, dan Arus Kas dirender `TabelKeuangan` dari baris `StatementLine` (`features/buku/lembar-keuangan.ts`): judul bagian, pos, subjumlah bergaris, dan jumlah akhir tebal dengan latar `karbon-lembut`, angka rata kanan `angka`, kolom periode lalu bila ada. Akun yang hanya ada di salah satu periode tetap tampil dengan nol. Semua jumlah dan subjumlah datang dari server, aplikasi tidak menjumlah uang.
- API: `GET /ledger/statements` menambah `income.total_expenses` dan `income.total_other` (`IncomeStatementOf`, uji `TestFR_AKT_14_IncomeStatementShowsExpenseAndOtherSubtotals`). Subjumlah posisi (`total_current_assets`, `total_fixed_assets`, `total_liabilities`, `total_equity`) sudah ada dan kini dipakai layar.
- Tombol Cetak laporan memanggil dialog cetak peramban. Navigasi, pemilih periode, tombol, dan grafik disembunyikan, kartu tidak terpotong antarhalaman.
- Uji aplikasi: `lembar-keuangan.test.ts`, `grafik-keuangan.test.ts`, `period.test.ts` (periode pembanding), `arus-kas.test.ts`.

## Uji

- Domain: `ledger/domain/ledger_test.go` (AK-1, AK-2, AK-3, AK-4, AK-7, AK-8, AK-9, AK-10, AK-11, AK-12, EC-101, EC-103, EC-104), `pricing_golden_test.go`, `account_test.go`, `cashflow_test.go` (AK-13, AK-14), `aging_test.go` (AK-15), `tax_test.go` (AK-10, AK-16, BR-AKT-42 sampai 44, EC-109, EC-110), `schedule_test.go`, `closing_test.go`, `notes_test.go`, `summary_test.go` (INS-17).
- Integrasi: `ledger_integration_test.go`, `reports_integration_test.go`, dan `accounts_`, `periods_`, `analysis_`, `summary_`, `tax_`, `inventory_`, `assets_`, `notes_leak_`, `isolation_integration_test.go` (isolasi semua endpoint baru dan EC-112).
- E2E: `tests/buku/e2e-13-alur-k`, `e2e-14-aset-tetap`, `e2e-15-laporan-keuangan`, `e2e-16-peringatan-harga`, `e2e-40-arus-kas-ekspor`, `e2e-41-akun-dan-tutup-buku`, `e2e-42-pajak-dan-umur`, `e2e-43-buku-toko-jastiper`, dan jalur baru di `keamanan/e2e-24-isolasi`.

## Belum dikerjakan

- Saldo awal tanpa usulan otomatis piutang dan persediaan (BR-AKT-39), dan aktivasi dengan tanggal mundur tidak membuat ulang jurnal lama (BR-AKT-15).
- Pilihan RESTOCK atau DISCARD per produk.
- Subakun tujuan bawaan untuk jurnal otomatis dan akun penerima uang bawaan (BR-AKT-01, FR-AKT-01).
- Tanda versi lebih baru di Cek Dokumen setelah periode dibuka kembali (EC-111).
- Pengingat dorong dan email setor PPh dan tutup buku, tanggal jatuh tempo yang bisa diatur, berkas bukti setor, tahun terdaftar koperasi, ganti bentuk wajib pajak, peredaran bruto sebelum mulai pembukuan (BR-AKT-44, 18A.10).
- INS-17 di dasbor beranda, tutup buku tahun (FR-AKT-20), aset sebelum mulai pembukuan lewat saldo awal, harga rata-rata per satuan dasar di riwayat bahan, kartu HPP produk di Laba per toko, PDF untuk laporan selain LK.
- Selisih kiriman Surat Jalan tetap di 1304 sampai ada jurnal manual.
- Kelebihan bayar dan saldo kredit (2103, 1203), tutup selisih (7102).
- Jurnal umum memakai paginasi kursor.
- Menu Ringkasan buku: bagian Catat tidak lagi memuat Jurnal manual (tetap dari Jurnal umum) dan Aset tetap (halamannya tetap ada). Bagian laporan berjudul "Laporan pembukuan" agar berbeda dari menu Laporan di bilah samping. Buku besar menerapkan akun dan tanggal langsung saat diubah.
