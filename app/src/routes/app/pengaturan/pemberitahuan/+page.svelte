<script lang="ts">
  import PengaturanDorong from '#lib/features/dorong/PengaturanDorong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Pemberitahuan dorong: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Pemberitahuan dorong</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Atur pemberitahuan dorong untuk perangkat ini. Setiap HP atau laptop diatur sendiri.
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] items-start gap-5 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <PengaturanDorong />
  <section aria-labelledby="email-cadangan" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
    <h2 id="email-cadangan" class="text-judul-kartu font-bold">Email tetap dikirim</h2>
    <p class="text-kecil">
      Peristiwa penting seperti Setoran terbit, sanggahan, dan kata sandi diganti tetap dikirim ke
      <span class="font-semibold break-all">{data.user.email}</span>, walau pemberitahuan dorong
      mati.
    </p>
    <Tombol variant="garis" href="/app/pemberitahuan" class="self-start">
      Lihat semua pemberitahuan
    </Tombol>
  </section>
</div>
