<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import FormProdukAjuan from '#lib/features/titip/FormProdukAjuan.svelte';
  import FormSyarat from '#lib/features/titip/FormSyarat.svelte';
  import PratinjauPerjanjian from '#lib/features/titip/PratinjauPerjanjian.svelte';
  import { ProposalForm, itemsFromProducts } from '#lib/features/titip/proposal.svelte.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const form = new ProposalForm(() => ({ items: itemsFromProducts(data.products) }));

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void form.submit(data.storeID);
  }
</script>

<svelte:head>
  <title>Ajukan kerja sama: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Ajukan kerja sama ke {data.storeName}</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Mengirim ajuan berarti menandatangani penawaran. Toko bisa menerima, menawar, atau menolak.
</p>

{#if data.products.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4">
    Tambahkan produk dulu sebelum mengajukan kerja sama. <a href="/app/produk/baru">Tambah produk</a
    >
  </p>
{:else}
  <form
    class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
    onsubmit={submit}
  >
    <div class="flex flex-col gap-6">
      <FormProdukAjuan
        bind:items={form.items}
        errors={form.action.fields}
        unitCosts={data.unitCosts}
        targetBps={data.targetBps}
      />
      <FormSyarat bind:terms={form.terms} errors={form.action.fields} />
      <IsianPanjang
        label="Pesan pengantar"
        name="message"
        maxlength={500}
        bind:value={form.message}
        error={form.action.fields.message}
      />
    </div>
    <div class="flex flex-col gap-4">
      <Tombol variant="garis" onclick={() => form.showPreview(data.storeID)}
        >Pratinjau perjanjian</Tombol
      >
      {#if form.previewError}
        <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.previewError}</p>
      {/if}
      {#if form.preview}
        <PratinjauPerjanjian text={form.preview} />
      {/if}
      {#if form.action.error}
        <p role="alert" class="text-kecil font-semibold text-cap-merah">{form.action.error}</p>
      {/if}
      <Tombol type="submit" variant="setuju" isBusy={form.action.isBusy}
        >Tandatangani dan kirim</Tombol
      >
    </div>
  </form>
{/if}

<KonfirmasiIdentitas
  bind:isOpen={form.action.needsStepUp}
  onConfirmed={() => form.action.resume()}
/>
