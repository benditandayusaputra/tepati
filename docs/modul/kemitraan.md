# Modul ajuan dan kemitraan

Catatan ini menjelaskan kode di `api/internal/proposal`, `api/internal/partnership`, serta layar `app/src/routes/app/ajuan` dan `app/src/routes/app/mitra`. Rujukan spesifikasi: FR-PRP, BR-PRP, FR-AGR, BR-AGR, FR-PRT, dan FR-DOC-03.

## Alur ajuan

1. Penitip memilih toko dari direktori, mencentang produk, mengisi syarat per produk (model setor atau komisi), lalu membuka pratinjau. `POST /proposals/preview` menyusun Perjanjian Kerja Sama lengkap: 19 pasal dan Ringkasan mudah yang memuat batas pemberitahuan tutup toko dan biaya antar gagal (FR-DOC-03, BR-AGR-06).
2. Tanda tangan dan kirim membuat ajuan berstatus `OPEN` dan revisi 1. Setiap revisi adalah dokumen penawaran yang ditandatangani lewat modul dokumen.
3. Hanya pihak yang ditunggu boleh menanggapi (BR-PRP-02, `NOT_YOUR_TURN`). Tanggapan: tawar (revisi baru, baris yang berubah ditandai), terima, atau tolak. Penulis revisi terakhir boleh menarik ajuan (FR-PRP-07).
4. Terima menandatangani dokumen revisi terakhir. Di transaksi yang sama: Kesepakatan dan butirnya dibuat, kemitraan menjadi aktif, dokumen revisi lama dibatalkan (`MarkVoid`), segel dan pemberitahuan dicatat.
5. Ajuan kedaluwarsa 14 hari setelah revisi terakhir lewat mesin tenggat (BR-PRP-08).

| Penjaga | Tempat |
|---|---|
| Satu ajuan terbuka per pasangan dan jenis, satu kemitraan per pasangan (BR-PRP-04, 05) | Indeks unik parsial di migrasi `00012` |
| Dua penerimaan bersamaan hanya diproses sekali (BR-PRP-11, EC-01) | Kunci baris ajuan |
| Jeda 7 hari setelah ditolak, 10 ajuan baru per hari (BR-PRP-06) | `usecase/submit.go` |
| Pesan tanpa nomor telepon atau tautan (BR-NED-02) | `domain` |
| Tanda tangan butuh akun terverifikasi dan konfirmasi identitas baru (BR-PRP-10) | `kernel.EnsureCanSign` |
| Pihak lain mendapat 404 | `usecase/read.go` |

Tambah produk ke kemitraan yang sudah berjalan memakai ajuan jenis adendum dan menaikkan versi Kesepakatan (FR-PRP-11). API sudah ada, layarnya belum.

## Kemitraan

- `GET /partnerships` dan `GET /partnerships/:id` untuk daftar dan detail dengan tab Kesepakatan, stok, catatan titipan, dan setoran.
- Hanya toko yang mengatur tampil atau tidaknya kemitraan di halaman publik (FR-PRT-03).
- Permintaan mengakhiri bisa ditarik. `BlockersOf` menampilkan langkah yang masih tersisa, misalnya stok di toko atau setoran belum lunas (FR-PRT-04).
- `partner_image_file_id` di `GET /partnerships`: logo mitra, atau foto profil mitra pertama bila belum ada logo, atau `null` (FR-PRT-01). Keduanya berkas publik (`ORG_LOGO`, `ORG_PHOTO`).
- `open_disputes` di `GET /partnerships` menghitung sanggahan aktif: `OPEN`, `COUNTERED`, dan `ESCALATED` (FR-PRT-01). Sebelumnya hanya `OPEN`.
- `GET /proposals` dan `GET /proposals/:id` menambah `is_incoming`: benar bila revisi 1 ditulis pihak lain. Arah diambil dari penulis revisi pertama, bukan `from_org_id` yang berganti setiap revisi (FR-PRP-08).
- Layar `/app/mitra` dan `/app/ajuan` menyaring di `load` (nama, status, arah). Aturan bersama di `daftar.md`.

## Belum dikerjakan

- Layar ajuan yang dimulai toko dan layar adendum produk.
- Penyelesaian akhir kemitraan setelah semua penghalang selesai.

## Uji

- Domain: `TestFR_DOC_03_BR_AGR_06_SummaryShowsCutoffAndFailedFee`, `TestFR_PRP_06_RevisionDiffMarksChangedRows`, `TestFR_AGR_02_UnitSharesPerModel`, `TestBR_NED_02_MessageRejectsContacts`.
- Integrasi: `TestE2E_03_AlurA_CounterThenAcceptCreatesPartnership`, `TestBR_PRP_11_EC_01_ConcurrentAcceptsProcessOnce`, `TestBR_PRP_04_05_OnePairOneOpenProposalAndPartnership`, `TestBR_PRP_08_ExpiresFourteenDaysAfterLastRevision`, `TestBR_PRP_IsolationOtherBusinessGetsNotFound`, `TestFR_PRP_11_AddProductCreatesAddendumAndNextVersion`, `TestFR_PRT_04_BlockersListRemainingSteps`, `TestFR_PRT_01_OpenDisputesCountEscalatedNotWithdrawn`, `TestFR_PRP_08_ListKeepsDirectionAfterRevision`.
- E2E: `e2e/tests/ajuan/e2e-03-alur-a.spec.ts`.
