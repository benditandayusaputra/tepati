<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';

  const STRENGTHS: { icon: IconName; label: string }[] = [
    { icon: 'passkey', label: 'Masuk dengan passkey' },
    { icon: 'luring', label: 'Tetap jalan tanpa sinyal' },
    { icon: 'pembukuan', label: 'Pembukuan SAK EMKM' },
  ];
</script>

<svelte:head>
  <title>Tepati: titip jual dan jastip yang disetujui dua pihak</title>
  <meta
    name="description"
    content="Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran."
  />
</svelte:head>

<header class="wadah flex flex-wrap items-center justify-between gap-4 py-6">
  <Merek />
  <nav aria-label="Utama" class="flex items-center gap-6 text-[15px] font-semibold">
    <a href="/masuk" class="text-tinta no-underline">Masuk</a>
    <Tombol href="/daftar">Daftar gratis</Tombol>
  </nav>
</header>

<main class="wadah pt-[clamp(8px,3vw,32px)] pb-[clamp(38px,6vw,64px)]">
  <h1
    class="max-w-[14ch] text-[clamp(36px,4.2vw+8px,56px)] leading-[1.08] font-extrabold tracking-[-0.02em]"
  >
    Titip apa pun, janjinya ditepati.
  </h1>
  <p class="mt-6 max-w-[60ch] text-besar font-normal text-tinta-redup">
    Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka
    disetujui dua pihak, lalu disegel supaya tidak bisa diubah diam-diam.
  </p>
  <div class="mt-8 flex flex-wrap gap-3">
    <Tombol href="/daftar">Mulai titip jual</Tombol>
    <Tombol href="/daftar" variant="garis">Buka sesi jastip</Tombol>
  </div>
  <ul class="mt-8 flex flex-wrap gap-5 text-kecil font-semibold text-tinta-redup">
    {#each STRENGTHS as strength (strength.label)}
      <li class="flex items-center gap-2">
        <span class="text-karbon"><Ikon name={strength.icon} size={20} /></span>{strength.label}
      </li>
    {/each}
  </ul>
</main>
