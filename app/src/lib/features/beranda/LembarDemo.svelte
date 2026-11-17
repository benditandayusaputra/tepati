<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Penghitung from '#lib/ui/Penghitung.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import BarisDemo from './BarisDemo.svelte';
  import { DEMO_STOCK, DEMO_TERMS, type CountDemo } from './demo.svelte';

  let { demo }: { demo: CountDemo } = $props();
</script>

<div class="min-w-0">
  <p class="mb-3 flex items-center gap-2 text-kecil font-semibold text-tinta-redup">
    <Ikon name="toko" size={18} />Di HP Warung Bu Sri
  </p>
  <section aria-label="Lembar hitung sisa Warung Bu Sri" class="relative">
    <div
      aria-hidden="true"
      class="absolute inset-[6px_-6px_-6px_6px] rounded-lembar bg-salinan-jual nota"
    ></div>
    <div
      class="relative rounded-lembar bg-lembar px-6 pt-7 pb-[30px] font-mono text-[15px] leading-6 nota"
    >
      <div class="flex min-h-[52px] items-start justify-between gap-2">
        <div>
          <div class="font-semibold">HS-202612-0014</div>
          <div class="text-[13px] text-tinta-redup">Hitung sisa, 7 Des 2026</div>
        </div>
        {#if demo.phase === 'agreed'}
          <Cap text="SESUAI" label="Status: sesuai" motion="jatuh" />
        {/if}
      </div>
      <div class="mt-3.5 mb-3 border-t-[1.5px] border-dashed border-garis-tipis"></div>
      <BarisDemo label="Roti Manis" value="stok {DEMO_STOCK}" />
      <div class="my-3 flex items-center justify-between">
        <span>sisa</span>
        <Penghitung
          label="sisa Roti Manis"
          bind:value={demo.remaining}
          max={DEMO_STOCK}
          isDisabled={demo.phase !== 'draft'}
        />
      </div>
      <BarisDemo label="terjual" value={String(demo.sold)} />
      <BarisDemo label="harga jual" value={formatRupiah(DEMO_TERMS.retailPrice)} />
      <BarisDemo label="penjualan" value={formatRupiah(demo.money.gross)} />
      <BarisDemo label="untung warung" value={formatRupiah(demo.money.store)} />
      <div class="mt-2 mb-1.5 border-t border-tinta"></div>
      <BarisDemo label="harus setor" value={formatRupiah(demo.money.consignor)} isStrong />
      <div class="mt-5 min-h-12 font-sans">
        {#if demo.phase === 'draft'}
          <Tombol class="w-full" onclick={() => demo.send()}>Kirim ke penitip</Tombol>
        {:else if demo.phase === 'sent'}
          <p role="status" class="pt-3 text-kecil font-semibold text-cap-kuning">
            Terkirim 07.10. Menunggu persetujuan penitip.
          </p>
        {:else}
          <p role="status" class="pt-3 text-kecil font-semibold text-cap-hijau">
            Disegel 07.12. Setor paling lambat Senin.
          </p>
        {/if}
      </div>
    </div>
  </section>
</div>
