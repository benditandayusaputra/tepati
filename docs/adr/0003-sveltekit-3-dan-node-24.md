# 0003. SvelteKit 3 dan Node 24 lewat pnpm

| Item | Isi |
|---|---|
| Status | Diterima |
| Tanggal | 16 November 2026 |
| Rujukan | Spesifikasi 26.2, `03-ATURAN-REKAYASA.md` bagian 2 |

## Konteks

Versi stabil saat repositori dibuat adalah SvelteKit 3.2, Svelte 5.57, Vite 8, dan Tailwind CSS 4.3. SvelteKit 3 membutuhkan Node 22.17 ke atas, sedangkan Node sistem di mesin pengembang masih versi 18. typescript-eslint belum mendukung TypeScript 7, sehingga TypeScript dikunci di 6.0.

## Keputusan

- `package.json` di akar memakai `devEngines.runtime` Node 24.22.3 dengan `onFail: download`. pnpm mengunduh Node itu khusus untuk repositori ini tanpa mengganti Node sistem.
- Konfigurasi Kit ditulis di `vite.config.ts` lewat `sveltekit({...})`, karena `svelte.config.js` tidak lagi dibaca.
- Impor internal memakai subpath import `#lib/...` dengan ekstensi berkas, mengikuti pengganti `$lib` di SvelteKit 3.
- Variabel lingkungan dideklarasikan di `app/src/env.ts` dengan validasi, sehingga aplikasi menolak jalan bila rahasia kosong.
- Adaptor di repositori `@sveltejs/adapter-vercel`. Sejak situs pindah ke VPS (ADR 0001), `scripts/vps/web.Dockerfile` menukarnya dengan `@sveltejs/adapter-node` saat citra dibangun.

## Akibat

- `pnpm` 12 wajib terpasang. Perintah `pnpm exec node` memakai Node 24 dari `devEngines`.
- Contoh dan dokumentasi lama yang memakai `$lib` atau `$env/...` tidak bisa disalin langsung.
