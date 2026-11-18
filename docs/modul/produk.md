# Modul produk dan direktori toko

Catatan ini menjelaskan kode di `api/internal/product`, `api/internal/directory`, `api/internal/platform/qrcode`, serta layar `app/src/routes/app/produk`, `app/src/routes/p/[slug]/[sku]`, dan `app/src/routes/cari/toko`. Rujukan spesifikasi: FR-PRD, BR-PRD, FR-DIR, BR-DIR.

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

## Direktori toko

- `GET /public/directory/stores` mengurutkan toko dari yang terdekat ke titik asal usaha penitip (FR-DIR-03). Pengunjung tanpa sesi tidak mendapat jarak dan pencarian teks (BR-DIR-04).
- Bila hasil sedikit, radius dilebarkan bertahap lewat `domain.WiderRadius` (BR-DIR-03).
- Skor kecocokan (FR-DIR-09) dihitung di `directory/domain/match.go`. Kasus wajib di spesifikasi menghasilkan 77.
- Kartu toko menampilkan tombol "Ajukan kerja sama" yang membuka `/app/ajuan/baru?toko=...`.

## Uji

- Domain: `TestBR_PRD_01_SKUFromName`, `TestBR_PRD_05_PerishableFoodWithShortShelfLife`, `TestFR_DIR_09_MatchScoreRequiredCase77`, `TestBR_DIR_03_WiderRadiusSteps`.
- Integrasi: `TestFR_PRD_02_AutomaticSKUAndPerishableFlag`, `TestFR_PRD_07_QRCodeOpensPublicProduct`, `TestFR_DIR_03_StoresOrderedNearestFirst`, `TestBR_DIR_03_FewResultsWidenRadius`.
- Pembelajaran: `platform/qrcode` `TestEncoderProducesScaledPNG`.
- Layar: `features/daftar/saring.test.ts` (`FR-PRD-05`).
- E2E: `e2e/tests/ajuan/e2e-03-alur-a.spec.ts` bagian cari toko, `e2e/tests/publik/e2e-20-alur-h.spec.ts` halaman produk dari QR.
