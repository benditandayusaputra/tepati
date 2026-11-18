<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { MITRA_FULL_LIST, MITRA_TAB_EMPTY } from '#lib/features/daftar/mitra.ts';
  import { settlementStatusText } from '#lib/features/daftar/setoran.ts';
  import { STATUS_LABELS, type DocumentStatus } from '#lib/features/dokumen/types.ts';
  import DaftarCatatan from '#lib/features/titip/DaftarCatatan.svelte';
  import { COUNT_STATUS, DROP_STATUS } from '#lib/features/titip/labels.ts';
  import RingkasanMitra from '#lib/features/titip/RingkasanMitra.svelte';
  import TabelStok from '#lib/features/titip/TabelStok.svelte';
  import TabKesepakatan from '#lib/features/titip/TabKesepakatan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let partnership = $derived(data.partnership);
  let side = $derived(partnership.my_type);
  let timezone = $derived(partnership.store_timezone);

  const TABS = [
    { id: 'ringkasan', label: 'Ringkasan' },
    { id: 'dokumen', label: 'Dokumen' },
    { id: 'kesepakatan', label: 'Kesepakatan' },
    { id: 'stok', label: 'Stok' },
    { id: 'titipan', label: 'Titipan' },
    { id: 'hitung', label: 'Hitung Sisa' },
    { id: 'setoran', label: 'Setoran' },
  ];

  let drops = $derived(
    data.drops.map((drop) => ({
      id: drop.id,
      href: `/app/titipan/${drop.id}`,
      title: drop.recorder_side === 'CONSIGNOR' ? 'Surat Jalan' : 'Titipan Masuk',
      number: drop.number,
      detail: `${DROP_STATUS[drop.status]}, ${drop.qty_declared} unit`,
      at: drop.occurred_at,
    })),
  );
  let counts = $derived(
    data.counts.map((count) => ({
      id: count.id,
      href: `/app/hitung/${count.id}`,
      title: 'Hitung Sisa',
      number: count.number,
      detail: `${COUNT_STATUS[count.status]}, terjual ${count.sold_qty}`,
      at: count.occurred_at,
    })),
  );
  let settlements = $derived(
    data.settlements.map((settlement) => ({
      id: settlement.id,
      href: `/app/setoran/${settlement.id}`,
      title: formatRupiah(settlement.amount_due),
      number: settlement.number,
      detail: settlementStatusText(settlement),
      at: settlement.issued_at,
    })),
  );
  let documents = $derived(
    partnership.documents.map((document) => ({
      id: document.id,
      href: `/app/dokumen/${document.id}`,
      title: 'Dokumen',
      number: document.number,
      detail: STATUS_LABELS[document.status as DocumentStatus] ?? document.status,
      at: document.created_at,
    })),
  );
</script>

{#snippet fullList(tab: keyof typeof MITRA_FULL_LIST, count: number)}
  {#if count > 0}
    <Tombol variant="garis" class="mt-4" href="{MITRA_FULL_LIST[tab].href}?mitra={partnership.id}"
      >{MITRA_FULL_LIST[tab].label}</Tombol
    >
  {/if}
{/snippet}

<svelte:head>
  <title>{partnership.partner_name}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{partnership.partner_name}</h1>

<nav aria-label="Bagian halaman mitra" class="mt-4 flex gap-2 overflow-x-auto pb-1">
  {#each TABS as tab (tab.id)}
    <a
      href="?tab={tab.id}"
      aria-current={data.tab === tab.id ? 'page' : undefined}
      class="flex min-h-11 flex-none items-center rounded-kontrol px-3 text-kecil font-semibold no-underline {data.tab ===
      tab.id
        ? 'bg-karbon text-putih'
        : 'bg-lembar text-tinta'}"
    >
      {tab.label}
    </a>
  {/each}
</nav>

<div class="mt-5">
  {#if data.tab === 'ringkasan'}
    <RingkasanMitra {partnership} />
    {#if partnership.blockers.length > 0 && partnership.status === 'ENDING'}
      <section class="mt-4 rounded-kartu bg-salinan-jastip p-4">
        <h2 class="font-bold">Langkah tersisa sebelum berakhir</h2>
        <ul class="mt-2 list-disc pl-5 text-kecil">
          {#each partnership.blockers as blocker (blocker.kind)}<li>{blocker.label}</li>{/each}
        </ul>
      </section>
    {/if}
    <h2 class="mt-6 mb-3 text-judul-kartu font-bold">Stok saat ini</h2>
    <TabelStok
      batches={data.stock}
      partnershipID={partnership.id}
      empty={MITRA_TAB_EMPTY.stok[side]}
    />
  {:else if data.tab === 'dokumen'}
    <DaftarCatatan entries={documents} {timezone} empty={MITRA_TAB_EMPTY.dokumen[side]} />
  {:else if data.tab === 'kesepakatan'}
    <TabKesepakatan agreements={partnership.agreements} />
  {:else if data.tab === 'stok'}
    <TabelStok
      batches={data.stock}
      partnershipID={partnership.id}
      empty={MITRA_TAB_EMPTY.stok[side]}
    />
  {:else if data.tab === 'titipan'}
    <DaftarCatatan entries={drops} {timezone} empty={MITRA_TAB_EMPTY.titipan[side]} />
    {@render fullList('titipan', drops.length)}
  {:else if data.tab === 'hitung'}
    <DaftarCatatan entries={counts} {timezone} empty={MITRA_TAB_EMPTY.hitung[side]} />
    {@render fullList('hitung', counts.length)}
  {:else}
    <DaftarCatatan entries={settlements} {timezone} empty={MITRA_TAB_EMPTY.setoran[side]} />
    {@render fullList('setoran', settlements.length)}
  {/if}
</div>
