<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import BarisTitipan from '#lib/features/titip/BarisTitipan.svelte';
  import { DropDraft, linesFromTerms } from '#lib/features/titip/drop.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const draft = new DropDraft(() => linesFromTerms(data.form.terms, Date.now()));

  function stamp(): string {
    return photoStampText({
      documentNumber: `Titipan ${data.form.consignor_name}`,
      stage: 'TERIMA',
      takenAt: new Date(),
      timezone: data.form.store_timezone,
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void draft.recordAsStore(data.form.partnership_id);
  }
</script>

<svelte:head>
  <title>Titipan Masuk: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Titipan Masuk dari {data.form.consignor_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Stok bertambah saat Anda menyimpan. Penitip punya 48 jam untuk menyetujui atau menolak.
</p>

<form
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
  onsubmit={submit}
>
  <BarisTitipan bind:lines={draft.lines} errors={draft.action.fields} />
  <div class="flex flex-col gap-4">
    <section class="rounded-kartu bg-lembar p-5 shadow-lembar" aria-labelledby="pratinjau-titipan">
      <h2 id="pratinjau-titipan" class="font-bold">Pratinjau</h2>
      <p class="mt-1">{draft.units} unit, nilai bila semua terjual {formatRupiah(draft.value)}</p>
    </section>
    <FotoBukti
      label="Ambil foto barang"
      bind:photos={draft.photos}
      {stamp}
      error={draft.action.fields.photo_file_ids}
    />
    {#if draft.action.error}
      <p role="alert" class="font-semibold text-cap-merah">{draft.action.error}</p>
    {/if}
    <Tombol type="submit" isBusy={draft.action.isBusy} disabled={draft.units === 0}
      >Simpan Titipan Masuk</Tombol
    >
  </div>
</form>
