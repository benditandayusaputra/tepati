<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import FormBarang from '#lib/features/jastip/FormBarang.svelte';
  import { ORDER_STATUS, SESSION_STATUS, trustLabel } from '#lib/features/jastip/labels.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let session = $derived(data.detail.session);

  function open() {
    void action.run({
      method: 'POST',
      path: `/jastip/sessions/${session.id}/open`,
      success: 'Syarat Sesi ditandatangani. Sesi menerima pesanan.',
    });
  }
</script>

<svelte:head>
  <title>{session.title}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{session.title}</h1>
<p class="mt-1 text-tinta-redup">
  {SESSION_STATUS[session.status] ?? session.status}. Alamat publik
  <a href="/jastip/{session.code}" class="font-mono underline">/jastip/{session.code}</a>
</p>
<p class="mt-1 text-kecil">{trustLabel(data.detail.trust_limit, data.detail.trust_held)}</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  <section
    aria-labelledby="katalog"
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
  >
    <h2 id="katalog" class="text-judul-kartu font-bold">Katalog</h2>
    <ul class="flex flex-col gap-1 text-kecil">
      {#each data.detail.items as item (item.id)}
        <li class="flex justify-between gap-3">
          <span>{item.name}</span><span class="font-mono">{formatRupiah(item.estimate)}</span>
        </li>
      {:else}
        <li class="text-tinta-redup">Katalog masih kosong.</li>
      {/each}
    </ul>
    {#if session.status === 'DRAFT'}
      {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
      <Tombol onclick={open} isBusy={action.isBusy}>Tandatangani Syarat Sesi dan buka</Tombol>
    {/if}
    {#if action.message}<p role="status" class="font-semibold">{action.message}</p>{/if}
  </section>
  {#if session.status === 'DRAFT' || session.status === 'OPEN'}
    <FormBarang sessionID={session.id} />
  {/if}
</div>

<section aria-labelledby="pesanan-sesi" class="mt-6">
  <h2 id="pesanan-sesi" class="text-judul-kartu font-bold">Pesanan</h2>
  <ul class="mt-3 flex flex-col gap-2">
    {#each data.orders as order (order.id)}
      <li class="flex flex-wrap justify-between gap-2 rounded-kartu bg-lembar p-4 shadow-lembar">
        <a href="/app/jastip/pesanan/{order.id}" class="font-mono font-bold underline"
          >{order.number}</a
        >
        <span class="text-kecil">{order.name}, {ORDER_STATUS[order.status] ?? order.status}</span>
      </li>
    {:else}
      <li class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">Belum ada pesanan.</li>
    {/each}
  </ul>
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
