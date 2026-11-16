<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import { PARTNERSHIP_STATUS } from './labels';
  import type { PartnershipDetail } from './types';

  interface Props {
    partnership: PartnershipDetail;
  }

  let { partnership }: Props = $props();
  const toggle = new ActionState();
  let isStore = $derived(partnership.my_type === 'STORE');
  let isActive = $derived(partnership.status === 'ACTIVE' || partnership.status === 'ENDING');

  function setPublic() {
    void toggle.run({
      method: partnership.show_on_public ? 'DELETE' : 'POST',
      path: `/partnerships/${partnership.id}/public`,
      success: 'Pengaturan tampil tersimpan.',
    });
  }
</script>

<div class="grid grid-cols-[minmax(0,1fr)] gap-4 laptop:grid-cols-2">
  <section
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
    aria-labelledby="angka-mitra"
  >
    <h2 id="angka-mitra" class="text-judul-kartu font-bold">
      {PARTNERSHIP_STATUS[partnership.status]}
    </h2>
    <dl class="grid grid-cols-2 gap-3">
      <div>
        <dt class="text-kecil text-tinta-redup">Sisa stok</dt>
        <dd class="text-besar font-bold angka">{partnership.stock_units} unit</dd>
      </div>
      <div>
        <dt class="text-kecil text-tinta-redup">Setoran belum lunas</dt>
        <dd class="text-besar font-bold angka">{formatRupiah(partnership.unpaid_amount)}</dd>
      </div>
      <div>
        <dt class="text-kecil text-tinta-redup">Saldo kredit toko</dt>
        <dd class="text-besar font-bold angka">{formatRupiah(partnership.credit_balance)}</dd>
      </div>
      <div>
        <dt class="text-kecil text-tinta-redup">Sanggahan terbuka</dt>
        <dd class="text-besar font-bold angka">{partnership.open_disputes}</dd>
      </div>
    </dl>
  </section>
  <section
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
    aria-labelledby="aksi-mitra"
  >
    <h2 id="aksi-mitra" class="text-judul-kartu font-bold">Catat</h2>
    {#if isActive}
      {#if isStore}
        <Tombol
          href="/app/titipan/baru?mitra={partnership.id}"
          disabled={partnership.status === 'ENDING'}>Catat Titipan Masuk</Tombol
        >
      {:else}
        <Tombol href="/app/titipan/surat-jalan?mitra={partnership.id}">Buat Surat Jalan</Tombol>
      {/if}
      <Tombol href="/app/hitung/baru?mitra={partnership.id}" variant="garis">Hitung Sisa</Tombol>
    {/if}
    {#if isStore}
      <label class="flex min-h-11 items-center gap-3 text-kecil">
        <input
          type="checkbox"
          checked={partnership.show_on_public}
          onchange={setPublic}
          class="size-5 accent-karbon"
        />
        Tampilkan toko saya sebagai tempat membeli produk mitra ini
      </label>
      {#if toggle.error}<p role="alert" class="text-kecil text-cap-merah">{toggle.error}</p>{/if}
    {/if}
    {#if partnership.status === 'ACTIVE'}
      <a href="/app/mitra/{partnership.id}/akhiri" class="text-kecil"
        >Ajukan pengakhiran kemitraan</a
      >
    {/if}
  </section>
</div>
