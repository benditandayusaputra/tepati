<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import BarisHitung from '#lib/features/titip/BarisHitung.svelte';
  import { CountDraft, linesFromSheet } from '#lib/features/titip/count.svelte.ts';
  import { useOutbox } from '#lib/offline/outbox.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const draft = new CountDraft(() => linesFromSheet(data.sheet.lines));
  const outbox = useOutbox();

  $effect(() => {
    draft.reseed(linesFromSheet(data.sheet.lines));
  });

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void draft.submit(outbox, {
      partnershipID: data.sheet.partnership_id,
      label: `Hitung Sisa ${data.sheet.partner_name}`,
    });
  }
</script>

<svelte:head>
  <title>Hitung Sisa: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Hitung Sisa {data.sheet.partner_name}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Isi sisa fisik di rak. Selisih dengan stok tercatat dianggap terjual. Mitra punya 48 jam untuk
  menyetujui.
</p>

{#if data.sheet.pending_waybills > 0 && data.sheet.my_side === 'STORE'}
  <p role="alert" class="mt-4 rounded-kontrol bg-salinan-jastip p-3 text-kecil">
    Ada {data.sheet.pending_waybills} Surat Jalan dari mitra ini yang belum Anda terima. Selesaikan dulu
    bukti terimanya.
  </p>
{/if}

{#if data.sheet.lines.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4">Tidak ada stok titipan untuk dihitung.</p>
{:else}
  <form
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
    onsubmit={submit}
  >
    <div class="flex flex-col gap-3">
      <div class="flex flex-wrap gap-2">
        <Tombol variant="garis" onclick={() => draft.sellAll()}>Habis semua</Tombol>
        <Tombol variant="garis" onclick={() => draft.returnAll()}>Kembalikan semua sisa</Tombol>
      </div>
      <ul class="flex flex-col gap-3">
        {#each draft.lines as line (line.productID)}
          <BarisHitung {line} />
        {/each}
      </ul>
    </div>
    <div class="flex flex-col gap-4">
      <section aria-labelledby="rekap" class="rounded-kartu bg-lembar p-5 shadow-lembar">
        <h2 id="rekap" class="font-bold">Rekap</h2>
        <dl class="mt-2 grid grid-cols-2 gap-2 text-kecil">
          <dt>Omzet</dt>
          <dd class="text-right angka">{formatRupiah(draft.total.gross)}</dd>
          <dt>Untung toko</dt>
          <dd class="text-right angka">{formatRupiah(draft.total.store)}</dd>
          <dt class="font-bold">Harus setor</dt>
          <dd class="text-right font-bold angka">{formatRupiah(draft.total.consignor)}</dd>
        </dl>
      </section>
      {#if draft.action.error}<p role="alert" class="font-semibold text-cap-merah">
          {draft.action.error}
        </p>{/if}
      {#if draft.isQueued}
        <p role="status" class="rounded-kontrol bg-salinan-jastip p-3 text-kecil">
          Hitung Sisa tersimpan di antrean dan terkirim sendiri saat sinyal kembali.
        </p>
      {:else}
        <Tombol type="submit" isBusy={draft.action.isBusy}>Simpan Hitung Sisa</Tombol>
      {/if}
    </div>
  </form>
{/if}
