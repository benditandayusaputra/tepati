<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  const STRENGTHS: { icon: IconName; label: string }[] = [
    { icon: 'passkey', label: 'Masuk dengan passkey' },
    { icon: 'luring', label: 'Tetap jalan tanpa sinyal' },
    { icon: 'pembukuan', label: 'Pembukuan SAK EMKM' },
  ];
</script>

<section
  class="wadah grid grid-cols-[minmax(0,1fr)] items-center gap-[clamp(24px,4vw,48px)] pt-[clamp(8px,3vw,32px)] pb-[clamp(38px,6vw,64px)] laptop:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)]"
>
  <div class="min-w-0">
    <h1 class="text-[clamp(36px,4.2vw+8px,56px)] leading-[1.08] font-extrabold tracking-[-0.02em]">
      Titip apa pun, janjinya ditepati.
    </h1>
    <p class="mt-6 text-besar text-tinta-redup">
      Tepati mencatat titip jual dan jastip UMKM dari kesepakatan sampai setoran. Setiap angka
      disetujui dua pihak, lalu disegel supaya tidak bisa diubah diam-diam.
    </p>
    <div class="mt-8 flex flex-wrap gap-3">
      <Tombol href="/daftar">Mulai titip jual</Tombol>
      <Tombol href="/daftar" variant="garis">Buka sesi jastip</Tombol>
    </div>
    <a href="#akun-contoh" class="mt-3 inline-flex min-h-11 items-center font-semibold">
      Coba dulu dengan akun contoh
    </a>
    <ul class="mt-5 flex flex-wrap gap-x-5 gap-y-3 text-kecil font-semibold text-tinta-redup">
      {#each STRENGTHS as strength (strength.label)}
        <li class="flex items-center gap-2">
          <span class="text-karbon"><Ikon name={strength.icon} size={20} /></span>
          {strength.label}
        </li>
      {/each}
    </ul>
  </div>
  <div class="min-w-0">
    <Ilustrasi id="IL-01" />
  </div>
</section>
