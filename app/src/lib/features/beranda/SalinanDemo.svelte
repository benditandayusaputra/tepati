<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Cap from '#lib/ui/Cap.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import BarisDemo from './BarisDemo.svelte';
  import { DEMO_STOCK, DEMO_TERMS, type CountDemo } from './demo.svelte';

  let { demo }: { demo: CountDemo } = $props();
</script>

<div class="min-w-0">
  <p class="mb-3 flex items-center gap-2 text-kecil font-semibold text-tinta-redup">
    <Ikon name="akun" size={18} />Di HP Roti Mas Anton
  </p>
  <section
    aria-label="Salinan hitung sisa Roti Mas Anton"
    class="relative rounded-lembar bg-salinan-jual px-6 pt-7 pb-[30px] font-mono text-[15px] leading-6 nota"
  >
    <div class="flex min-h-[52px] items-start justify-between gap-2">
      <div>
        <div class="font-semibold">HS-202612-0014</div>
        <div class="text-[13px] text-tinta-redup">Salinan penitip</div>
      </div>
      {#if demo.phase === 'agreed'}
        <Cap text="SESUAI" label="Status: sesuai" motion="jatuh-tunda" />
      {/if}
    </div>
    <div class="mt-3.5 mb-3 border-t-[1.5px] border-dashed border-garis-isian"></div>
    <BarisDemo label="Roti Manis" value="stok {DEMO_STOCK}" />
    <div class="my-[22px] flex justify-between">
      <span>sisa</span><span class="text-2xl font-semibold">{demo.remaining}</span>
    </div>
    <BarisDemo label="terjual" value={String(demo.sold)} />
    <BarisDemo label="harga jual" value={formatRupiah(DEMO_TERMS.retailPrice)} />
    <BarisDemo label="penjualan" value={formatRupiah(demo.money.gross)} />
    <BarisDemo label="komisi warung" value="({formatRupiah(demo.money.store)})" />
    <div class="mt-2 mb-1.5 border-t border-tinta"></div>
    <BarisDemo label="Anda terima" value={formatRupiah(demo.money.consignor)} isStrong />
    <div class="mt-5 min-h-12 font-sans">
      {#if demo.phase === 'draft'}
        <p class="pt-3 text-kecil text-tinta-redup">Menunggu Warung Bu Sri mengirim hitungan.</p>
      {:else if demo.phase === 'sent'}
        <div class="flex gap-2.5">
          <Tombol variant="setuju" class="flex-1" onclick={() => demo.agree()}>Sesuai</Tombol>
          <Tombol variant="tolak" class="flex-1" disabled>Tolak, beri alasan</Tombol>
        </div>
      {:else}
        <p class="pt-1 text-[13px] leading-5 text-tinta-redup">
          Salinan Anda sama persis dengan salinan Warung Bu Sri.
          <button
            type="button"
            class="min-h-11 font-bold text-karbon underline"
            onclick={() => demo.restart()}>Ulangi demo</button
          >
        </p>
      {/if}
    </div>
  </section>
</div>
