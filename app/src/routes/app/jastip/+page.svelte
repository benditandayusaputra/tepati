<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ORDER_STATUS, SESSION_STATUS, trustLabel } from '#lib/features/jastip/labels.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Jastip: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Jastip</h1>

{#if data.dashboard}
  <section aria-labelledby="dana-titipan" class="mt-6 rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="dana-titipan" class="text-judul-kartu font-bold">Dana titipan</h2>
    <p class="mt-1">{trustLabel(data.dashboard.trust_limit, data.dashboard.trust_held)}</p>
    {#if data.dashboard.is_frozen}
      <p role="alert" class="mt-2 font-semibold text-cap-merah">
        Ada pengembalian dana lewat tempo. Semua sesi dibekukan sampai pengembalian dikonfirmasi.
      </p>
    {/if}
  </section>
  <div class="mt-6 flex items-center justify-between gap-3">
    <h2 class="text-judul-kartu font-bold">Sesi saya</h2>
    <Tombol href="/app/jastip/sesi/baru">Buat sesi</Tombol>
  </div>
  <ul class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    {#each data.dashboard.sessions as session (session.id)}
      <li class="flex flex-col gap-1 rounded-kartu bg-lembar p-4 shadow-lembar">
        <a href="/app/jastip/sesi/{session.id}" class="font-bold underline">{session.title}</a>
        <span class="text-kecil">{SESSION_STATUS[session.status] ?? session.status}</span>
      </li>
    {:else}
      <li class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">Belum ada sesi.</li>
    {/each}
  </ul>
{/if}

<section aria-labelledby="pesanan-saya" class="mt-6">
  <h2 id="pesanan-saya" class="text-judul-kartu font-bold">Pesanan jastip saya</h2>
  <ul class="mt-3 flex flex-col gap-2">
    {#each data.orders as order (order.id)}
      <li class="flex flex-wrap justify-between gap-2 rounded-kartu bg-lembar p-4 shadow-lembar">
        <a href="/app/jastip/pesanan/{order.id}" class="font-mono font-bold underline"
          >{order.number}</a
        >
        <span class="text-kecil">{order.name}, {ORDER_STATUS[order.status] ?? order.status}</span>
        <span class="font-mono text-kecil"
          >{formatRupiah(order.bill_total ?? order.estimate_total)}</span
        >
      </li>
    {:else}
      <li class="rounded-kontrol bg-lembar p-4 text-kecil text-tinta-redup">Belum ada pesanan.</li>
    {/each}
  </ul>
</section>
