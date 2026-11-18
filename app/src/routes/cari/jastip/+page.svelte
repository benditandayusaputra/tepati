<script lang="ts">
  import HalamanCari from '#lib/features/cari/HalamanCari.svelte';
  import { sessionListingOf } from '#lib/features/cari/listing.ts';
  import SaringanJastip from '#lib/features/cari/SaringanJastip.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  let listings = $derived(
    data.sessions.map((session) =>
      sessionListingOf(session, { isSignedIn: data.isSignedIn, categoryNames: {} }),
    ),
  );
</script>

<svelte:head>
  <title>Cari jastip: Tepati</title>
  <meta name="description" content="Sesi jastip yang sedang menerima pesanan di Tepati." />
</svelte:head>

<HalamanCari
  kind="jastip"
  title="Cari jastip yang menerima pesanan"
  lead="Setiap jastiper punya batas dana titipan, dan uang muka tercatat. Penanda di peta menunjukkan lokasi jastiper."
  {listings}
  notices={[]}
  emptyMessage="Belum ada sesi jastip yang cocok dengan saringan."
  nextHref={null}
  canUseBusiness={false}
>
  {#snippet filters()}
    <SaringanJastip filters={data.filters} />
  {/snippet}
</HalamanCari>
