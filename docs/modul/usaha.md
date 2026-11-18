# Modul usaha: profil, lokasi, zona waktu, cara bayar

Catatan ini menjelaskan kode di `api/internal/org`, `api/internal/files`, layar di `app/src/routes/app/usaha`, dan komponen di `app/src/lib/features/usaha` serta `app/src/lib/features/berkas`. Rujukan spesifikasi: FR-ORG-01 sampai 10, BR-ORG-01 sampai 11, EC-29.

## Tujuan

1. Satu akun memiliki paling banyak satu usaha, dan tipenya tidak bisa diubah (BR-ORG-01).
2. Zona waktu usaha terisi dari provinsi dan menentukan batas hari semua dokumen usaha itu (FR-ORG-04, BR-ORG-08).
3. Cara bayar penitip dan jastiper aman: butuh konfirmasi identitas, masuk masa tenang 24 jam, dan pemilik selalu menerima email (BR-ORG-09).

## Lapisan

| Lapisan | Berkas | Isi |
|---|---|---|
| Domain | `org/domain/organization.go` | Slug (BR-ORG-02), lokasi publik dibulatkan ke kisi 0,0045 derajat untuk selain toko (BR-ORG-03), normalisasi profil dasar |
| Domain | `org/domain/profiles.go`, `completeness.go` | Validasi profil per tipe, meter kelengkapan, dan syarat tampil di direktori (BR-ORG-05) |
| Domain | `org/domain/payment.go` | Masa tenang, penyamaran nomor rekening `•••• 6789`, peringatan nama pemilik berbeda (BR-ORG-10) |
| Usecase | `org/usecase/*.go` | Satu metode satu transaksi. Cara bayar mencatat audit dan mengantre email di transaksi yang sama |
| Penyimpanan | `org/adapter/store` | Kueri sqlc `orgdb`. Nomor rekening disegel AES-GCM lewat `platform/secretbox` |
| HTTP | `org/adapter/http` | `/regions/...`, `/categories`, `/orgs`, `/orgs/mine/...` |
| Berkas | `files/...`, `platform/files` | Unggah `POST /files`, kodekan ulang JPEG atau PNG, SHA-256 dan sidik 64 bit (BR-SIG-08, BR-SIG-09), simpan lewat `os.Root` |

## Data wilayah

Migrasi `00005_wilayah.sql` memuat 38 provinsi dengan zona waktu dan 514 kota dan kabupaten dengan titik tengah dari dataset `cahyadsn/wilayah` (MIT). Kota harus berada di provinsi yang dipilih (`CITY_OUTSIDE_PROVINCE`).

## Antarmuka

- `/app/usaha/baru` mendaftarkan usaha. Beranda menampilkan kartu "Punya usaha?" untuk akun tanpa usaha.
- `/app/usaha` berisi kelengkapan, lokasi dari peramban, logo, foto toko, profil per tipe, profil dasar, dan sakelar direktori.
- `/app/usaha/pembayaran` untuk penitip dan jastiper. Bila API menjawab `STEP_UP_REQUIRED`, dialog konfirmasi identitas terbuka lalu aksi diulang.
- Navigasi bawah mengikuti tipe usaha lewat `roleOf` di `features/navigasi/roles.ts`. Akun tanpa usaha memakai navigasi pemesan.
- Bilah samping peran usaha tidak mengulang isi kepala aplikasi: Pemberitahuan lewat Lonceng, Pengaturan dan Profil usaha lewat menu Akun dan kartu ruang kerja. Pindai kode masuk kelompok Kelola usaha. Kelompok Buku berisi Ringkasan buku, Laporan, dan Laporan keuangan; Jurnal umum, Neraca saldo, dan halaman Buku lain dibuka dari Ringkasan buku. Penitip 17 butir, toko 16, jastiper 12.
- Gambar dikecilkan ke lebar 1280 piksel dan dikodekan ulang JPEG 0,85 di peramban sebelum diunggah, yang sekaligus membuang metadata lokasi (BR-ORG-06).

- Pilihan provinsi dan kota dipakai bersama profil dasar dan alamat kirim lewat `features/wilayah/PilihKota.svelte`.

## Jalan pintas yang diketahui

- `ActiveProductCount` menghitung produk yang tidak diarsipkan (`CountActiveProducts`), jadi penitip dengan satu produk aktif bisa tampil di direktori (BR-ORG-05).
- Kota yang sering dikunjungi jastiper belum punya isian di layar (isu I49). Menyimpan profil jastiper tidak lagi menghapusnya: nilai yang ada ikut terkirim lewat isian tersembunyi dan `jastiperBody` di `lib/server/organization-form.ts`.
- Bio jastiper boleh sampai 500 karakter, sama dengan `maxBioLength` di API (FR-ORG-07).
- Peringatan masa tenang dengan centang wajib di layar pembayar (EC-29) dibuat bersama Setoran (K-28). Modul ini menyimpan `cooling_until` yang dipakai layar itu.

## Uji

- Domain: `org/domain/*_test.go`.
- Integrasi: `org/usecase/listing_integration_test.go` (`TestBR_ORG_05_ConsignorWithActiveProductCanBeListed`) dan `org/usecase/org_integration_test.go`, termasuk `TestBR_ORG_01_*`, `TestBR_ORG_02_SlugClashGetsSuffix`, `TestFR_ORG_04_TimezoneFollowsProvince` untuk WIB, WITA, WIT, `TestBR_ORG_09_EC_29_*`, dan isolasi `TestFR_ORG_08_OtherBusinessCannotRemovePaymentMethod`.
- Web: `lib/server/forms.test.ts` (kota yang sering dikunjungi ikut tersimpan) dan `features/usaha/ProfilJastiper.test.ts` (bio 500 karakter).
- E2E: `e2e/tests/usaha/e2e-26-usaha.spec.ts`.
