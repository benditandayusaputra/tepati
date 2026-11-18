<script lang="ts">
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { DEPRECIATION_METHODS, TAXPAYER_FORMS } from './labels';
  import type { Book } from './types';

  interface Props {
    book: Book;
  }

  const CAPITALIZATION_DEFAULT = 500000;

  let { book }: Props = $props();
  const action = new ActionState();
  let startedOn = $state('');
  let taxpayerForm = $state('INDIVIDUAL');
  let method = $state('STRAIGHT_LINE');

  function enable(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/book',
      body: {
        started_on: startedOn || `${book.today.slice(0, 7)}-01`,
        taxpayer_form: taxpayerForm,
        depreciation_method: method,
        capitalization_threshold: CAPITALIZATION_DEFAULT,
      },
      success: 'Pembukuan aktif.',
    });
  }
</script>

<form
  class="mt-6 flex max-w-lg flex-col gap-4 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={enable}
>
  <h2 class="text-judul-kartu font-bold">Aktifkan pembukuan</h2>
  <p class="text-kecil text-tinta-redup">
    Jurnal terisi otomatis dari Titipan Masuk, Hitung Sisa, dan Setoran yang tercatat di Tepati
    sejak tanggal mulai.
  </p>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Isian
    label="Tanggal mulai"
    name="started_on"
    type="date"
    hint="Kosongkan untuk memulai dari awal bulan ini."
    bind:value={startedOn}
    error={action.fields.started_on}
  />
  <Pilihan
    label="Bentuk wajib pajak"
    name="taxpayer_form"
    options={optionsOf(TAXPAYER_FORMS)}
    bind:value={taxpayerForm}
  />
  <Pilihan
    label="Metode penyusutan"
    name="method"
    options={optionsOf(DEPRECIATION_METHODS)}
    bind:value={method}
  />
  <Tombol type="submit" isBusy={action.isBusy}>Aktifkan pembukuan</Tombol>
</form>
