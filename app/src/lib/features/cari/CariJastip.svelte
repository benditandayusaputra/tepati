<script lang="ts">
  import HalamanCari from './HalamanCari.svelte';
  import { sessionListingOf } from './listing';
  import SaringanJastip from './SaringanJastip.svelte';
  import type { SessionListing } from './types';

  interface Props {
    sessions: SessionListing[];
    filterValues: Record<string, string>;
    isSignedIn: boolean;
  }

  let { sessions, filterValues, isSignedIn }: Props = $props();

  let listings = $derived(
    sessions.map((session) => sessionListingOf(session, { isSignedIn, categoryNames: {} })),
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
  emptyMessage="Belum ada sesi jastip yang cocok dengan filter."
  nextHref={null}
  canUseBusiness={false}
>
  {#snippet filters()}
    <SaringanJastip filters={filterValues} />
  {/snippet}
</HalamanCari>
