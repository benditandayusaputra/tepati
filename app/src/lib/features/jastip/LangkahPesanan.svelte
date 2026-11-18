<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import NyatakanWanprestasi from './NyatakanWanprestasi.svelte';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  const STEP_SAVED = 'Langkah pesanan tercatat.';
  const FINAL = new Set(['COMPLETED', 'CANCELLED', 'EXPIRED', 'DEFAULTED']);
  let shipping = $state<number | null>(null);
  let courier = $state('');
  let tracking = $state('');
  let path = $derived(`/jastip/orders/${order.id}`);
  let hasDefault = $derived(
    !order.is_buyer && (order.actions.can_default || order.actions.default_opens_at !== null),
  );

  function post(suffix: string, body?: unknown) {
    void action.run({ method: 'POST', path: `${path}/${suffix}`, body, success: STEP_SAVED });
  }
</script>

<section aria-labelledby="langkah" class="flex flex-col gap-3 rounded-kartu bg-lembar p-5">
  <h2 id="langkah" class="text-judul-kartu font-bold">Langkah berikutnya</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if !order.is_buyer && order.status === 'ACTIVE'}
    <IsianRupiah label="Ongkir nyata" name="shipping" bind:amount={shipping} />
    <Tombol onclick={() => post('bill', { shipping: shipping ?? 0 })}
      >Terbitkan Tagihan Akhir</Tombol
    >
  {:else if order.is_buyer && order.status === 'BILLED'}
    <Tombol onclick={() => post('bill/approve')}>Setujui tagihan</Tombol>
  {:else if !order.is_buyer && order.status === 'FULFILLING' && !order.is_shipped && order.obligation === 0}
    <Isian label="Kurir" name="courier" bind:value={courier} />
    <Isian label="Nomor resi" name="tracking" bind:value={tracking} />
    <Tombol onclick={() => post('ship', { courier, tracking })}>Catat kirim</Tombol>
  {:else if order.is_buyer && order.is_shipped && !order.is_received}
    <p class="text-kecil">Dikirim lewat {order.courier}, resi {order.tracking}.</p>
    <Tombol onclick={() => post('receive')}>Barang diterima</Tombol>
  {:else if FINAL.has(order.status)}
    <p class="text-kecil text-tinta-redup">Tidak ada langkah lagi untuk pesanan ini.</p>
  {:else}
    <p class="text-kecil text-tinta-redup">Menunggu pihak lain.</p>
  {/if}
  {#if hasDefault}<NyatakanWanprestasi {order} />{/if}
</section>
