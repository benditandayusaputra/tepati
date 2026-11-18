<script lang="ts">
  import { goto } from '$app/navigation';
  import { untrack } from 'svelte';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { SCHEMES } from './labels';
  import type { DeliveryAddress } from '#lib/features/akun/addresses.ts';
  import { addressText, OrderForm, type Quote } from './order-form.svelte';
  import type { PublicSession } from './types';

  interface Props {
    view: PublicSession;
    addresses: DeliveryAddress[];
  }

  let { view, addresses }: Props = $props();
  const form = new OrderForm(() => ({
    items: view.items,
    scheme: view.session.schemes[0] ?? '',
    address: addresses[0] ? addressText(addresses[0]) : '',
  }));
  const OTHER_ADDRESS = 'Tulis alamat lain';
  let savedOptions = $derived([
    ...addresses.map((address) => ({
      value: address.id,
      label: address.label || address.recipient,
    })),
    { value: '', label: OTHER_ADDRESS },
  ]);
  let savedID = $state(untrack(() => addresses[0]?.id ?? ''));

  function pickAddress(id: string) {
    savedID = id;
    const picked = addresses.find((address) => address.id === id);
    form.address = picked ? addressText(picked) : '';
  }
  const quoting = new ActionState();
  const signing = new ActionState();
  let schemes = $derived(
    view.session.schemes.map((value) => ({ value, label: SCHEMES[value] ?? value })),
  );

  function quote() {
    void quoting.run<Quote>({
      method: 'POST',
      path: '/jastip/quote',
      body: form.body(view.session.code),
      onDone: (result) => {
        form.quote = result;
      },
    });
  }

  function sign(event: SubmitEvent) {
    event.preventDefault();
    void signing.run<{ id: string }>({
      method: 'POST',
      path: '/jastip/orders',
      body: form.body(view.session.code),
      onDone: (created) => goto(`/app/jastip/pesanan/${created.id}`),
    });
  }
</script>

<form class="flex flex-col gap-4 rounded-kartu bg-lembar p-5" onsubmit={sign}>
  <h2 class="text-judul-kartu font-bold">Pesan</h2>
  {#each form.lines as line, index (line.itemID)}
    <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
      <Isian
        label="Jumlah {line.name}"
        name="qty-{index}"
        type="number"
        min="0"
        max="100"
        bind:value={line.qty}
      />
      <IsianRupiah label="Batas harga {line.name}" name="cap-{index}" bind:amount={line.cap} />
    </div>
  {/each}
  <Pilihan label="Skema bayar" name="scheme" options={schemes} bind:value={form.scheme} />
  {#if addresses.length > 0}
    <Pilihan
      label="Alamat tersimpan"
      name="saved_address"
      options={savedOptions}
      bind:value={() => savedID, pickAddress}
    />
  {/if}
  <IsianPanjang
    label="Alamat atau titik ketemuan"
    name="address"
    maxlength={300}
    bind:value={form.address}
  />
  {#if quoting.error}<p role="alert" class="font-semibold text-cap-merah">{quoting.error}</p>{/if}
  <Tombol variant="garis" onclick={quote} isBusy={quoting.isBusy}>Hitung perkiraan</Tombol>
  {#if form.quote}
    <dl class="grid grid-cols-[minmax(0,1fr)_auto] gap-1 text-kecil">
      <dt>Perkiraan total</dt>
      <dd class="angka">{formatRupiah(form.quote.total)}</dd>
      <dt>Paling banyak</dt>
      <dd class="font-bold angka">{formatRupiah(form.quote.max)}</dd>
      <dt>Pembayaran awal</dt>
      <dd class="angka">{formatRupiah(form.quote.upfront)}</dd>
    </dl>
    <p class="text-kecil text-tinta-redup">
      Dengan menandatangani, Anda menerima Syarat Sesi jastiper beserta rincian pesanan ini.
    </p>
    {#if signing.error}<p role="alert" class="font-semibold text-cap-merah">{signing.error}</p>{/if}
    <Tombol type="submit" isBusy={signing.isBusy}>Tandatangani Perjanjian Pesanan</Tombol>
  {/if}
</form>

<KonfirmasiIdentitas bind:isOpen={signing.needsStepUp} onConfirmed={() => signing.resume()} />
