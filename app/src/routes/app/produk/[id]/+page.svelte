<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import FormProduk from '#lib/features/titip/FormProduk.svelte';
  import { useConfirmation } from '#lib/ui/konfirmasi.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let product = $derived(data.product);
  const toggle = new ActionState();
  const confirmation = useConfirmation();
  const ARCHIVE_PROMPT = {
    title: 'Arsipkan produk?',
    message: 'Produk tidak tampil di direktori sampai diaktifkan kembali.',
    confirmLabel: 'Arsipkan',
  };

  function change(path: string, method: 'POST' | 'DELETE', success: string) {
    void toggle.run({ method, path: `/products/${product.id}${path}`, success });
  }
</script>

<svelte:head>
  <title>{product.name}: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">{product.name}</h1>
<p class="mt-1 text-tinta-redup">
  <span class="font-mono">{product.sku}</span>, {product.category_name}
</p>

<div
  class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
>
  {#key product.id}
    <FormProduk categories={data.categories} {product} />
  {/key}
  <section
    aria-labelledby="status-produk"
    class="flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
  >
    <h2 id="status-produk" class="text-judul-kartu font-bold">Status</h2>
    {#if toggle.error}
      <p role="alert" class="font-semibold text-cap-merah">{toggle.error}</p>
    {/if}
    {#if product.is_archived}
      <p class="text-kecil">Produk ini diarsipkan dan tidak tampil di direktori.</p>
      <Tombol variant="garis" onclick={() => change('/restore', 'POST', 'Produk aktif lagi.')}
        >Aktifkan kembali</Tombol
      >
    {:else}
      {#if product.is_seeking_stores}
        <Tombol
          variant="garis"
          onclick={() => change('/seeking', 'DELETE', 'Produk tidak lagi mencari toko.')}
          >Berhenti mencari toko</Tombol
        >
      {:else}
        <Tombol
          variant="garis"
          onclick={() => change('/seeking', 'POST', 'Produk tampil sebagai sedang mencari toko.')}
          >Tandai sedang mencari toko</Tombol
        >
      {/if}
      <Tombol
        variant="tolak"
        onclick={() =>
          void confirmation.runAfterConfirm(ARCHIVE_PROMPT, () =>
            change('/archive', 'POST', 'Produk diarsipkan.'),
          )}>Arsipkan</Tombol
      >
    {/if}
    <h3 class="mt-2 font-bold">Kode QR kemasan</h3>
    <p class="text-kecil text-tinta-redup">
      Pembeli yang memindai kode ini membuka halaman produk Anda.
    </p>
    <img
      src="/api/products/{product.id}/qr"
      alt="Kode QR {product.name}"
      class="size-40 self-start rounded-kontrol bg-putih p-2"
    />
    <Tombol variant="garis" href="/api/products/{product.id}/qr" download="qr-{product.sku}.png"
      >Unduh kode QR</Tombol
    >
    <a href={product.public_url} class="text-kecil">Lihat halaman produk</a>
  </section>
</div>
