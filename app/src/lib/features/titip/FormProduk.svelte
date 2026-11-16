<script lang="ts">
  import { goto } from '$app/navigation';
  import AmbilFoto from '#lib/features/berkas/AmbilFoto.svelte';
  import type { Category } from '#lib/features/usaha/types.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ActionState } from './action.svelte';
  import type { Product } from './types';

  interface Props {
    categories: Category[];
    product?: Product;
  }

  let { categories, product }: Props = $props();
  const action = new ActionState();
  const initial = (() => product)();
  let draft = $state({
    name: initial?.name ?? '',
    sku: initial?.sku ?? '',
    category_code: initial?.category_code ?? '',
    unit: initial?.unit ?? 'bungkus',
    description: initial?.description ?? '',
    composition: initial?.composition ?? '',
    net_content: initial?.net_content ?? '',
    photo_file_id: initial?.photo_file_id ?? null,
    suggested_retail_price: initial?.suggested_retail_price ?? null,
    suggested_deposit_price: initial?.suggested_deposit_price ?? null,
    shelf_life_days: initial?.shelf_life_days ?? null,
  });

  let options = $derived(
    categories.map((category) => ({ value: category.code, label: category.name })),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    const body = {
      ...draft,
      shelf_life_days: draft.shelf_life_days === null ? null : Number(draft.shelf_life_days),
    };
    void action.run<Product>({
      method: initial ? 'PUT' : 'POST',
      path: initial ? `/products/${initial.id}` : '/products',
      body,
      success: 'Produk tersimpan.',
      onDone: (saved) => (initial ? undefined : goto(`/app/produk/${saved.id}`)),
    });
  }
</script>

<form class="flex max-w-[720px] flex-col gap-4" onsubmit={submit}>
  <div class="grid grid-cols-[minmax(0,1fr)] gap-4 tablet:grid-cols-2">
    <Isian
      label="Nama produk"
      name="name"
      required
      bind:value={draft.name}
      error={action.fields.name}
    />
    <Isian
      label="SKU"
      name="sku"
      hint="Kosongkan untuk dibuat otomatis."
      bind:value={draft.sku}
      error={action.fields.sku}
    />
    <Pilihan
      label="Kategori"
      name="category_code"
      {options}
      placeholder="Pilih kategori"
      bind:value={draft.category_code}
      error={action.fields.category_code}
    />
    <Isian label="Satuan" name="unit" required bind:value={draft.unit} error={action.fields.unit} />
    <IsianRupiah
      label="Harga jual saran"
      name="suggested_retail_price"
      bind:amount={draft.suggested_retail_price}
      error={action.fields.suggested_retail_price}
    />
    <IsianRupiah
      label="Harga setor saran"
      name="suggested_deposit_price"
      bind:amount={draft.suggested_deposit_price}
      error={action.fields.suggested_deposit_price}
    />
    <Isian
      label="Masa simpan (hari)"
      name="shelf_life_days"
      type="number"
      min="1"
      bind:value={draft.shelf_life_days}
      error={action.fields.shelf_life_days}
    />
    <Isian
      label="Isi bersih"
      name="net_content"
      bind:value={draft.net_content}
      error={action.fields.net_content}
    />
  </div>
  <IsianPanjang
    label="Deskripsi"
    name="description"
    maxlength={500}
    bind:value={draft.description}
  />
  <IsianPanjang
    label="Komposisi"
    name="composition"
    maxlength={500}
    bind:value={draft.composition}
  />
  <AmbilFoto
    label={draft.photo_file_id ? 'Ganti foto produk' : 'Unggah foto produk'}
    purpose="PRODUCT_PHOTO"
    onUploaded={(id) => (draft.photo_file_id = id)}
  />
  {#if action.message}
    <p role="status" class="font-semibold text-cap-hijau">{action.message}</p>
  {/if}
  {#if action.error}
    <p role="alert" class="font-semibold text-cap-merah">{action.error}</p>
  {/if}
  <Tombol type="submit" isBusy={action.isBusy}>Simpan produk</Tombol>
</form>
