<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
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

<KepalaHalaman
  title="Belanja"
  icon="struk"
  illustration="IL-11"
  tone="jastip"
  description="Pilih sesi untuk mencatat Nota Belanja."
/>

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
