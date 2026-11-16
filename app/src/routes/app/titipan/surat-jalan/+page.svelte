<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import BarisTitipan from '#lib/features/titip/BarisTitipan.svelte';
  import { DropDraft, linesFromTerms } from '#lib/features/titip/drop.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const draft = new DropDraft(() => linesFromTerms(data.form.terms, Date.now()));

  function stamp(): string {
    return photoStampText({
      documentNumber: `Surat Jalan ${data.form.store_name}`,
      stage: 'KIRIM',
      takenAt: new Date(),
      timezone: data.form.store_timezone,
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void draft.sendWaybill(data.form.partnership_id);
  }
</script>

<svelte:head>
  <title>Surat Jalan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Surat Jalan ke {data.form.store_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Isi jumlah, potret barang sebelum berangkat, lalu kirim. Barang menjadi tanggung jawab toko sejak
  toko menyatakan menerima.
</p>

<form
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
  onsubmit={submit}
>
  <BarisTitipan bind:lines={draft.lines} errors={draft.action.fields} />
  <div class="flex flex-col gap-4">
    <fieldset class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar">
      <legend class="font-bold">Cara antar</legend>
      <label class="flex min-h-11 items-center gap-3">
        <input type="radio" name="delivery_method" value="SELF" bind:group={draft.deliveryMethod} />
        Diantar sendiri
      </label>
      <label class="flex min-h-11 items-center gap-3">
        <input
          type="radio"
          name="delivery_method"
          value="COURIER"
          bind:group={draft.deliveryMethod}
        />
        Kurir atau ojek daring
      </label>
      {#if draft.deliveryMethod === 'COURIER'}
        <Isian label="Nama kurir" name="courier_name" bind:value={draft.courier.name} />
        <Isian label="Layanan" name="courier_service" bind:value={draft.courier.service} />
        <Isian
          label="Nomor pesanan atau kendaraan"
          name="courier_ref"
          bind:value={draft.courier.ref}
        />
      {/if}
    </fieldset>
    <p class="text-kecil">
      {draft.units} unit, nilai bila semua terjual {formatRupiah(draft.value)}
    </p>
    <FotoBukti
      label="Ambil foto kirim"
      bind:photos={draft.photos}
      {stamp}
      error={draft.action.fields.photo_file_ids}
    />
    {#if draft.action.error}
      <p role="alert" class="font-semibold text-cap-merah">{draft.action.error}</p>
    {/if}
    <Tombol
      type="submit"
      isBusy={draft.action.isBusy}
      disabled={draft.units === 0 || draft.photos.length === 0}>Kirim Surat Jalan</Tombol
    >
  </div>
</form>
