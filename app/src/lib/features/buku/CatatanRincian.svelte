<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Tabel from '#lib/ui/Tabel.svelte';
  import BarisLaporan from './BarisLaporan.svelte';
  import { assetCostRows, depositRows, inventoryRows } from './catatan';
  import { FIXED_ASSET_LABELS, NOTES_DETAILS, NOTES_HEADINGS } from './labels-laporan';
  import { NOTES_PARTY_PAGE_SIZE } from './riwayat';
  import type { Book } from './types';
  import type { Notes } from './types-laporan';
  import { NOTES_PARTY_COLUMNS, notesPartyRows } from './umur';

  interface Props {
    notes: Notes;
    role: Book['role'];
    bucketLabels: string[];
  }

  let { notes, role, bucketLabels }: Props = $props();
  let assets = $derived(notes.fixed_assets);
  let parties = $derived([
    { key: 'piutang', title: NOTES_DETAILS.receivables, accounts: notes.receivables },
    { key: 'utang', title: NOTES_DETAILS.payables, accounts: notes.payables },
  ]);
</script>

<h3 class="font-bold">{NOTES_HEADINGS.details}</h3>
<div class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2">
  <div>
    <h4 class="mb-2 text-kecil font-bold">{NOTES_DETAILS.cash}</h4>
    <BarisLaporan rows={notes.cash} />
  </div>
  <div>
    <h4 class="mb-2 text-kecil font-bold">{NOTES_DETAILS.inventory}</h4>
    <BarisLaporan rows={inventoryRows(notes)} />
  </div>
  <div class="laptop:col-span-2">
    <h4 class="mb-2 text-kecil font-bold">{NOTES_DETAILS.fixedAssets}</h4>
    <div class="grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
      {#each assets.rows as row (row.code)}
        <div>
          <p class="text-kecil font-semibold">{row.name}</p>
          <BarisLaporan
            rows={assetCostRows(row)}
            total={{ label: FIXED_ASSET_LABELS.closing, amount: row.closing }}
          />
        </div>
      {/each}
    </div>
    <p class="mt-2 text-kecil">
      {FIXED_ASSET_LABELS.accumulated}
      <span class="angka">{formatRupiah(assets.accumulated.closing)}</span>.
      {FIXED_ASSET_LABELS.bookValue} <span class="angka">{formatRupiah(assets.book_value)}</span>.
    </p>
  </div>
  {#each parties as party (party.key)}
    <div class="laptop:col-span-2">
      <h4 class="mb-2 text-kecil font-bold">{party.title}</h4>
      <Tabel
        caption="{party.title} per pihak"
        columns={NOTES_PARTY_COLUMNS}
        rows={notesPartyRows(party.accounts, bucketLabels)}
        pageSize={NOTES_PARTY_PAGE_SIZE}
        emptyMessage="Tidak ada saldo terbuka."
      />
    </div>
  {/each}
  {#if role === 'JASTIPER'}
    <div class="laptop:col-span-2">
      <h4 class="mb-2 text-kecil font-bold">{NOTES_DETAILS.deposits}</h4>
      <BarisLaporan rows={depositRows(notes)} />
    </div>
  {/if}
</div>
