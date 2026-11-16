# 0002. Sesi dengan token akses dan token penyegar buram

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 16 November 2026 |
| Rujukan | NFR-06, FR-AUTH-05, BR-AUTH-08, BR-AUTHZ-05 |

## Konteks

NFR-06 meminta token akses 15 menit, token penyegar yang dirotasi, pencabutan seluruh keluarga sesi bila token penyegar dipakai ulang, dan semua token di cookie HttpOnly yang dipasang server. "Keluar dari semua perangkat" dan reset kata sandi harus berlaku seketika.

## Keputusan

- Kedua token adalah 32 byte acak (base64url), bukan JWT. Basis data hanya menyimpan SHA-256 keduanya di tabel `sessions`.
- Setiap baris `sessions` adalah satu pasangan token dalam satu keluarga (`family_id`). Rotasi menandai baris lama `rotated_at` dan membuat baris baru di keluarga yang sama, sambil menyalin konfirmasi identitas.
- Token penyegar yang sudah dirotasi lalu dipakai lagi lebih dari 10 detik kemudian mencabut seluruh keluarga. Di bawah 10 detik dianggap dua permintaan bersamaan dari peramban yang sama, sehingga hanya permintaan itu yang ditolak.
- Setiap permintaan memeriksa token akses ke basis data, sehingga pencabutan langsung berlaku.
- API memasang cookie lewat `Set-Cookie`. Proxy SvelteKit menerjemahkannya menjadi cookie di asal antarmuka dengan `HttpOnly`, `SameSite=Lax`, dan `Secure` bila HTTPS.

## Akibat

- Satu kueri basis data per permintaan yang memerlukan sesi. Dapat diterima untuk p95 di bawah 150 ms (NFR-04).
- Tidak ada kunci penandatangan token yang perlu dirotasi.
- Jam bisnis yang dimajukan di uji memengaruhi umur token akses di server, sedangkan umur cookie mengikuti jam peramban. `hooks.server.ts` menyegarkan sesi sekali bila profil menjawab 401 dan token penyegar masih ada.
