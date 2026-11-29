# Modul dokumen: isi kanonik, tanda tangan, PDF, Cek Dokumen

Catatan ini menjelaskan kode di `api/internal/document`, `api/internal/platform/canonical`, `api/internal/platform/pdf`, dan layar di `app/src/routes/app/dokumen`, `app/src/routes/cek`. Rujukan spesifikasi: FR-DOC-01 sampai 10, BR-DOC-01 sampai 12, EC-04, EC-05, EC-06.

## Alur

1. Pihak penawar membuat penawaran. Isi disusun menjadi JSON kanonik (BR-DOC-01), `offer_hash = SHA-256(kanonik)`, nomor `<awalan>-<YYYYMM>-<5 angka>` per jenis per bulan di zona Asia/Jakarta, dan kode dokumen 16 karakter base32.
2. Tanda tangan penawar dicatat bersama segel di rantai buku dokumen itu (kemitraan, sesi, pesanan).
3. Penerima membuka `/app/dokumen/[id]`. Peramban menghitung ulang SHA-256 dari `offer_canonical` dan membandingkannya dengan `offer_hash`.
4. Penerima mencentang pernyataan, menekan Tandatangani, dan mengonfirmasi identitas bila belum dalam 10 menit (BR-DOC-05, EC-04).
5. Di transaksi yang sama: penerimaan kanonik dan hash-nya, `document_hash = SHA-256(offer_hash || acceptance_hash)`, status `EFFECTIVE`, segel, audit, lalu PDF resmi dibuat sekali, disimpan sebagai berkas privat, dan `pdf_sha256` dicatat (FR-DOC-06).
6. `/cek/<kode>` menampilkan jenis, nomor, para pihak, waktu tanda tangan, status, hash dokumen, dan hash PDF. Berkas yang dijatuhkan di-hash di peramban dan tidak diunggah. Berkas yang dicetak ulang tidak cocok (EC-05).

## Penjaga

| Aturan | Tempat |
|---|---|
| Isi penawaran, nomor, dan jenis tidak bisa diubah, penerimaan dan `pdf_sha256` hanya sekali | Pemicu `documents_freeze_offer` |
| Satu tanda tangan per bagian | Indeks unik `document_signatures_part_key`, dipetakan ke `DOCUMENT_NOT_OPEN` |
| Klausul terlarang (BR-DOC-10) | `domain.ValidateOfferContent` |
| Ringkasan 5 sampai 8 poin (FR-DOC-03) | `domain.ValidateOfferContent` |
| Pihak lain mendapat 404 | `usecase.partyDocument` |
| Segel diperiksa setiap dokumen dibuka (FR-SIG-02) | `Service.Get` memanggil `seal.Checker.VerifyEntity` |

## HTTP

`GET /documents`, `GET /documents/:id`, `POST /documents/:id/accept`, `GET /documents/:id/pdf`, `GET /public/documents/:code`, dan `GET /public/seal-keys` untuk kunci publik segel (FR-SIG-03).

`GET /documents` menerima `q` (nomor dan nama kedua pihak), `status`, dan `cursor`, berhalaman 25 baris terbaru dulu. Setiap baris membawa `other_name`: nama usaha pihak lain dilihat dari pemanggil, `""` bila pihak lain perorangan (FR-DOC-09). Aturan bersama di `daftar.md`.

## Belum dikerjakan di kartu ini

- Penawaran dari layar dibuat oleh modul ajuan (`kemitraan.md`) lewat `proposal/adapter/documents`. `POST /__test/factory/document` tetap ada untuk uji. Revisi ajuan yang tergantikan dibatalkan lewat `Service.Void`. `InTx` di penyimpanan dokumen ikut transaksi pemanggil bila sudah ada.
- Penyamaran nama pemesan perorangan di Cek Dokumen (BR-DOC-07) berlaku saat dokumen jastip ada.
- Riwayat dokumen per kemitraan (FR-DOC-09) memakai daftar dokumen per akun dengan cari dan saring status. Saring tanggal dan jenis belum ada karena dokumen per akun tidak punya satu zona usaha.

## Uji

- Domain: `document/domain/document_test.go` dan vektor emas `api/testdata/golden/canonical.json` yang juga dipakai `app/src/lib/domain/canonical.test.ts`.
- Integrasi: `document/usecase/document_integration_test.go`, termasuk `TestFR_DOC_05_TwoPartiesSignAndHashesMatch`, `TestFR_DOC_06_OfficialPDFMatchesStoredHash`, `TestBR_DOC_05_EC_04_SigningNeedsFreshStepUp`, `TestBR_DOC_03_SignedOfferAndPDFAreFrozen`, dan isolasi `TestFR_DOC_10_OnlyPartiesSeeDocument`, serta daftar `TestFR_DOC_09_ListFiltersStatusAndShowsOtherParty`, `TestSpec26_8_DocumentListAfterCursorSkipsNewer`, `TestBR_AUTHZ_02_DocumentListShowsOnlyMemberDocuments`.
- E2E: `e2e/tests/dokumen/e2e-03-tanda-tangan-cek.spec.ts` (bagian tanda tangan dan Cek Dokumen dari Alur A).
- Di halaman dokumen, bagian yang setiap barisnya berbentuk `Nama: RpX` (laporan laba rugi dan posisi keuangan) tampil sebagai tabel nama dan jumlah, baris Jumlah dan Laba ditebalkan (`features/dokumen/baris.ts`). Bagian berupa kalimat tetap menjadi paragraf.
