<script lang="ts">
  import { goto } from '$app/navigation';
  import KartuJurnal from '#lib/features/buku/KartuJurnal.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let canReverse = $derived(!data.entry.is_reversed && data.entry.kind !== 'REVERSAL');

  function reverse() {
    void action.run<{ id: string }>({
      method: 'POST',
      path: `/ledger/entries/${data.entry.id}/reverse`,
      onDone: (created) => goto(`/app/buku/jurnal/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Jurnal {data.entry.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Jurnal {data.entry.number}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Jurnal yang sudah diposting tidak bisa diubah atau dihapus. Untuk membetulkan, buat jurnal
  pembalik lalu catat jurnal baru.
</p>
<div class="mt-6 max-w-2xl">
  <KartuJurnal entry={data.entry}>
    {#snippet actions()}
      {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
      {#if canReverse}
        <Tombol variant="garis" onclick={reverse} isBusy={action.isBusy}
          >Buat jurnal pembalik</Tombol
        >
      {/if}
    {/snippet}
  </KartuJurnal>
</div>
