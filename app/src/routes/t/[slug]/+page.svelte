<script lang="ts">
  import { formatDateInZone } from '#lib/domain/zones.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let store = $derived(data.store);
  let statusText = $derived.by(() => {
    if (store.status === 'OPEN') return 'Buka';
    if (store.status === 'CLOSED_TODAY') return 'Tutup hari ini';
    const reopen = store.reopen_on
      ? formatDateInZone(`${store.reopen_on}T12:00:00Z`, store.timezone)
      : '';
    return `Tutup sementara sampai ${reopen}`;
  });
</script>

<svelte:head>
  <title>{store.name}: Tepati</title>
</svelte:head>

<div class="mx-auto flex min-h-dvh max-w-[720px] flex-col gap-6 px-4 py-6">
  <Merek href="/" />
  <main class="rounded-kartu bg-lembar p-6 shadow-lembar">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <h1 class="text-judul font-extrabold">{store.name}</h1>
      {#if store.status === 'OPEN'}
        <Cap text="BUKA" label="Toko buka" color="hijau" />
      {:else}
        <Cap text="TUTUP" label="Toko tutup" color="merah" />
      {/if}
    </div>
    <p class="mt-3 text-[17px] font-semibold" role="status">{statusText}</p>
  </main>
</div>
