# 0001. Domain final dan RP ID passkey

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 16 November 2026 |
| Rujukan | BR-AUTH-10, BR-AUTH-17, EC-113, spesifikasi 26.9 |

## Konteks

Passkey terikat pada RP ID, yaitu domain antarmuka. Bila domain berganti setelah passkey dibuat, semua passkey tidak berlaku lagi dan pengguna harus masuk dengan kata sandi lalu membuat passkey baru (EC-113). Karena itu domain final ditetapkan sebelum fitur passkey dibuka untuk umum.

## Keputusan

- API membaca RP ID dari `WEBAUTHN_RP_ID` dan origin yang diterima dari `WEBAUTHN_ORIGINS`. Keduanya wajib, dan API menolak jalan bila kosong.
- Pengembangan dan uji memakai `localhost` dengan origin `http://localhost:5173` dan `http://localhost:4173`.
- Domain final untuk proyek Vercel `tepati-app` dan subdomain API di VPS diisi di tabel di bawah setelah K-02 selesai, lalu tidak diubah lagi.

| Lingkungan | Antarmuka (RP ID) | API |
|---|---|---|
| Production | `tepati-app.vercel.app` | `tepati.130-162-198-219.sslip.io` |

## Akibat

- Mengganti domain setelah tabel di atas terisi membutuhkan ADR baru dan mengikuti EC-113.
- Proxy SvelteKit dan API berada di asal yang berbeda, tetapi peramban hanya berbicara dengan asal antarmuka, sehingga RP ID cukup satu.
