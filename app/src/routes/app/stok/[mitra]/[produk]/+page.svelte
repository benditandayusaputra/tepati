<script lang="ts">
  import { currentBalance } from '#lib/domain/stok.ts';
  import type { TableRow } from '#lib/domain/tabel.ts';
  import { movementView, SHELF_BATCH_VIEW } from '#lib/features/daftar/stok.ts';
  import type { EmptyState, ListView } from '#lib/features/daftar/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let partnership = $derived(data.partnership);
  let history = $derived(movementView(partnership.store_timezone));
  let balance = $derived(`${currentBalance(data.lines)} ${data.product.unit}`);

  const NO_MOVEMENT: EmptyState = {
    message: 'Belum ada mutasi untuk produk ini.',
    icon: 'hitung-sisa',
    action: { label: 'Kembali ke stok', href: '/app/stok' },
  };
  let noBatch: EmptyState = $derived({
    message: 'Tidak ada batch tersisa di rak.',
    icon: 'kotak',
    action: { label: 'Lihat titipan', href: `/app/titipan?mitra=${partnership.id}` },
  });
</script>

<svelte:head>
  <title>Kartu stok {data.product.product_name}: Tepati</title>
</svelte:head>

{#snippet card(view: ListView<never>, rows: TableRow[], empty: EmptyState)}
  <section
    aria-label={view.caption}
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar laptop:p-5"
  >
    <h2 class="text-judul-kartu font-bold">{view.caption}</h2>
    {#if rows.length === 0}
      <KeadaanKosong message={empty.message} icon={empty.icon}>
        <Tombol variant="garis" href={empty.action.href}>{empty.action.label}</Tombol>
      </KeadaanKosong>
    {:else}
      <Tabel caption={view.caption} columns={view.columns} {rows} />
    {/if}
  </section>
{/snippet}

<h1 class="text-judul font-extrabold">Kartu stok {data.product.product_name}</h1>
<p class="mt-1 text-tinta-redup">{partnership.partner_name}. Sisa sekarang {balance}.</p>

<div class="mt-5 flex flex-col gap-5">
  {@render card(SHELF_BATCH_VIEW, data.batches.map(SHELF_BATCH_VIEW.rowOf), noBatch)}
  {@render card(history, data.lines.map(history.rowOf), NO_MOVEMENT)}
</div>
