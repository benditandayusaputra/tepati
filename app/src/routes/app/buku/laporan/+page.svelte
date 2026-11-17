<script lang="ts">
  import { goto } from '$app/navigation';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import LabaRugi from '#lib/features/buku/LabaRugi.svelte';
  import PilihPeriode from '#lib/features/buku/PilihPeriode.svelte';
  import PosisiKeuangan from '#lib/features/buku/PosisiKeuangan.svelte';
  import { permilLabel } from '#lib/features/buku/period.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();

  function issue() {
    void action.run<{ document_id: string }>({
      method: 'POST',
      path: '/ledger/statements/issue',
      body: { from: data.period.from, to: data.period.to },
      onDone: (result) => goto(`/app/dokumen/${result.document_id}`),
    });
  }
</script>

<svelte:head>
  <title>Laporan keuangan: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Laporan keuangan</h1>
<p class="mt-1 text-tinta-redup">
  Disusun menurut SAK EMKM dari {data.statements.entry_count} jurnal. Rasio terkonfirmasi
  {permilLabel(data.statements.confirmed_ratio_permil)}.
</p>
<PilihPeriode period={data.period} />

<div class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-2">
  <LabaRugi income={data.statements.income} />
  <PosisiKeuangan position={data.statements.position} />
</div>

<section
  aria-labelledby="terbitkan"
  class="mt-6 flex flex-col gap-3 rounded-kartu bg-lembar p-5 shadow-lembar"
>
  <h2 id="terbitkan" class="text-judul-kartu font-bold">Laporan Keuangan resmi</h2>
  <p class="text-kecil text-tinta-redup">
    Laba Rugi, Posisi Keuangan, dan Catatan menjadi satu PDF bernomor dengan kode cek. Anda
    menyatakan laporan ini disusun dari pembukuan usaha Anda di Tepati.
  </p>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Tombol onclick={issue} isBusy={action.isBusy}>Terbitkan Laporan Keuangan</Tombol>
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
