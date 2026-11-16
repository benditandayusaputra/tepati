<script lang="ts">
  import { goto } from '$app/navigation';
  import { photoStampText } from '#lib/domain/photo-stamp.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FotoBukti from '#lib/features/titip/FotoBukti.svelte';
  import { CONDITION_LABELS, optionsOf } from '#lib/features/titip/labels.ts';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let drop = $derived(data.drop);
  const action = new ActionState();
  let lines = $state(
    (() =>
      data.drop.items.map((item) => ({
        productID: item.product_id,
        name: item.product_name,
        declared: item.qty_declared,
        received: item.qty_declared,
        condition: 'GOOD',
      })))(),
  );
  let photos = $state<string[]>([]);
  let shortfall = $derived(lines.reduce((total, line) => total + line.declared - line.received, 0));

  function stamp(): string {
    return photoStampText({
      documentNumber: drop.number,
      stage: 'TERIMA',
      takenAt: new Date(),
      timezone: drop.store_timezone,
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: `/drops/${drop.id}/receipt`,
      body: {
        lines: lines.map((line) => ({
          product_id: line.productID,
          qty_received: line.received,
          condition: line.condition,
        })),
        photo_file_ids: photos,
        in_person: false,
      },
      onDone: () => goto(`/app/titipan/${drop.id}`),
    });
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
      {#each lines as line (line.productID)}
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
      {#if shortfall > 0}
        <p role="status" class="rounded-kontrol bg-salinan-jastip p-3 text-kecil">
          Diterima kurang {shortfall}. Sanggahan atas selisih akan dibuka dengan penitip sebagai
          pihak yang menanggapi.
        </p>
      {/if}
      <FotoBukti
        label="Ambil foto terima"
        bind:photos
        {stamp}
        error={action.fields.photo_file_ids}
      />
      {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
      <Tombol type="submit" isBusy={action.isBusy} disabled={photos.length === 0}
        >Simpan bukti terima</Tombol
      >
    </div>
  </form>
{/if}
