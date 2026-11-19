<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import Tabel from '#lib/ui/Tabel.svelte';
  import CatatanRincian from './CatatanRincian.svelte';
  import { CONSIGNED_TABLE, consignedRows } from './catatan';
  import { EVENTS_PLACEHOLDER, GENERAL_LABELS, NOTES_HEADINGS } from './labels-laporan';
  import { permilLabel } from './period';
  import type { Book } from './types';
  import type { Notes } from './types-laporan';

  interface Props {
    notes: Notes;
    role: Book['role'];
    bucketLabels: string[];
  }

  let { notes, role, bucketLabels }: Props = $props();
  let general = $derived([
    { label: GENERAL_LABELS.name, value: notes.general.name },
    { label: GENERAL_LABELS.form, value: notes.general.form_label },
    { label: GENERAL_LABELS.address, value: notes.general.address },
    { label: GENERAL_LABELS.activity, value: notes.general.activity },
    { label: GENERAL_LABELS.startedOn, value: formatLocalDate(notes.general.started_on) },
  ]);

  const ITEM = 'rounded-kartu bg-lembar p-4 shadow-md shadow-tinta/10 print:break-inside-avoid';
</script>

<section aria-labelledby="catatan-laporan">
  <h2 id="catatan-laporan" class="text-judul-kartu font-bold">Catatan atas Laporan Keuangan</h2>
  <ol class="mt-3 grid grid-cols-[minmax(0,1fr)] gap-4 laptop:grid-cols-2">
    <li class={ITEM}>
      <h3 class="font-bold">{NOTES_HEADINGS.general}</h3>
      <dl class="mt-2 grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] gap-x-3 gap-y-1 text-kecil">
        {#each general as item (item.label)}
          <dt class="text-tinta-redup">{item.label}</dt>
          <dd>{item.value}</dd>
        {/each}
      </dl>
    </li>
    <li class={ITEM}>
      <h3 class="font-bold">{NOTES_HEADINGS.statement}</h3>
      <p class="mt-2 text-kecil">{notes.statement}</p>
      <h3 class="mt-4 font-bold">{NOTES_HEADINGS.basis}</h3>
      <p class="mt-2 text-kecil">{notes.basis}</p>
    </li>
    <li class="{ITEM} laptop:col-span-2">
      <h3 class="font-bold">{NOTES_HEADINGS.policies}</h3>
      <ul class="mt-2 flex list-disc flex-col gap-1 pl-5 text-kecil">
        {#each notes.policies as policy (policy)}
          <li>{policy}</li>
        {/each}
      </ul>
    </li>
    <li class="{ITEM} laptop:col-span-2">
      <CatatanRincian {notes} {role} {bucketLabels} />
    </li>
    {#if role === 'STORE'}
      <li class="{ITEM} laptop:col-span-2">
        <h3 class="mb-2 font-bold">{NOTES_HEADINGS.consigned}</h3>
        <Tabel
          caption="Barang titipan pihak lain"
          columns={CONSIGNED_TABLE}
          rows={consignedRows(notes)}
          emptyMessage="Tidak ada barang titipan di toko pada akhir periode."
        />
      </li>
    {/if}
    <li class={ITEM}>
      <h3 class="font-bold">{NOTES_HEADINGS.ratio}</h3>
      <p class="mt-2 text-angka-kunci font-extrabold angka">
        {permilLabel(notes.confirmed_ratio_permil)}
      </p>
      <p class="text-kecil text-tinta-redup">
        Bagian pendapatan periode ini yang sudah disetujui pihak lawan.
      </p>
    </li>
    <li class={ITEM}>
      <h3 class="font-bold">{NOTES_HEADINGS.events}</h3>
      <p class="mt-2 text-kecil text-tinta-redup">{EVENTS_PLACEHOLDER}</p>
    </li>
  </ol>
</section>
