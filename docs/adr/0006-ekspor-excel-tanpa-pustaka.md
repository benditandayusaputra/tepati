# 0006. Ekspor Excel tanpa pustaka

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 18 November 2026 |
| Rujukan | FR-RPT-12, BR-RPT-05, EC-68, FR-AKT-18, BR-AKT-36 |

## Konteks

Laporan (K-50) dan Buku (K-51) harus bisa diunduh sebagai berkas `.xlsx` yang terbuka di Microsoft Excel, LibreOffice Calc, dan Google Sheets. Sel teks yang berawalan `=`, `+`, `-`, `@`, tab, atau carriage return wajib tersimpan sebagai teks berapostrof agar tidak dijalankan sebagai rumus (BR-RPT-05, EC-68, BR-AKT-36).

Pustaka spreadsheet yang umum berukuran besar, membawa fitur yang tidak kami pakai (membaca berkas, rumus, grafik), dan menambah dependensi yang harus dicatat dan dipantau. Kebutuhan Tepati jauh lebih kecil: menulis beberapa lembar berisi teks dan angka dengan sedikit gaya.

Aturan G.1 rulebook mewajibkan karya orisinal peserta yang belum pernah dipublikasikan. Proyek lomba tim sebelumnya pernah memuat penulis `.xlsx` sendiri dan repositorinya publik, jadi kodenya tidak boleh disalin ke Tepati.

## Keputusan

- Tidak ada dependensi baru. `THIRD_PARTY.md` tidak berubah.
- `app/src/lib/domain/zip.ts` ditulis baru dari PKWARE APPNOTE: arsip zip metode STORE (tanpa kompresi) dengan CRC-32 polinom `0xEDB88320`, header lokal, direktori pusat, dan rekaman akhir. Tanggal dan jam berkas tetap, sehingga isi yang sama selalu menghasilkan berkas yang sama.
- `app/src/lib/domain/xlsx.ts` ditulis baru dari ECMA-376 bagian 1 (SpreadsheetML): `[Content_Types].xml`, `_rels/.rels`, `xl/workbook.xml`, `xl/_rels/workbook.xml.rels`, `xl/styles.xml`, dan satu `xl/worksheets/sheetN.xml` per lembar. Teks ditulis sebagai `inlineStr`, angka sebagai `<v>`, dan penulis tidak pernah menulis `<f>`.
- `safeText` berjalan di dalam penulis untuk setiap sel teks, sehingga tidak ada pemanggil yang bisa melewatinya.
- Kontrak bersama K-50 dan K-51: `CellStyle` berisi dua belas gaya K-51 lalu `heading` di urutan terakhir, sehingga indeks gaya lama tidak bergeser. `frozenRows: 0` tidak menulis `<pane>`; nilai positif membekukan baris kepala.
- Unduhan di peramban lewat `app/src/lib/ui/unduh.ts` dan tombol bersama `app/src/lib/ui/TombolExcel.svelte`. `toXlsx` tidak memakai API peramban, jadi juga bisa dipanggil di server SvelteKit.

## Akibat

- Berkas lebih besar daripada zip terkompresi. Untuk ukuran laporan UMKM selisihnya kecil.
- Hanya gaya yang dibutuhkan yang tersedia. Gaya baru ditambahkan di akhir daftar agar indeks gaya lama tetap.
- Kebenaran format dijaga uji Vitest (`zip.test.ts`, `xlsx.test.ts`) dan pemeriksaan pengurai XML peramban di uji ujung ke ujung.
- Mengganti penulis ini dengan pustaka membutuhkan ADR baru.
