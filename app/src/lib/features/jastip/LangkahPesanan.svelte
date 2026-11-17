<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { JastipOrder } from './types';

  interface Props {
    order: JastipOrder;
  }

  let { order }: Props = $props();
  const action = new ActionState();
  let shipping = $state<number | null>(null);
  let courier = $state('');
  let tracking = $state('');
  let rating = $state(5);
  let comment = $state('');
  let path = $derived(`/jastip/orders/${order.id}`);

  function post(suffix: string, body?: unknown) {
    void action.run({ method: 'POST', path: `${path}/${suffix}`, body });
  }
</script>

<section
  aria-labelledby="langkah"
  class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="langkah" class="text-judul-kartu font-bold">Langkah berikutnya</h2>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  {#if !order.is_buyer && order.status === 'ACTIVE'}
    <IsianRupiah label="Ongkir nyata" name="shipping" bind:amount={shipping} />
    <Tombol onclick={() => post('bill', { shipping: shipping ?? 0 })}
      >Terbitkan Tagihan Akhir</Tombol
    >
  {:else if order.is_buyer && order.status === 'BILLED'}
    <Tombol onclick={() => post('bill/approve')}>Setujui tagihan</Tombol>
  {:else if !order.is_buyer && order.status === 'FULFILLING' && !order.is_shipped}
    <Isian label="Kurir" name="courier" bind:value={courier} />
    <Isian label="Nomor resi" name="tracking" bind:value={tracking} />
    <Tombol onclick={() => post('ship', { courier, tracking })}>Catat kirim</Tombol>
  {:else if order.is_buyer && order.is_shipped && !order.is_received}
    <p class="text-kecil">Dikirim lewat {order.courier}, resi {order.tracking}.</p>
    <Tombol onclick={() => post('receive')}>Barang diterima</Tombol>
  {:else if order.is_buyer && order.status === 'COMPLETED' && !order.review}
    <Isian label="Bintang" name="rating" type="number" min="1" max="5" bind:value={rating} />
    <IsianPanjang label="Ulasan" name="comment" maxlength={500} bind:value={comment} />
    <Tombol onclick={() => post('review', { rating, comment })}>Kirim ulasan</Tombol>
  {:else if order.review}
    <p class="text-kecil">Ulasan {order.review.rating} bintang: {order.review.comment}</p>
  {:else}
    <p class="text-kecil text-tinta-redup">Menunggu pihak lain.</p>
  {/if}
</section>
