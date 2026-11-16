# 0004. Pustaka PDF dan QR untuk dokumen resmi

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 16 November 2026 |
| Rujukan | FR-DOC-06, FR-DOC-07, BR-DOC-06, BR-DOC-11, EC-05 |

## Konteks

PDF resmi dibuat sekali saat dokumen berlaku, disimpan, dan hash SHA-256-nya diterbitkan di Cek Dokumen. Siapa pun yang menjatuhkan berkas yang sama harus mendapat hash yang sama, jadi PDF dibuat di server dari isi kanonik, bukan dicetak dari peramban. Server API adalah biner Go statis di citra distroless, sehingga pembuat PDF tidak boleh bergantung pada peramban tanpa kepala atau pustaka C.

## Keputusan

- PDF dibuat dengan `github.com/signintech/gopdf` (MIT, Go murni). Huruf Plus Jakarta Sans dan IBM Plex Mono ditanam sebagai TTF lewat `//go:embed` di `platform/pdf/fonts`.
- QR menuju `/cek/<kode>` dibuat dengan `rsc.io/qr` (BSD-3-Clause). Pustaka ini hanya dipakai lewat `qr.Encode` lalu `PNG()`, karena `Image()` mengembalikan gambar tanpa skala. Uji pembelajaran di `platform/pdf/pdf_test.go` mengunci perilaku itu.
- Pembungkus `platform/pdf` hanya menerima struktur `Document` berisi teks yang sudah jadi. Usecase dokumen tidak mengenal gopdf.
- PDF tidak pernah dibuat ulang. Pemicu basis data menolak perubahan `pdf_sha256` setelah terisi (BR-DOC-06).

## Akibat

- Tata letak PDF sederhana: kepala, ringkasan, pasal, tanda tangan, sidik, dan catatan BR-DOC-11 di kaki setiap halaman. Tabel rumit belum didukung.
- Perbaikan templat tampilan hanya berlaku untuk dokumen baru (EC-06).
- Mengganti pustaka membutuhkan ADR baru dan tidak mengubah PDF lama.
