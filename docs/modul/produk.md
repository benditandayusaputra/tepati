# Modul produk dan direktori toko

Catatan ini menjelaskan kode di `api/internal/product`, `api/internal/directory`, `api/internal/platform/qrcode`, serta layar `app/src/routes/app/produk`, `app/src/routes/p/[slug]/[sku]`, dan `app/src/routes/cari` (toko, penitip, jastip). Rujukan spesifikasi: FR-PRD, BR-PRD, FR-DIR, BR-DIR.

## Produk

| Aturan | Tempat |
|---|---|
| SKU otomatis dari nama, misalnya `ROT-0001` (BR-PRD-01) | `product/domain`, nomor urut per usaha di penyimpanan |
| Penanda mudah basi untuk makanan dengan umur simpan pendek (BR-PRD-05) | `domain.IsPerishable` |
| Arsip, pulihkan, dan tanda "sedang mencari toko" (FR-PRD-03, 04) | `usecase` |
| QR kemasan membuka halaman produk publik (FR-PRD-07) | `GET /products/:id/qr` memakai `platform/qrcode`, halaman `GET /public/products/:slug/:sku` |

Daftar `/app/produk` memakai pola `daftar.md`: cari nama atau SKU lewat `GET /products?q=` di server, lalu saring keadaan (`keadaan`: aktif, mencari toko, diarsipkan) dan kategori (`kategori`) di `load` (`filterProducts`, FR-PRD-05). Tabel menampilkan produk, SKU, kategori, harga jual, dan keadaan.

Foto produk diunggah sebagai berkas `PRODUCT_PHOTO` yang publik. Produk yang diarsipkan tidak bisa dipakai di ajuan atau titipan baru (`PRODUCT_ARCHIVED`).

## Halaman produk publik

- `GET /public/products/:slug/:sku` menampilkan toko di "Dijual di" hanya bila kemitraannya aktif, sakelar tampil publik menyala, dan stok produk di kemitraan itu lebih dari 0 (BR-PUB-01).
- Profil penitip publik `/u/<slug>` dan profil toko `/t/<slug>` dijelaskan di `publik.md`.

## Cari mitra

Halaman `/cari/toko`, `/cari/penitip`, dan `/cari/jastip` bisa dibuka tanpa masuk (FR-DIR-01, FR-DIR-02, FR-JST-16). Beranda punya bagian "Cari mitra di sekitar Anda" yang mengirim kata kunci ke salah satu halaman itu. `/cari` diarahkan ke `/cari/toko`, dan `/jastip` lama diarahkan ke `/cari/jastip`.

- API: `GET /public/directory/stores` (saring `q`, `radius`, `kategori`, `jenis`, `model`), `GET /public/directory/consignors` (saring `q` termasuk nama produk, `radius`, `kategori`, `halal=1`, `izin_edar=1`), dan `GET /public/jastip` (tambahan `q`, `lat`, `lng`, urutan `distance`). Ketiganya mengembalikan `location` dari `location_public` dan `photo_file_ids` (foto usaha, lalu foto produk untuk penitip, atau logo).
- Titik asal (FR-DIR-03): lokasi usaha di profil bila masuk, atau `asal=perangkat&lat&lng` dari lokasi perangkat maupun titik yang diketuk di peta. Koordinat dibulatkan ke tiga desimal sebelum masuk alamat halaman. Jarak ke penitip diberi awalan "±" (BR-DIR-01). Jastip tidak memakai lokasi usaha; titiknya lokasi publik jastiper atau titik tengah kotanya.
- Bila hasil sedikit, radius dilebarkan bertahap lewat `domain.WiderRadius`, dan radius yang dilaporkan adalah radius akhir (BR-DIR-03). `usecase.widen` dan `pageOf` dipakai bersama toko dan penitip.
- Skor kecocokan (FR-DIR-09) dihitung di `directory/domain/match.go`. Kasus wajib di spesifikasi menghasilkan 77.
- Tampilan: `features/cari`. Data API dipetakan ke satu bentuk `Listing` (`listing.ts`), lalu dipakai `KartuGaleri` (galeri berfoto, ilustrasi jenis bila belum ada foto), `DetailMitra` (popup detail), dan `PetaMitra` (Leaflet). Daftar dan peta memakai saringan yang sama dan disimpan di alamat (`tampilan=peta`, FR-DIR-11, FR-DIR-12).
- Peta: lapisan Jalan (OpenStreetMap), Terang (CARTO), dan Satelit (Esri) bisa diganti. Penanda berbentuk pin dengan ikon dan warna per jenis (toko biru, penitip magenta, jastip kuning) dan nomor yang sama dengan nomor kartu. Titik asal ditandai merah. Leaflet dimuat dinamis di peramban saja.
- Ajakan kerja sama (FR-DIR-10): tamu diarahkan ke `/masuk?ke=<tujuan>`. Tujuan toko `/app/ajuan/baru?toko=...`, penitip profil `/u/<slug>` (WhatsApp bila sudah masuk), jastip `/jastip/<kode>`. Usaha sendiri dan mitra yang sudah bermitra ditandai, tanpa ajakan baru (BR-DIR-02).

## Uji

- Domain: `TestBR_PRD_01_SKUFromName`, `TestBR_PRD_05_PerishableFoodWithShortShelfLife`, `TestFR_DIR_09_MatchScoreRequiredCase77`, `TestBR_DIR_03_WiderRadiusSteps`.
- Integrasi: `TestFR_PRD_02_AutomaticSKUAndPerishableFlag`, `TestFR_PRD_07_QRCodeOpensPublicProduct`, `TestFR_DIR_03_StoresOrderedNearestFirst`, `TestBR_DIR_03_FewResultsWidenRadius`, `TestFR_DIR_02_ConsignorsOrderedNearestFromDevice`, `TestFR_DIR_08_ConsignorTextMatchesProductName`, `TestFR_DIR_06_HalalFilterHidesUncertifiedConsignors`, `TestFR_DIR_05_StoreKindFilter`, jastip `TestFR_JST_14_NearestSortShowsDistanceFromOrigin`.
- Pembelajaran: `platform/qrcode` `TestEncoderProducesScaledPNG`.
- Layar: `features/daftar/saring.test.ts` (`FR-PRD-05`), `features/cari/search.test.ts` dan `listing.test.ts` (FR-DIR-01, 02, 03, 10, 11, BR-DIR-02 sampai 05).
- E2E: `e2e/tests/ajuan/e2e-03-alur-a.spec.ts` bagian cari toko, `e2e/tests/publik/e2e-54-cari-mitra.spec.ts` galeri, popup, peta, dan arah masuk, `e2e/tests/publik/e2e-20-alur-h.spec.ts` halaman produk dari QR.
