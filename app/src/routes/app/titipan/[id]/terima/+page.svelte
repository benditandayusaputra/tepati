<script lang="ts">
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { CONDITION_LABELS, optionsOf } from '#lib/features/titip/labels.ts';
  import { ReceiptDraft } from '#lib/features/titip/receipt.svelte.ts';
  import { useOutbox } from '#lib/offline/outbox.svelte.ts';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let drop = $derived(data.drop);
  const outbox = useOutbox();
  const draft = new ReceiptDraft(() => data.drop);
  let isSaving = $state(false);

  function stamp(): string {
    return photoStampText({
      documentNumber: drop.number,
      stage: 'TERIMA',
      takenAt: new Date(),
      timezone: drop.store_timezone,
    });
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    isSaving = true;
    await draft.save(outbox, drop);
    isSaving = false;
  }
</script>

<svelte:head>
  <title>Bukti terima {drop.number}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Bukti terima {drop.number}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Hitung barang dari {drop.consignor_name}. Isi jumlah yang benar-benar diterima dan kondisinya,
  lalu potret barang.
</p>

{#if !drop.can_receive}
  <p class="mt-6 rounded-kontrol bg-lembar p-4">
    Bukti terima untuk Surat Jalan ini sudah tidak bisa diisi.
  </p>
{:else}
  <form
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
    onsubmit={submit}
  >
    <ul class="flex flex-col gap-3">
      {#each draft.lines as line (line.productID)}
        <li class="flex flex-col gap-3 rounded-kontrol bg-lembar p-4 shadow-lembar">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <span class="font-bold">{line.name}, dikirim {line.declared}</span>
            <Penghitung
              label="Diterima {line.name}"
              max={line.declared}
              bind:value={line.received}
            />
          </div>
          <Pilihan
            label="Kondisi {line.name}"
            name="condition"
            options={optionsOf(CONDITION_LABELS)}
            bind:value={line.condition}
          />
        </li>
      {/each}
    </ul>
    <div class="flex flex-col gap-4">
      {#if draft.shortfall > 0}
        <p role="status" class="rounded-kontrol bg-salinan-jastip p-3 text-kecil">
          Diterima kurang {draft.shortfall}. Sanggahan atas selisih akan dibuka dengan penitip
          sebagai pihak yang menanggapi.
        </p>
      {/if}
      <FotoBukti
        label="Ambil foto terima"
        bind:photos={draft.photos}
        bind:pending={draft.pendingPhotos}
        {stamp}
      />
      {#if draft.error}<p role="alert" class="font-semibold text-cap-merah">{draft.error}</p>{/if}
      {#if draft.isQueued}
        <p role="status" class="rounded-kontrol bg-salinan-jastip p-3 text-kecil">
          Bukti terima tersimpan di antrean dan terkirim sendiri saat sinyal kembali.
        </p>
      {:else}
        <Tombol type="submit" isBusy={isSaving} disabled={!draft.hasPhoto}
          >Simpan bukti terima</Tombol
        >
      {/if}
    </div>
  </form>
{/if}
