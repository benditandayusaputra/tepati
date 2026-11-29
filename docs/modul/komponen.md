# Komponen data

Catatan ini menjelaskan komponen tampilan data di `app/src/lib/ui` dan logika murninya di `app/src/lib/domain/grafik.ts`, `tabel.ts`, `roving.ts`, dan `toast.ts`. Semua komponen tampil di halaman contoh `/__komponen` (bagian `BagianData`, `BagianGrafik`, `BagianUmpanBalik`) yang diperiksa axe oleh E2E-26. Rujukan spesifikasi: FR-RPT-02, FR-RPT-04, FR-RPT-05, NFR-12, 19.2, 29.9.

## Angka dan tabel

- `KartuKpi` (`label`, `value`, `caption`, `tone`): satu pasangan `dt` dan `dd` di dalam `<dl>` milik pemanggil. Nilai tidak pernah patah baris, 17px di HP dan `text-judul-kartu` mulai `hp:`. Nada `peringatan` dan `bahaya` hanya mewarnai keterangan.
- `Tabel` (`caption`, `columns`, `rows`, `pageSize` 10, `isSearchable`, `searchLabel`, `emptyMessage`, `initialSort`, `isSortable` bawaan benar): menyimpan pencarian, urutan, dan halaman. Mengubah pencarian atau urutan kembali ke halaman 1. Isinya dipecah ke `TabelLebar` (tabel dengan tombol urut dan `aria-sort`), `TabelKartu` (daftar kartu untuk HP), dan `TabelHalaman` (Sebelumnya dan Berikutnya dengan `aria-disabled`, bukan `disabled`, agar fokus tidak hilang).
- Foto mini: baris dengan `imageFileID` (string atau `null`) menampilkan `FotoMini` 40 piksel di kolom pertama tabel dan di samping judul kartu. `null` atau gambar yang gagal dimuat menjadi ikon `thumbnailIcon` (prop `Tabel`, bawaan `kotak`) di atas `karbon-lembut`. Gambar memakai `alt=""` karena nama baris sudah tertulis di sebelahnya. `ListView.thumbnailIcon` diteruskan oleh `IsiDaftar`. Dipakai daftar Mitra (logo atau foto pertama mitra, ikon `toko`), Produk, dan Stok (foto produk).
- Aturan tiga kolom: tabel dengan paling banyak tiga kolom tetap tabel di semua lebar. Tabel dengan empat kolom atau lebih menjadi kartu di bawah `tablet:`. Urut hanya tersedia di tampilan tabel; kartu mengikuti urutan terakhir.
- `sortRows` memakai `sortValues` bila ada (angka dibandingkan sebagai angka), selain itu teks sel dengan susunan `id-ID`. Urutan stabil.
- `pageOf<T>(rows, page, size)` generik dan mengembalikan `TablePage<T>` (bawaan `TableRow`), jadi daftar lain boleh memakainya untuk halaman lokal.
- `TableRow.href`: sel kolom pertama menjadi tautan setinggi 44 piksel, dan judul kartu di HP menjadi tautan yang direntangkan (`after:inset-0`) sehingga seluruh kartu bisa diketuk dengan nama tautan tetap judulnya.
- `TableRow.tones` (`aman`, `peringatan`, `bahaya`): kelas warna dari `lib/ui/cell-tone.ts` (`CELL_TONE_CLASS`, `toneOn`). Teks sel selalu menyebut keadaannya, jadi warna bukan satu-satunya penanda.
- `isSortable={false}` membuat kepala kolom teks biasa tanpa tombol dan tanpa `aria-sort`. Dipakai daftar berhalaman di server, karena mengurutkan satu halaman menyesatkan.

## Tab, keadaan kosong, dan kerangka

- `TabPilihan` (`label`, `tabs`, `selected` yang bisa diikat, `panel`): tab ARIA dengan aktivasi otomatis. Panah kiri dan kanan berputar, Home dan End ke ujung (`rovingIndex`). Baris tab bergulir ke samping bila tidak muat (lima tab laporan toko di 390 piksel), padding menjaga garis fokus di dalam kotak gulir, dan baris tab tidak ikut tercetak.
- `KeadaanKosong` (`message`, `icon`, `illustration`, `children`): pesan rata kiri dengan satu ajakan dari `children`.
- `Kerangka` (`shape` teks, kpi, grafik, atau baris; `lines`; `label`): wilayah `role="status"` dengan teks tersembunyi. Satu-satunya animasi adalah `motion-safe:animate-pulse`.
- `BilahMuat` (di tata letak akar): bilah `role="progressbar"` setinggi 4 piksel di tepi atas selama `navigating.to` terisi. Bilah baru tumbuh setelah 120 ms, jadi pindah halaman yang cepat tidak berkedip. Bilah melambat sampai 90 persen dan hilang saat halaman baru siap. Dengan `prefers-reduced-motion`, bilah langsung penuh tanpa gerak. Diuji di E2E-26 bilah muat dengan menahan `__data.json`.

## Daftar (`app/src/lib/features/daftar`)

Pola layar daftar dijelaskan lengkap di `daftar.md`. Komponennya:

- `SaringDaftar` (`label`, `fields`, `values`, `clearHref`): formulir GET `role="search"`. Baris pertama isian cari (`maxlength` 100) dan tombol "Cari"; isian lain di `<details>` "Saringan lain" yang terbuka bila ada saringan aktif, dalam grid `auto-fit` sehingga tidak ada kolom kosong. Tanggal "Dari" dan "Sampai" saling membatasi lewat `max` dan `min`. "Hapus saringan" hanya tampil bila ada saringan. Kursor bukan isian, jadi menerapkan saringan kembali ke halaman 1.
- `IsiDaftar` (`result` janji atau nilai `ListResult`, `empty`, `isFiltered`, `clearHref`, `view`, `paging`, `content`): kerangka selama dimuat, galat dengan satu ajakan ("Hapus saringan", "Halaman pertama", atau "Coba lagi" lewat muat penuh), "Tidak ada yang cocok dengan saringan ini." dengan "Tampilkan semua", keadaan kosong per peran, lalu kartu putih berisi baris jumlah (`role="status"`) dan `Tabel`. `paging` berarti daftar berhalaman di server: tanpa urut dan tanpa halaman lokal. `content` mengganti tabel bawaan (Stok, Tugas).
- `HalamanDaftar` (`label`, `hrefs`): tombol "Halaman sebelumnya" dan tautan "Halaman berikutnya"; tidak merender apa pun bila keduanya kosong.
- `loadResult<T>(event, path)` di `lib/server/load.ts` tidak pernah melempar: 200 menjadi `{ ok: true, data, nextCursor }`, selain itu `{ ok: false, message, field }` dari galat isian pertama atau pesan amplop. Laporan boleh memakainya juga.

## Grafik

- `KartuGrafik` adalah kulit bersama: judul `h2` atau `h3`, tombol "Lihat sebagai tabel" yang labelnya berganti menjadi "Lihat sebagai grafik", dan keadaan kosong bila semua nilai nol.
- `GrafikKolom` (seri harian): sumbu dibulatkan ke 1, 2, atau 5 kali pangkat sepuluh dengan sekitar empat garis (`axisOf`). Nilai negatif, misalnya hari koreksi nilai sanggahan, menurunkan batas bawah (`floor`) sehingga kolomnya turun dari garis nol dengan warna `cap-merah`. Kolom digambar dalam persen (`columnsOf`) sehingga SVG mengisi lebar wadah tanpa gulir ke samping. Pemanggil memberi `tick` yang jarang untuk 30 hari. Label tanggal dipusatkan dengan flex supaya label yang lebih lebar dari kolomnya tetap berada di tengah kolom itu. Kolom tanggal di tabel diurutkan menurut urutan titik. Gambar berlabel `columnSummary`.
- `GrafikDonat` (pembagian): busur dihitung `arcsOf` dengan celah antaririsan. Keterangan memuat label, nilai, dan persen setiap irisan sesuai urutan searah jarum jam, jadi warna bukan satu-satunya penanda. Persen dibulatkan secara kumulatif (`sharePercents`) sehingga jumlahnya selalu 100. Gambar berlabel `shareSummary`. Donat dan keterangan baru berdampingan bila lebar kartu minimal `@lg` (32rem), bukan lebar layar, supaya keterangan tidak bertumpuk di kolom sempit.
- `GrafikBatang` (peringkat): daftar bernomor dengan teks lengkap; batang hanya hiasan. Titik dengan `href` menjadi tautan. Kolom nama di tabel `GrafikBatang` dan `GrafikDonat` diurutkan menurut abjad.
- `GrafikGaris` (tren): props sama dengan `GrafikKolom`. Garis dan area dari `lineShapeOf` (`lib/domain/grafik-bentuk.ts`) di viewBox 0 sampai 100 dengan `preserveAspectRatio="none"`, garis memakai `vector-effect="non-scaling-stroke"`, dan titik digambar sebagai elemen HTML berposisi persen agar tetap bulat. Sumbu, garis bantu, dan label tanggal dipakai bersama `GrafikKolom` lewat `BidangGrafik`.
- `GrafikTumpuk` (susunan): beberapa batang (`StackBar`) yang masing-masing berisi irisan. Lebar irisan dihitung terhadap batang terpanjang (`stackSegmentsOf`), irisan negatif tidak digambar tetapi tetap tertulis di keterangan dan tabel (`stackTable`). Gambar berlabel `stackSummary`.
- `KartuGrafik` memakai bayangan `shadow-md shadow-tinta/10` dan ikon (`icon`, bawaan `grafik`) di samping judul. Kelas warna irisan ada di `ui/warna-grafik.ts`, dipakai donat dan grafik tumpuk.
- Warna grafik hanya dari token `karbon`, `cap-*`, dan `karbon-lembut`. Warna `il-*` tidak dipakai.

## Ekspor Excel dan cetak

- `lib/domain/zip.ts`: zip tersimpan (metode 0) menurut PKWARE APPNOTE, ditulis baru untuk Tepati.
- `lib/domain/xlsx.ts`: SpreadsheetML (ECMA-376) dengan sel `inlineStr` dan `<v>`, tidak pernah `<f>`. `safeText` menjalankan BR-RPT-05 di dalam penulis untuk setiap sel teks (awalan `'` bila diawali `=`, `+`, `-`, `@`, TAB, atau CR), jadi tidak ada pemanggil yang bisa melewatinya. Gaya `heading` untuk judul blok ditambahkan paling akhir sehingga indeks gaya lain tidak bergeser. `frozenRows: 0` tidak menulis `<pane>`.
- `lib/ui/unduh.ts` (`downloadXlsx`) dan `TombolExcel` (`fileName`, `build`, `label`) mengunduh berkas di peramban.
- `lib/domain/laporan.ts`: model laporan `ReportSheet` (judul, keterangan, kalimat pembuka, angka, blok tabel dengan baris total). `tableOf` membuat kolom dan baris `Tabel` tanpa baris total, `workbookOf` membuat satu lembar Excel (judul, Ringkasan, lalu setiap blok dengan total tebal), dan `formatValue` memformat menurut jenis (`text`, `date`, `month`, `count`, `rupiah`, `bps`, `hours`). Satu model untuk layar, Excel, dan cetak.
- Cetak (FR-RPT-13): `features/laporan/LembarCetak.svelte` hanya tampil saat cetak (`hidden print:block`) dengan semua baris. Kerangka aplikasi, tab, dan kontrol memakai `print:hidden`. Pembungkus kerangka memakai `contents` agar kepala yang `sticky` tetap bekerja.

## Toast dan dialog

- `provideToasts()` dipasang sekali di `routes/+layout.svelte` dan `Toast` dirender setelah isi halaman. Komponen lain memanggil `useToasts().show({ tone, message, action })`.
- Paling banyak tiga toast tampil (`MAX_TOASTS`). Toast tanpa aksi hilang setelah 6 detik. Toast dengan aksi tidak pernah hilang sendiri, karena aksi yang menghilang tidak terjangkau papan ketik dan pembaca layar.
- Arahkan tetikus atau fokus ke wilayah toast untuk menjeda semua pewaktu, termasuk toast yang muncul selama jeda. Jeda baru selesai bila tetikus dan fokus sama-sama sudah keluar, lalu setiap toast mendapat waktu penuh lagi (WCAG 2.2.1).
- Menutup toast saat fokus ada di dalamnya memindahkan fokus ke tombol tutup toast berikutnya, atau kembali ke elemen asal fokus bila tidak ada toast lagi (WCAG 2.4.3).
- `show` dan `dismiss` tidak melacak keadaan yang dibacanya (`untrack`), jadi aman dipanggil dari `$effect`.
- Toast tidak memakai `role="alert"`; wilayahnya `aria-live="polite"`.
- Setiap nada punya ikon (`berhasil`, `gagal`, `info` di `ikon.json`), bayangan `shadow-angkat`, dan masuk dengan `motion-safe:toast-masuk` sehingga diam bila `prefers-reduced-motion`.
- `ActionState.run` yang berhasil dengan `success` memanggil `announceToast`, kejadian `tepati:toast` di `document` yang didengar `Toast` lewat `toasts.listen(document)`. Jadi pesan berhasil selalu tampil sebagai toast dan tidak lagi ditulis di bawah tombol. Kode di luar komponen (tanpa konteks) juga memakai `announceToast`.
- `Dialog` (`title`, `isOpen` yang bisa diikat, `placement` tengah atau bawah, `children`, `actions`) memakai elemen `<dialog>` bawaan dengan `showModal()`, jadi Escape dan jebakan fokus datang dari peramban. Penempatan `bawah` menjadi lembar bawah di HP dan dialog tengah mulai `laptop:`.

## Konfirmasi

- `provideConfirmation()` dipasang sekali di `routes/+layout.svelte` bersama `Konfirmasi`, yang memakai `Dialog`. Komponen memanggil `useConfirmation()`.
- `ask({ title, message, confirmLabel, cancelLabel?, tone? })` mengembalikan `Promise<boolean>`. Bawaan `cancelLabel` Batal dan `tone` bahaya (tombol `tolak`); `biasa` memakai tombol utama. Escape, tombol Tutup, dan Batal menjawab `false`. Pertanyaan baru menjawab `false` untuk pertanyaan yang masih terbuka.
- `runAfterConfirm(request, task)` menjalankan tugas hanya bila disetujui. `submitAfterConfirm(request)` dipasang sebagai `onsubmit` formulir POST biasa (keluar, keluar dari semua perangkat, batalkan pengumuman tutup) dan memanggil `form.submit()` setelah disetujui.
- Aksi yang merusak selalu bertanya lewat konfirmasi: hapus alamat, passkey, foto profil, dan barang katalog; tutup sesi; batalkan barang pesanan, catatan titipan, dan pengumuman tutup; tarik ajuan, sanggahan, dan pengajuan pengakhiran; ajukan pengakhiran; arsipkan produk; nyatakan wanprestasi; keluar. Dialog yang meminta isian (alasan batal, alasan tolak) tetap memakai `Dialog` sendiri.

## Uji

- Logika murni: `grafik.test.ts`, `tabel.test.ts`, `roving.test.ts`, `toast.test.ts`, `daftar.test.ts`, `stok.test.ts`.
- `Tabel.test.ts` memeriksa tautan baris, tanda status, dan tabel tanpa urut. `features/daftar/*.test.ts` memeriksa saringan, tautan halaman, pemeta baris, dan keadaan kosong setiap peran.
- Komponen: `app/src/lib/ui/<Komponen>.test.ts` merender di server dengan `render` dari `svelte/server` dan memeriksa markah serta atribut ARIA. `toast.svelte.test.ts` memeriksa pewaktu dengan jam palsu dan pengumuman toast. `konfirmasi.svelte.test.ts` memeriksa janji konfirmasi, label bawaan, dan tugas yang hanya berjalan setelah disetujui.
- `laporan.test.ts` memeriksa urutan lembar Excel, gaya per jenis, lebar kolom, serta format durasi, rentang, dan bulan. E2E-30 mengurai setiap bagian berkas unduhan dengan `DOMParser` Chromium.
- E2E-26 (`e2e/tests/komponen/e2e-26-komponen.spec.ts`) membuka grafik sebagai tabel, dialog, dan toast, lalu menjalankan axe.
- `KepalaHalaman` (`title`, `icon`, `description`, `illustration`, `tone` umum, jual, jastip, hijau, `actions`): kepala halaman berwarna dengan ikon timbul dan ilustrasi di layar lebar, dipakai halaman daftar utama di `/app`.
- `Tombol` dengan `isBusy` menampilkan pemutar dan `aria-busy`, bukan hanya nonaktif. Halaman masuk dan daftar memakai keadaan ini selama verifikasi keamanan disiapkan.
- Semua elemen yang bisa diklik mendapat kursor penunjuk dan transisi hover dari `app.css`; tombol tanpa latar mendapat latar karbon tipis saat diarahkan.
