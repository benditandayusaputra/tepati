<script lang="ts">
  import { goto } from '$app/navigation';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let date = $state('');
  let start = $state('');
  let end = $state('');
  let expectedItems = $state('');
  let note = $state('');
  let isTooSoon = $derived(action.code === 'PLAN_TOO_SOON');

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/delivery-plans',
      body: {
        partnership_id: data.partnership.id,
        start_local: `${date}T${start}`,
        end_local: `${date}T${end}`,
        expected_items: expectedItems,
        note,
      },
      onDone: (created) => goto(`/app/antar/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Ajukan rencana antar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Ajukan rencana antar ke {data.partnership.partner_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Jendela 30 menit sampai 4 jam, di dalam jam terima toko. Toko menjawab siap terima, mengusulkan
  jam lain, atau tidak bisa.
</p>

<form class="mt-6 flex max-w-lg flex-col gap-4" onsubmit={submit}>
  {#if action.error}
    <p role="alert" class="font-semibold text-cap-merah">
      {action.error}
      {#if isTooSoon}
        <a href="/app/titipan/surat-jalan?mitra={data.partnership.id}" class="underline"
          >Buat Surat Jalan sekarang</a
        >
      {/if}
    </p>
  {/if}
  <Isian label="Tanggal antar" name="date" type="date" required bind:value={date} />
  <div class="grid grid-cols-2 gap-3">
    <Isian label="Mulai" name="start" type="time" required bind:value={start} />
    <Isian label="Selesai" name="end" type="time" required bind:value={end} />
  </div>
  <Isian
    label="Perkiraan barang"
    name="expected_items"
    maxlength={200}
    bind:value={expectedItems}
  />
  <IsianPanjang label="Catatan untuk toko" name="note" maxlength={500} bind:value={note} />
  <Tombol type="submit" isBusy={action.isBusy}>Ajukan rencana antar</Tombol>
</form>
