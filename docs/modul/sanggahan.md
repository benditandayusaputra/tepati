# Modul penolakan, sanggahan, dan koreksi

Catatan ini menjelaskan kode di `api/internal/dispute`, `api/internal/assembly`, serta layar `app/src/routes/app/sanggahan` dan `app/src/lib/features/sanggahan`. Rujukan spesifikasi: bagian 15 (FR-DSP, BR-DSP), 14.4, dan BR-STL-18 sampai 22.

## Kerangka

- Penolakan dibuat oleh modul pemilik catatan (titipan, Hitung Sisa, Setoran). Modul itu memeriksa usulan, menentukan berbatas atau nilai, lalu memanggil `dispute.Service.Open` lewat port di transaksinya sendiri.
- Mesin status murni ada di `dispute/domain/machine.go`. Setiap perpindahan pada diagram 15.4 dan perpindahan yang tidak sah diuji (BR-DSP-15).
- Giliran: `OPEN` menunggu tertanggap, `COUNTERED` menunggu penyanggah, `ESCALATED` terbuka untuk kedua pihak. Maksimal dua usulan per pihak, setelah itu `ESCALATED` (BR-DSP-04).
- Tenggat 72 jam untuk pihak yang mendapat giliran (`DISPUTE_RESPOND`). Diam atas usulan berbatas membuat usulan berlaku, diam atas usulan nilai menaikkan ke `ESCALATED` (BR-DSP-05). Eskalasi 14 hari (`DISPUTE_ESCALATION`) berakhir `CLOSED_UNRESOLVED` dan catatan asli berlaku (BR-DSP-07).
- Menerima usulan butuh konfirmasi identitas (BR-DSP-14).
- Setiap langkah tercatat di `dispute_rounds` yang hanya-tambah.

## Subjek

Akibat sanggahan diterapkan oleh modul pemilik catatan lewat antarmuka `Subject` (`Describe`, `Assess`, `Apply`, `Release`). Adaptornya ada di `internal/assembly/operations.go`.

| Subjek | Usulan | Akibat bila diterapkan | Akibat bila catatan asli berlaku |
|---|---|---|---|
| Titipan Masuk dan bukti terima | Jumlah diterima per produk | Penyesuaian stok sebesar selisih | Bukti terima Surat Jalan kembali ke jumlah Surat Jalan |
| Hitung Sisa `RETURNED_QTY_WRONG` | Jumlah dikembalikan | Alokasi pengembalian berkurang, alokasi penjualan koreksi bertambah pada batch yang sama | Alokasi yang ditahan dilepas |
| Hitung Sisa `RETURN_REASON_WRONG` | Jumlah yang harus dibayar | Alokasi penjualan koreksi bertanda kesalahan toko | Sama |
| Hitung Sisa `REMAINING_QTY_WRONG` | Sisa fisik | Sisa turun: penjualan FEFO tambahan. Sisa naik: penjualan dibalik dari yang terakhir dan stok kembali | Sama |
| Setoran nilai | Rupiah | Penitip: Setoran susulan. Toko: Setoran pengganti dan jatuh tempo diperpanjang sebanyak hari disanggah | Toko: Setoran kembali `ISSUED` dengan jatuh tempo diperpanjang |

- Sanggahan toko atas Hitung Sisa catatan penitip menahan alokasinya. Bila sudah masuk Setoran tanpa pembayaran terkonfirmasi, Setoran itu `REPLACED` oleh Setoran pengganti tanpa alokasi tersebut, atau `VOID` (BR-STL-22).
- Alokasi koreksi dan alokasi yang dilepas masuk Setoran susulan seketika untuk `ON_COUNT`, atau bila periode Setorannya sudah terbit (BR-STL-20).
- Pembayaran terkonfirmasi menutup hak membuka sanggahan baru (BR-STL-13, BR-STL-18).
- Hitung Sisa baru menutup sanggahan `REMAINING_QTY_WRONG` yang masih `OPEN` sebagai `RESOLVED_SUPERSEDED` (BR-DSP-09).

## Dokumen hasil

- Koreksi bernomor `KR-<YYYYMM>-<4 angka per toko>` disegel di rantai kemitraan (BR-DSP-10).
- Penyelesaian disegel sebagai Berita Acara Penyelesaian Sanggahan dan tampil di halaman sanggahan bersama kode segelnya.

## Antarmuka

- `/app/sanggahan` daftar, `/app/sanggahan/[id]` rincian dengan hitung mundur, riwayat putaran, tindakan sesuai giliran, dan Berita Acara.
- `FormPenolakan` dipakai di halaman Hitung Sisa dan titipan. Form hanya menawarkan alasan yang punya baris usulan koreksi (`applicableReasons` di `subjects.ts`), jadi Hitung Sisa tanpa barang dikembalikan tidak menawarkan `RETURNED_QTY_WRONG` dan `RETURN_REASON_WRONG`. Halaman Setoran punya panel Tolak Setoran untuk penitip dan Sanggah Setoran untuk toko. Hitungan yang sudah lewat jendela 48 jam tampil "Hitungan ini sudah sesuai sejak {waktu}" (BR-STL-19).
- Kotak Tugas memuat `DISPUTE_RESPOND`, `DISPUTE_WAITING`, dan `DISPUTE_ESCALATED`.
- `GET /disputes` menerima `q` (nomor sanggahan, nomor catatan, nama mitra), `mitra`, `subjek`, `status` (`ACTIVE` untuk OPEN, COUNTERED, ESCALATED; `CLOSED` untuk enam status selesai; kelompok lain `OPTION_UNKNOWN`), `from`, `to` (tanggal dibuka di zona toko), dan `cursor`. Berhalaman 25 baris, setiap baris membawa `store_timezone` (FR-DSP-08). Kelompok ada di `dispute/domain/groups.go`. Aturan bersama di `daftar.md`.

## Belum dikerjakan

- Mediasi admin (BR-DSP-12, 13) dan Hitung Bersama dari layar. Perpindahan `RESOLVED_JOINT_COUNT` sudah ada di mesin status.
- Pengingat jam 24, 48, dan 66 (BR-DSP-03). Saat ini hanya pemberitahuan saat giliran berpindah.
- Sanggahan atas pembayaran (subjek `PAYMENT`).
- PDF Berita Acara dan dokumen Koreksi. Keduanya tersimpan dan disegel, tetapi belum dicetak.

## Uji

- Domain: `TestBR_DSP_15_ValidTransitionsOfSection15_4`, `TestBR_DSP_15_InvalidTransitionsAreRejected`, `TestBR_DSP_04_TwoProposalsPerSideThenEscalated`, `TestDSP_15_3_CountRejectionBounds`, `TestDSP_15_3_ToleranceTwoUnitsOrTenPercent`.
- Integrasi: `TestE2E_05_AlurD_ReturnedCorrectionIssuesSupplementary`, `TestBR_DSP_05_SilenceOnBoundedProposalIsDeemed`, `TestBR_DSP_07_ValueSilenceEscalatesThenClosesUnresolved`, `TestBR_STL_22_StoreRejectionReplacesWeeklySettlement`, `TestBR_DSP_09_NextCountSupersedesRemainingDispute`, `TestBR_DSP_14_AcceptNeedsFreshStepUp`, `TestBR_DSP_IsolationStrangerGetsNotFound`, `TestBR_STL_21_StoreValueDisputeBlocksPaymentThenReplaces`, `TestFR_STL_11_ConsignorTermsDisputeStaysPayableAndAddsSupplementary`, `TestDSP_15_6_AcceptedShortfallKeepsReceivedStock`, `TestBR_DSP_07_UnresolvedShortfallRestoresWaybillQuantity`, `TestFR_DSP_08_ListFiltersActiveClosedAndText`, `TestSpec26_8_DisputeListAfterCursorSkipsNewer`, `TestBR_AUTHZ_02_DisputeListWithForeignPartnerIsEmpty`.
- Domain daftar: `TestFR_DSP_08_StatusGroupsCoverEveryStatusOnce`.
- E2E: `e2e-05-alur-d`, `e2e-06-alur-e`, `e2e-07-diam-eskalasi` (dua yang terakhir di proyek `chromium-jam`).
