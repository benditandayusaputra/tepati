<script lang="ts">
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import FormCaraBayar from '#lib/features/usaha/FormCaraBayar.svelte';
  import { PaymentState } from '#lib/features/usaha/payment.svelte.ts';
  import { formatDateTimeInZone } from '#lib/domain/zones.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const payment = new PaymentState();

  const METHOD_LABELS: Record<string, string> = {
    BANK_TRANSFER: 'Transfer bank',
    QRIS: 'QRIS',
    CASH: 'Tunai',
  };
</script>

<svelte:head>
  <title>Cara bayar: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Cara bayar</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Mengubah atau menambah rekening dan QRIS butuh konfirmasi identitas. Cara bayar baru masuk masa
  tenang 24 jam dan pemilik usaha menerima email.
</p>

{#if payment.message}
  <p
    role="status"
    class="mt-3 rounded-kontrol bg-hijau-lembut px-4 py-3 font-semibold text-cap-hijau"
  >
    {payment.message}
  </p>
{/if}
{#if payment.error}
  <p
    role="alert"
    class="mt-3 rounded-kontrol bg-salinan-jual px-4 py-3 font-semibold text-cap-merah"
  >
    {payment.error}
  </p>
{/if}

<div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
  <section aria-labelledby="daftar-cara-bayar">
    <h2 id="daftar-cara-bayar" class="text-judul-kartu font-bold">Tersimpan</h2>
    {#if data.methods.length === 0}
      <div class="mt-3">
        <KeadaanKosong icon="dompet" message="Belum ada cara bayar.">
          <Tombol variant="garis" href="#tambah-cara-bayar">Tambah cara bayar</Tombol>
        </KeadaanKosong>
      </div>
    {:else}
      <ul class="mt-3 flex flex-col gap-3">
        {#each data.methods as method (method.id)}
          <li class="rounded-kartu bg-lembar p-4 shadow-lembar">
            <p class="font-bold">{METHOD_LABELS[method.method]}</p>
            {#if method.method === 'BANK_TRANSFER'}
              <p class="font-mono">{method.bank_name} {method.masked_account}</p>
              <p class="text-kecil">a.n. {method.account_holder}</p>
            {/if}
            {#if method.holder_differs_from_name}
              <p class="mt-1 text-kecil font-semibold text-cap-kuning">
                Nama pemilik rekening berbeda dengan nama usaha.
              </p>
            {/if}
            {#if method.is_cooling && method.cooling_until}
              <p class="mt-1 text-kecil font-semibold text-cap-kuning">
                Masa tenang sampai {formatDateTimeInZone(method.cooling_until, data.timezone)}.
              </p>
            {/if}
            <Tombol
              class="mt-3"
              variant="tolak"
              isBusy={payment.isBusy}
              onclick={() => payment.remove(method.id)}
            >
              Hapus
            </Tombol>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
  <section aria-labelledby="tambah-cara-bayar" class="rounded-kartu bg-lembar p-5 shadow-lembar">
    <h2 id="tambah-cara-bayar" class="mb-4 text-judul-kartu font-bold">Tambah cara bayar</h2>
    <FormCaraBayar {payment} />
  </section>
</div>

<KonfirmasiIdentitas
  bind:isOpen={payment.needsStepUp}
  onConfirmed={() => payment.resumeAfterStepUp()}
/>
