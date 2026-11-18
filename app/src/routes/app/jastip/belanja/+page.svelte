<script lang="ts">
  import KartuSesiSaya from '#lib/features/jastip/KartuSesiSaya.svelte';
  import { sessionCards, shoppingFirst } from '#lib/features/jastip/sesi.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TungguMuat from '#lib/ui/TungguMuat.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Belanja: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Belanja</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">Pilih sesi untuk mencatat Nota Belanja.</p>

<div class="mt-6">
  <TungguMuat data={data.page} label="Memuat sesi">
    {#snippet children({ dashboard, summary })}
      {@const models = shoppingFirst(sessionCards(dashboard.sessions, summary.sessions).berjalan)}
      {#if models.length === 0}
        <KeadaanKosong illustration="IL-11" message="Belum ada sesi yang perlu dibelanjakan.">
          <Tombol variant="garis" href="/app/jastip/sesi">Lihat sesi</Tombol>
        </KeadaanKosong>
      {:else}
        <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 desktop:grid-cols-3">
          {#each models as model (model.session.id)}<KartuSesiSaya {model} />{/each}
        </ul>
      {/if}
    {/snippet}
  </TungguMuat>
</div>
