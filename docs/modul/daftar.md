# Daftar: cari, saring, dan halaman kursor

Catatan ini menjelaskan aturan bersama untuk daftar catatan titip jual: `api/internal/kernel/page.go`, `api/internal/platform/httpx/page.go`, `api/internal/platform/database/cursor.go`, dan pola layar di `app/src/lib/features/daftar`. Rujukan spesifikasi: 26.8, 26.10, 29.9, 29.11, BR-ORG-08, BR-AUTHZ-02.

## Dua jenis daftar

| Jenis | Daftar | Cara |
|---|---|---|
| Bertambah terus | Titipan, Hitung Sisa, Setoran, Sanggahan, Dokumen | Halaman kursor di server, 25 baris per halaman, terbaru dulu dengan `id` sebagai pemecah seri |
| Terbatas | Mitra, Produk, Stok, Ajuan, Tugas | Diambil utuh, disaring di `load` SvelteKit, diurut dan dihalamankan di peramban |

## Parameter kueri

| Parameter | Arti | Galat (422 `VALIDATION_FAILED`) |
|---|---|---|
| `q` | Teks cari, dipangkas, `ILIKE` tanpa membedakan huruf | Lebih dari 100 huruf: `q`, `TEXT_TOO_LONG` |
| `from`, `to` | Tanggal lokal `YYYY-MM-DD`, inklusif, boleh salah satu saja | Bukan tanggal: `from` atau `to`, `DATE_INVALID`. `to` sebelum `from`: `to`, `DATE_INVALID` |
| `cursor` | Nilai dari `meta.next_cursor` | Rusak: `cursor`, `CURSOR_INVALID` |
| `mitra` | ID kemitraan | Bukan UUID: diabaikan |
| `status` | Status persis, atau kelompok untuk sanggahan | Nilai tak dikenal: daftar kosong. Kelompok sanggahan tak dikenal: `status`, `OPTION_UNKNOWN` |

Tambahan per titik akhir: `umur` (`OVERDUE`, `DUE_SOON`) di `/settlements`, `subjek` di `/disputes`.

| Titik akhir | Parameter | Tanggal dari | `q` mencari |
|---|---|---|---|
| `GET /settlements` | `q mitra status umur from to cursor` | `issued_at` | nomor, nama mitra |
| `GET /drops` | `q mitra status from to cursor` | `occurred_at` | nomor, nama mitra |
| `GET /counts` | `q mitra status from to cursor` | `occurred_at` | nomor, nama mitra |
| `GET /disputes` | `q mitra subjek status from to cursor` (`status` = `ACTIVE` atau `CLOSED`) | `created_at` | nomor sanggahan, nomor catatan, nama mitra |
| `GET /documents` | `q status cursor` | tidak ada | nomor, nama kedua pihak |

## Amplop

`data` tetap berupa larik. Daftar berhalaman menambah `meta.has_more` (selalu ada) dan `meta.next_cursor` (hanya bila `has_more` benar). Pemanggil lama yang tidak mengirim parameter baru mendapat 25 baris terbaru.

Kursor: base64url tanpa padding dari `"<mikrodetik unix>_<32 hex UUID>"`. Mikrodetik sama dengan presisi `timestamptz`, jadi bolak-balik tepat. Klien memperlakukannya sebagai nilai buram.

## Tanggal menurut zona toko

Catatan kemitraan memakai zona toko (BR-ORG-08). SQL membandingkan `(waktu AT TIME ZONE s.timezone)::date` dengan tanggal yang diminta, jadi setiap baris dinilai di zona tokonya sendiri dan zona pemanggil tidak dipakai. Setiap baris daftar membawa `store_timezone` agar layar menulis jam dengan label zona.

## Umur Setoran

Dengan `umur`, daftar hanya berisi Setoran terbuka (`ISSUED`, `PARTIALLY_PAID`, `DISPUTED`), paling banyak 1000, tanpa halaman (`has_more` salah). Penggolongan memakai `reportdomain.OpenSettlement.HasAge`, yaitu predikat dasbor yang sama: lewat tempo dan tidak disanggah, atau jatuh tempo dalam 3 hari. Tidak ada aturan waktu yang ditulis dua kali.

## Isolasi

Setiap kueri dibatasi `@org_id IN (consignor_org_id, store_org_id)`, atau keanggotaan pengguna untuk dokumen. `?mitra=` milik pihak lain memberi 200 dengan `[]`. Pengguna tanpa usaha mendapat 404.

## Layar

`SaringDaftar` adalah formulir GET (saringan ada di URL, nama `dari` dan `sampai` diubah menjadi `from` dan `to` oleh `toApiQuery`). `IsiDaftar` menampilkan kerangka, keadaan kosong dengan satu ajakan, galat dengan "Hapus saringan", "Halaman pertama", atau "Coba lagi", dan tabel. Daftar berhalaman memakai tombol "Halaman sebelumnya" (kembali lewat riwayat peramban bila halaman sebelumnya dibuka dari daftar yang sama, selain itu ke halaman pertama) dan tautan "Halaman berikutnya", tanpa tombol urut. Pilihan dan tanggal di filter langsung diterapkan saat diubah, tanpa tombol Terapkan; isian cari tetap memakai tombol Cari. Halaman Hitung Sisa dan Setoran saling bertaut lewat tab `TabHitungSetoran` dan berbagi satu butir menu "Hitung sisa dan setoran".

## Uji

- Unit: `TestSpec26_8_PageOfCutsAtPageSizeAndCursorsLastItem`, `TestSpec26_10_ListFilterParsesAndValidatesQuery`, `TestSpec26_10_ListFilterReadsEncodedCursor`, `TestSpec26_10_CursorRoundTripsMicroseconds`, `TestSpec26_10_PageMetaCarriesHasMoreAndNextCursor`, `TestFR_STL_13_HasAgeUsesDashboardBuckets`, `TestFR_DSP_08_StatusGroupsCoverEveryStatusOnce`.
- Integrasi: lihat bagian Uji di `titipan.md`, `setoran.md`, `sanggahan.md`, `dokumen.md`, dan `kemitraan.md`.

## Belum dikerjakan

Urut di server dan tautan halaman sebelumnya, saring tanggal dan jenis di Dokumen, saringan "Giliran saya" di Sanggahan, escape wildcard `LIKE` pada `q`.
