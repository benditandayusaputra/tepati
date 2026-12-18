# Modul halaman publik dan PWA

Catatan ini menjelaskan beranda (`app/src/routes/+page.svelte` dan `app/src/lib/features/beranda`), halaman publik di `app/src/routes/(publik)`, ilustrasi di `app/src/lib/ui/ilustrasi`, serta service worker dan modul `app/src/lib/features/pwa`. Rujukan: spesifikasi bagian 21 (FR-PUB) dan 24 (FR-PWA), `05-DESAIN.md` bagian 5 sampai 7.

## Beranda

- Bagian berurutan: kepala, pembuka dengan IL-01, demo nota rangkap, masalah, cari mitra, alur bertab (titip jual tujuh langkah, jastip enam langkah), keamanan, untuk siapa, ajakan akun contoh, footer.
- Beranda tidak memanggil API (BR-PUB-04). Demo nota rangkap memakai `moneyOf` dari `$lib/domain/consignment.ts`, rumus yang sama dengan Hitung Sisa, jadi demo tidak punya rumus sendiri.
- Tab alur memakai `role="tablist"`, `aria-selected`, dan panah kiri kanan. Timeline satu kolom di HP dan zig-zag mulai 820 piksel.
- Tombol Pasang di HP di footer memakai `beforeinstallprompt`. Di Safari iOS tombol itu menampilkan petunjuk Tambahkan ke Layar Utama.
- Tautan akun contoh membuka `/masuk?akun=toko` dan sejenisnya. Halaman masuk mengisi email dan kata sandi akun contoh dari `app/src/lib/features/akun/demo.ts`.

## Ilustrasi

- Berkas `IL-01` sampai `IL-15` disalin utuh dari `docs/desain/ilustrasi` tanpa elemen `<style>`. Gerak diambil dari `animasi.css` yang diimpor sekali di beranda, dan berhenti saat pengguna memilih kurangi gerakan.
- SVG dimuat sebagai teks lewat `import.meta.glob`, diurai oleh `svg-tree.ts`, lalu dirender `Ilustrasi.svelte` dan `SimpulSvg.svelte` tanpa `{@html}`. Uji `svg-tree.test.ts` memastikan setiap berkas terurai dengan jumlah elemen yang sama.
- `IL-04` memakai `clipPath`. Id-nya diberi akhiran unik dari `$props.id()` supaya tidak bentrok bila ilustrasi tampil dua kali.

## Halaman publik

| Rute | Endpoint | Isi |
|---|---|---|
| `/t/<slug>` | `GET /public/stores/:slug` dan `/public/stores/:slug/status` | Profil toko, status buka hari ini, jam buka mingguan, kategori dan komisi (FR-PUB-02, FR-JDW-08) |
| `/u/<slug>` | `GET /public/consignors/:slug` | Profil penitip, legalitas yang dinyatakan, jumlah toko mitra, produk (FR-PUB-03) |
| `/j/<slug>` | `GET /public/jastipers/:slug` | Profil jastiper, batas dana titipan dan yang terpakai, rating mulai 3 ulasan, 10 ulasan terakhir dengan balasan, kartu sesi terbuka, tautan bagikan (FR-PUB-04, BR-JST-61) |
| `/cari/jastip` | `GET /public/jastip` | Sesi yang sedang menerima pesanan dan belum penuh, paling banyak 50, dengan saringan serah terima, DP, tingkat, tiba paling lambat, dan urutan yang tersimpan di alamat (FR-PUB-06, FR-JST-13 sampai 16) |
| `/ketentuan`, `/privasi` | Tanpa API | Ketentuan dan Kebijakan Privasi. Isinya di `app/src/lib/features/publik/naskah.ts` (FR-PUB-10) |
| `/p/<slug>/<sku>` | `GET /public/products/:slug/:sku` | Produk dan toko yang menjualnya (FR-PUB-05) |

- Profil toko dan penitip yang tidak `ACTIVE` atau tidak tampil di direktori dibalas 404 (BR-PUB-02). Halaman produk tetap terbuka lewat QR.
- Toko muncul di "Dijual di" hanya bila sakelar tampil publik menyala dan stok produk di kemitraan itu lebih dari 0 (BR-PUB-01).
- Daftar putih data publik diikuti: WhatsApp, alamat lengkap penitip, rekening, daftar mitra, dan angka penjualan tidak dikirim.

## PWA

- Manifes `app/static/manifest.webmanifest`: nama, ikon 192 dan 512 piksel serta ikon maskable, tampilan mandiri, pintasan Hitung sisa, Catat titipan, dan Pindai (FR-PWA-01).
- Service worker `app/src/service-worker/index.ts` didaftarkan otomatis oleh SvelteKit. Aset hasil build dan isi `static` disimpan saat dipasang dan dijawab dari simpanan. Halaman dan `__data.json` memakai jaringan dulu dan disimpan ke `tepati-baca` sebagai data terakhir (FR-PWA-02, FR-PWA-04).
- Permintaan selain GET, permintaan ke `/api/`, dan `/__test` tidak pernah disentuh service worker (BR-PWA-01). Halaman yang belum pernah dibuka saat luring dijawab `/luring`.
- Simpanan baca dihapus saat halaman masuk dibuka, bersama kunci Konfirmasi Langsung (BR-PWA-02).
- `PitaPwa.svelte` menampilkan tanda luring "data terakhir" dan pemberitahuan versi baru dengan tombol Muat ulang (FR-PWA-04, FR-PWA-05). Versi baru menunggu sampai pengguna menekan tombol itu.
- `AjakanPasang.svelte` muncul di aplikasi setelah satu aksi berhasil, ditandai peristiwa `tepati:aksi-selesai` dari `ActionState` dan antrean (FR-PWA-03).
- Penerima dorongan pindah dari `static/sw.js` ke service worker yang sama.

## Antrean luring

- Titipan Masuk, Hitung Sisa, dan bukti terima disimpan lewat antrean (FR-PWA-06). Saat ada sinyal, catatan langsung terkirim dan halaman berpindah ke hasilnya. Saat luring, catatan menunggu di `/app/antrean`.
- Foto yang diambil saat luring disimpan sebagai Blob di IndexedDB, diunggah sebelum catatannya dikirim, lalu id berkasnya ditambahkan ke `photo_file_ids` (`withUploadedPhotos`).
- Kode galat server ikut disimpan. Hitung Sisa yang ditolak `STOCK_CHANGED` memuat ulang lembar hitung.

## Belum dikerjakan

- Halaman Kebutuhan, panduan, FAQ, dan Daftar Barang Terlarang (FR-PUB-07, 08, 10). Tautan footer hanya menuju halaman yang sudah ada.
- Gambar pratinjau tautan per halaman dan data terstruktur (FR-PUB-11, 12). Beranda sudah punya `og:title`, `og:description`, dan `og:image`.
- "Titip beli lewat jastip" di halaman produk, karena katalog jastip belum tertaut ke produk penitip.
- Reputasi dan ulasan di profil publik.
- Lighthouse belum dijalankan otomatis di CI.

## Uji

- Unit TypeScript: `svg-tree.test.ts`, `beranda/demo.test.ts`, `offline/order.test.ts` (FR-PWA-06 foto luring).
- Integrasi: `TestFR_PUB_02_ListedStoreProfileShowsOnlyPublicFields`, `TestBR_PUB_02_UnlistedProfilesAreNotFound`, `TestFR_PUB_03_ConsignorProfileListsActiveProducts`, `TestFR_PUB_04_JastiperProfileShowsTrustLimitAndOpenSessions`, `TestFR_PUB_06_OpenSessionListDropsSessionsPastDeadline`.
- E2E: `e2e/tests/publik/e2e-20-alur-h.spec.ts`, `e2e/tests/pwa/e2e-22-luring.spec.ts`, `e2e/tests/aksesibilitas/e2e-26-halaman.spec.ts`.
