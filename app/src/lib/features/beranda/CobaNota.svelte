<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import { CountDemo } from './demo.svelte';
  import LembarDemo from './LembarDemo.svelte';
  import SalinanDemo from './SalinanDemo.svelte';

  const STEPS = [
    'Ubah sisa roti dengan tombol tambah dan kurang.',
    'Tekan Kirim ke penitip.',
    'Setujui dari salinan penitip, lalu lihat cap jatuh di dua lembar sekaligus.',
  ];
  const demo = new CountDemo();
</script>

<section id="coba" aria-labelledby="judul-coba" class="wadah jarak-bagian">
  <div
    class="grid grid-cols-[minmax(0,1fr)] items-start gap-7 hp:grid-cols-2 desktop:grid-cols-[minmax(0,0.9fr)_minmax(0,1fr)_minmax(0,1fr)]"
  >
    <div class="hp:col-span-2 desktop:col-span-1">
      <h2 id="judul-coba" class="text-judul-bagian font-extrabold">
        Satu nota, dua lembar yang selalu sama
      </h2>
      <p class="mt-2.5 text-[17px] leading-[26px] text-tinta-redup">
        Ubah sisa roti di lembar toko, kirim, lalu setujui dari salinan penitip. Angka di dua HP
        selalu sama.
      </p>
      <ol class="mt-6 grid gap-3">
        {#each STEPS as step, index (step)}
          <li class="flex items-start gap-3">
            <span
              class="flex size-7 flex-none items-center justify-center rounded-full bg-karbon-lembut text-kecil font-extrabold text-karbon"
              >{index + 1}</span
            ><span>{step}</span>
          </li>
        {/each}
      </ol>
      <p class="mt-5 flex gap-2.5 text-kecil leading-[21px] text-tinta-redup">
        <span class="text-karbon"><Ikon name="segel" size={20} /></span>
        Kedua lembar dihitung dari data yang sama di server, jadi angkanya tidak mungkin berbeda.
      </p>
    </div>
    <LembarDemo {demo} />
    <SalinanDemo {demo} />
  </div>
</section>
