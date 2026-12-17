# 0001. Domain final dan RP ID passkey

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 16 November 2026, diperbarui 17 Desember 2026 |
| Rujukan | BR-AUTH-10, BR-AUTH-17, EC-113, spesifikasi 26.9 |

## Konteks

Passkey terikat pada RP ID, yaitu domain antarmuka. Bila domain berganti setelah passkey dibuat, semua passkey tidak berlaku lagi dan pengguna harus masuk dengan kata sandi lalu membuat passkey baru (EC-113). Karena itu domain final ditetapkan sebelum fitur passkey dibuka untuk umum.

## Keputusan

- API membaca RP ID dari `WEBAUTHN_RP_ID` dan origin yang diterima dari `WEBAUTHN_ORIGINS`. Keduanya wajib, dan API menolak jalan bila kosong.
- Pengembangan dan uji memakai `localhost` dengan origin `http://localhost:5173` dan `http://localhost:4173`.
- Domain final diisi di tabel di bawah, lalu tidak diubah lagi. Antarmuka dan API berjalan di VPS sendiri di belakang Caddy. API tidak punya domain publik dan hanya dihubungi proxy SvelteKit lewat jaringan internal Docker.

| Lingkungan | Antarmuka (RP ID) | API |
|---|---|---|
| Production | `tepati.benditandayusaputra.io` | `http://tepati-api:8081` (internal) |

## Akibat

- Domain awal `tepati-app.vercel.app` diganti ke `tepati.benditandayusaputra.io` sebelum passkey dipakai pengguna nyata, sehingga EC-113 tidak berdampak. Penggantian berikutnya membutuhkan ADR baru dan mengikuti EC-113.
- Peramban hanya berbicara dengan asal antarmuka, sehingga RP ID cukup satu.
