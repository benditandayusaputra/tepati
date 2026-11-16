<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import DaftarCatatan from '#lib/features/titip/DaftarCatatan.svelte';
  import { COUNT_STATUS, DROP_STATUS, SETTLEMENT_STATUS } from '#lib/features/titip/labels.ts';
  import RingkasanMitra from '#lib/features/titip/RingkasanMitra.svelte';
  import TabelStok from '#lib/features/titip/TabelStok.svelte';
  import TabKesepakatan from '#lib/features/titip/TabKesepakatan.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let partnership = $derived(data.partnership);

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
      detail:
        SETTLEMENT_STATUS[settlement.status] + (settlement.is_overdue ? ', lewat jatuh tempo' : ''),
      at: settlement.issued_at,
    })),
  );
  let documents = $derived(
    partnership.documents.map((document) => ({
      id: document.id,
      href: `/app/dokumen/${document.id}`,
      title: 'Dokumen',
      number: document.number,
      detail: document.status,
      at: document.created_at,
    })),
  );
</script>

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
    <TabelStok batches={data.stock} />
  {:else if data.tab === 'dokumen'}
    <DaftarCatatan entries={documents} icon="perjanjian" emptyText="Belum ada dokumen." />
  {:else if data.tab === 'kesepakatan'}
    <TabKesepakatan agreements={partnership.agreements} />
  {:else if data.tab === 'stok'}
    <TabelStok batches={data.stock} />
  {:else if data.tab === 'titipan'}
    <DaftarCatatan entries={drops} icon="kotak" emptyText="Belum ada titipan." />
  {:else if data.tab === 'hitung'}
    <DaftarCatatan entries={counts} icon="hitung-sisa" emptyText="Belum ada Hitung Sisa." />
  {:else}
    <DaftarCatatan entries={settlements} icon="dompet" emptyText="Belum ada Setoran." />
  {/if}
</div>
