<script lang="ts">
  import { goto } from '$app/navigation';
  import KonfirmasiIdentitas from '#lib/features/akun/KonfirmasiIdentitas.svelte';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import IsianPanjang from '#lib/ui/IsianPanjang.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PeriodRange } from './period';

  interface Props {
    period: PeriodRange;
  }

  const NOTES_MAX = 1000;

  let { period }: Props = $props();
  const action = new ActionState();
  let notes = $state('');

  function issue() {
    void action.run<{ document_id: string }>({
      method: 'POST',
      path: '/ledger/statements/issue',
      body: { from: period.from, to: period.to, notes },
      onDone: (result) => goto(`/app/dokumen/${result.document_id}`),
    });
  }
</script>

<section
  aria-labelledby="terbitkan"
  class="mt-6 flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
>
  <h2 id="terbitkan" class="text-judul-kartu font-bold">Laporan Keuangan resmi</h2>
  <p class="max-w-[60ch] text-kecil text-tinta-redup">
    Laba Rugi, Posisi Keuangan, dan Catatan menjadi satu PDF bernomor dengan kode cek. Anda
    menyatakan laporan ini disusun dari pembukuan usaha Anda di Tepati.
  </p>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <div class="max-w-2xl">
    <IsianPanjang
      label="Peristiwa penting setelah tanggal laporan"
      name="notes"
      maxlength={NOTES_MAX}
      hint="Boleh kosong. Bila diisi, minimal 20 karakter. Hanya tercetak di PDF."
      error={action.fields.notes}
      bind:value={notes}
    />
  </div>
  <Tombol onclick={issue} isBusy={action.isBusy} class="self-start">
    Terbitkan Laporan Keuangan
  </Tombol>
</section>

<KonfirmasiIdentitas bind:isOpen={action.needsStepUp} onConfirmed={() => action.resume()} />
