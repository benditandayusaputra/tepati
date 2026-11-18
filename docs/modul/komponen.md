# Komponen data

Catatan ini menjelaskan komponen tampilan data di `app/src/lib/ui` dan logika murninya di `app/src/lib/domain/grafik.ts`, `tabel.ts`, `roving.ts`, dan `toast.ts`. Semua komponen tampil di halaman contoh `/__komponen` (bagian `BagianData`, `BagianGrafik`, `BagianUmpanBalik`) yang diperiksa axe oleh E2E-26. Rujukan spesifikasi: FR-RPT-02, FR-RPT-04, FR-RPT-05, NFR-12, 19.2, 29.9.

## Angka dan tabel

- `KartuKpi` (`label`, `value`, `caption`, `tone`): satu pasangan `dt` dan `dd` di dalam `<dl>` milik pemanggil. Nilai tidak pernah patah baris, 17px di HP dan `text-judul-kartu` mulai `hp:`. Nada `peringatan` dan `bahaya` hanya mewarnai keterangan.
- `Tabel` (`caption`, `columns`, `rows`, `pageSize` 10, `isSearchable`, `searchLabel`, `emptyMessage`, `initialSort`): menyimpan pencarian, urutan, dan halaman. Mengubah pencarian atau urutan kembali ke halaman 1. Isinya dipecah ke `TabelLebar` (tabel dengan tombol urut dan `aria-sort`), `TabelKartu` (daftar kartu untuk HP), dan `TabelHalaman` (Sebelumnya dan Berikutnya dengan `aria-disabled`, bukan `disabled`, agar fokus tidak hilang).
- Aturan tiga kolom: tabel dengan paling banyak tiga kolom tetap tabel di semua lebar. Tabel dengan empat kolom atau lebih menjadi kartu di bawah `tablet:`. Urut hanya tersedia di tampilan tabel; kartu mengikuti urutan terakhir.
- `sortRows` memakai `sortValues` bila ada (angka dibandingkan sebagai angka), selain itu teks sel dengan susunan `id-ID`. Urutan stabil.

## Tab, keadaan kosong, dan kerangka

- `TabPilihan` (`label`, `tabs`, `selected` yang bisa diikat, `panel`): tab ARIA dengan aktivasi otomatis. Panah kiri dan kanan berputar, Home dan End ke ujung (`rovingIndex`).
- `KeadaanKosong` (`message`, `icon`, `illustration`, `children`): pesan rata kiri dengan satu ajakan dari `children`.
- `Kerangka` (`shape` teks, kpi, grafik, atau baris; `lines`; `label`): wilayah `role="status"` dengan teks tersembunyi. Satu-satunya animasi adalah `motion-safe:animate-pulse`.

## Grafik

- `KartuGrafik` adalah kulit bersama: judul `h2` atau `h3`, tombol "Lihat sebagai tabel" yang labelnya berganti menjadi "Lihat sebagai grafik", dan keadaan kosong bila semua nilai nol.
- `GrafikKolom` (seri harian): sumbu dibulatkan ke 1, 2, atau 5 kali pangkat sepuluh dengan sekitar empat garis (`axisOf`). Nilai negatif, misalnya hari koreksi nilai sanggahan, menurunkan batas bawah (`floor`) sehingga kolomnya turun dari garis nol dengan warna `cap-merah`. Kolom digambar dalam persen (`columnsOf`) sehingga SVG mengisi lebar wadah tanpa gulir ke samping. Pemanggil memberi `tick` yang jarang untuk 30 hari. Label tanggal dipusatkan dengan flex supaya label yang lebih lebar dari kolomnya tetap berada di tengah kolom itu. Kolom tanggal di tabel diurutkan menurut urutan titik. Gambar berlabel `columnSummary`.
- `GrafikDonat` (pembagian): busur dihitung `arcsOf` dengan celah antaririsan. Keterangan memuat label, nilai, dan persen setiap irisan sesuai urutan searah jarum jam, jadi warna bukan satu-satunya penanda. Persen dibulatkan secara kumulatif (`sharePercents`) sehingga jumlahnya selalu 100. Gambar berlabel `shareSummary`. Donat dan keterangan baru berdampingan bila lebar kartu minimal `@lg` (32rem), bukan lebar layar, supaya keterangan tidak bertumpuk di kolom sempit.
- `GrafikBatang` (peringkat): daftar bernomor dengan teks lengkap; batang hanya hiasan. Titik dengan `href` menjadi tautan. Kolom nama di tabel `GrafikBatang` dan `GrafikDonat` diurutkan menurut abjad.
- Warna grafik hanya dari token `karbon`, `cap-*`, dan `karbon-lembut`. Warna `il-*` tidak dipakai.

## Toast dan dialog

- `provideToasts()` dipasang sekali di `routes/+layout.svelte` dan `Toast` dirender setelah isi halaman. Komponen lain memanggil `useToasts().show({ tone, message, action })`.
- Paling banyak tiga toast tampil (`MAX_TOASTS`). Toast tanpa aksi hilang setelah 6 detik. Toast dengan aksi tidak pernah hilang sendiri, karena aksi yang menghilang tidak terjangkau papan ketik dan pembaca layar.
- Arahkan tetikus atau fokus ke wilayah toast untuk menjeda semua pewaktu, termasuk toast yang muncul selama jeda. Jeda baru selesai bila tetikus dan fokus sama-sama sudah keluar, lalu setiap toast mendapat waktu penuh lagi (WCAG 2.2.1).
- Menutup toast saat fokus ada di dalamnya memindahkan fokus ke tombol tutup toast berikutnya, atau kembali ke elemen asal fokus bila tidak ada toast lagi (WCAG 2.4.3).
- `show` dan `dismiss` tidak melacak keadaan yang dibacanya (`untrack`), jadi aman dipanggil dari `$effect`.
- Toast tidak memakai `role="alert"`; wilayahnya `aria-live="polite"`.
- `Dialog` (`title`, `isOpen` yang bisa diikat, `placement` tengah atau bawah, `children`, `actions`) memakai elemen `<dialog>` bawaan dengan `showModal()`, jadi Escape dan jebakan fokus datang dari peramban. Penempatan `bawah` menjadi lembar bawah di HP dan dialog tengah mulai `laptop:`.

## Uji

- Logika murni: `grafik.test.ts`, `tabel.test.ts`, `roving.test.ts`, `toast.test.ts`.
- Komponen: `app/src/lib/ui/<Komponen>.test.ts` merender di server dengan `render` dari `svelte/server` dan memeriksa markah serta atribut ARIA. `toast.svelte.test.ts` memeriksa pewaktu dengan jam palsu.
- E2E-26 (`e2e/tests/komponen/e2e-26-komponen.spec.ts`) membuka grafik sebagai tabel, dialog, dan toast, lalu menjalankan axe.
