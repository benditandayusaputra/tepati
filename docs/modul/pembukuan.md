# Modul pembukuan: jurnal, persediaan, aset tetap, laporan SAK EMKM

Catatan ini menjelaskan kode di `api/internal/ledger` dan layar di `app/src/routes/app/buku`. Rujukan spesifikasi: bagian 18A, FR-AKT-01 sampai 19, BR-AKT-01 sampai 47, AK-1 sampai AK-12, EC-100 sampai EC-104.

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

Garis lurus dengan pembulatan kumulatif dan saldo menurun untuk kelipatan 12 bulan (BR-AKT-27, BR-AKT-28, AK-7, AK-8). Tenggat `LEDGER_DEPRECIATION` per zona berjalan pukul 00.30 tanggal 1 dan memposting satu jurnal per usaha untuk bulan sebelumnya. Pelepasan membukukan laba atau rugi ke 7103.

## Laporan dan harga

- Laba Rugi, Posisi Keuangan (laba tahun berjalan dan saldo laba awal tahun dihitung dari jurnal), Neraca Saldo, Buku Besar, Jurnal Umum, laba per toko (BR-AKT-45), rasio terkonfirmasi (BR-AKT-12).
- Laporan Keuangan resmi diterbitkan sebagai dokumen `FINANCIAL_STATEMENT` bernomor `LK-` lewat `document.Service.Issue` dengan konfirmasi identitas. Cek Dokumen tidak menampilkan angka (BR-AKT-35).
- Harga saran dan peringatan harga memakai vektor emas `api/testdata/golden/pricing.json` yang sama di Go dan `app/src/lib/domain/pricing.ts`. Peringatan di Ajuan hanya tampil di formulir penitip (BR-AKT-47).

## Uji

- Domain: `ledger/domain/ledger_test.go` (AK-1, AK-2, AK-3, AK-4, AK-7, AK-8, AK-9, AK-10, AK-11, AK-12, EC-101, EC-103, EC-104) dan `pricing_golden_test.go`.
- Integrasi: `ledger/usecase/ledger_integration_test.go` (AK-2 dan AK-3 lewat Hitung Sisa dan sanggahan sungguhan, BR-AKT-06, BR-AKT-07, BR-AKT-13 isolasi, BR-AKT-14, EC-101 dan EC-102, AK-7 lewat tenggat, BR-AKT-35).
- E2E: `tests/buku/e2e-13-alur-k`, `e2e-14-aset-tetap`, `e2e-15-laporan-keuangan`, `e2e-16-peringatan-harga`.

## Belum dikerjakan

- Saldo awal tanpa usulan otomatis piutang dan persediaan (BR-AKT-39), dan aktivasi dengan tanggal mundur tidak membuat ulang jurnal lama (BR-AKT-15).
- Subakun dan ganti nama akun (FR-AKT-03), pilihan RESTOCK atau DISCARD per produk.
- Selisih kiriman Surat Jalan tetap di 1304 sampai ada jurnal manual.
- Kelebihan bayar dan saldo kredit (2103, 1203), tutup selisih (7102).
- Buka kunci periode, ekspor Excel, catatan bebas butir 8, PPh final di layar (fungsi AK-10 sudah ada).
