<script lang="ts">
  import { DEMO_ACCOUNTS, type DemoRole } from '#lib/features/akun/demo.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import Ilustrasi from '#lib/ui/Ilustrasi.svelte';

  const CHOICES: { role: DemoRole; icon: IconName }[] = [
    { role: 'toko', icon: 'toko' },
    { role: 'penitip', icon: 'akun' },
    { role: 'jastiper', icon: 'tas' },
  ];
</script>

<section id="akun-contoh" aria-labelledby="judul-cta" class="wadah pb-[clamp(43px,7vw,72px)]">
  <div
    class="flex flex-wrap items-center gap-8 rounded-panel bg-karbon p-[clamp(24px,5vw,40px)] text-putih"
  >
    <div class="min-w-0 flex-[1_1_380px]">
      <h2 id="judul-cta" class="text-judul-bagian font-extrabold">Coba tanpa mendaftar</h2>
      <p class="mt-2.5 text-[17px] leading-[26px] text-karbon-lembut">
        Masuk ke akun contoh yang sudah berisi titipan, setoran, dan pembukuan satu bulan.
      </p>
      <div class="mt-6 flex max-w-[640px] flex-wrap gap-3">
        {#each CHOICES as choice (choice.role)}
          <a
            href="/masuk?akun={choice.role}"
            class="flex min-h-[50px] flex-auto items-center justify-center gap-2 rounded-kontrol bg-lembar px-[18px] py-3 text-center leading-5 font-bold whitespace-nowrap text-tinta no-underline hover:text-karbon"
          >
            <Ikon name={choice.icon} size={20} />{DEMO_ACCOUNTS[choice.role].label}
          </a>
        {/each}
      </div>
      <p class="mt-3.5 text-kecil text-karbon-lembut">
        Data di akun contoh bukan data asli dan diatur ulang setiap malam.
      </p>
    </div>
    <div class="max-w-[400px] flex-[1_1_300px]">
      <Ilustrasi id="IL-15" />
    </div>
  </div>
</section>
