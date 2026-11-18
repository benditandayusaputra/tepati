<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import type { Region } from '#lib/features/usaha/types.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { MAX_DELIVERY_ADDRESSES, type DeliveryAddress } from './addresses';
  import FormAlamat from './FormAlamat.svelte';
  import ItemAlamat from './ItemAlamat.svelte';

  interface Props {
    addresses: DeliveryAddress[];
    provinces: Region[];
  }

  let { addresses, provinces }: Props = $props();
  const id = $props.id();
  const formID = `${id}-alamat`;
  const action = new ActionState();
  let isOpen = $state(false);
  let isFull = $derived(addresses.length >= MAX_DELIVERY_ADDRESSES);
</script>

<section
  aria-labelledby={id}
  class="flex min-w-0 flex-col gap-4 rounded-kartu bg-lembar p-5 laptop:col-span-2"
>
  <div class="flex flex-wrap items-end justify-between gap-3">
    <div>
      <h2 {id} class="text-judul-kartu font-bold">Alamat kirim</h2>
      <p class="text-kecil text-tinta-redup angka">
        {addresses.length} dari {MAX_DELIVERY_ADDRESSES} alamat. Dipakai saat memesan jastip.
      </p>
    </div>
    {#if addresses.length > 0 && !isFull}
      <Tombol variant="garis" onclick={() => (isOpen = true)}>Tambah alamat</Tombol>
    {/if}
  </div>
  {#if addresses.length === 0}
    <KeadaanKosong
      icon="lokasi"
      message="Belum ada alamat kirim. Simpan alamat supaya pesanan jastip lebih cepat diisi."
    >
      <Tombol variant="garis" onclick={() => (isOpen = true)}>Tambah alamat</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 desktop:grid-cols-3">
      {#each addresses as address (address.id)}
        <ItemAlamat {address} />
      {/each}
    </ul>
  {/if}
  {#if isFull}
    <p class="text-kecil text-tinta-redup">
      Sudah 5 alamat. Hapus salah satu untuk menambah yang baru.
    </p>
  {/if}
</section>

<Dialog title="Tambah alamat kirim" bind:isOpen>
  <FormAlamat {formID} {provinces} {action} onSaved={() => (isOpen = false)} />
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form={formID} isBusy={action.isBusy}>Simpan alamat</Tombol>
  {/snippet}
</Dialog>
