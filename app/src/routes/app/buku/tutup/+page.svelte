<script lang="ts">
  import { formatLocalMonth } from '#lib/domain/dates.ts';
  import DaftarCekTutup from '#lib/features/buku/DaftarCekTutup.svelte';
  import DialogBukaPeriode from '#lib/features/buku/DialogBukaPeriode.svelte';
  import { PERIOD_COLUMNS, periodRows } from '#lib/features/buku/periode.ts';
  import { MONTHS_PAGE_SIZE } from '#lib/features/buku/riwayat.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import { announceToast } from '#lib/ui/toast.svelte.ts';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let periods = $derived(data.periods);
  let label = $derived(formatLocalMonth(periods.month));
  let isReopening = $state(false);

  function close() {
    void action.run({
      method: 'POST',
      path: '/ledger/periods',
      body: { month: periods.month },
      success: `Periode ${label} ditutup.`,
    });
  }
</script>

<svelte:head>
  <title>Tutup buku: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Tutup buku</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Periode yang ditutup tidak menerima jurnal baru. Peristiwa yang datang kemudian dibukukan di hari
  pertama periode terbuka.
</p>
<form method="GET" class="mt-4 flex flex-wrap items-end gap-3">
  <Isian label="Bulan" name="bulan" type="month" value={periods.month} />
  <Tombol type="submit" variant="garis">Tampilkan</Tombol>
</form>
{#if action.error}<p role="alert" class="mt-3 font-semibold text-cap-merah">{action.error}</p>{/if}

<div
  class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-6 laptop:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]"
>
  <div class="flex flex-col gap-4 rounded-kartu border border-garis-tipis bg-lembar p-5">
    <DaftarCekTutup checks={periods.checklist} monthLabel={label} />
    {#if periods.is_closed}
      <p class="text-kecil font-semibold">Periode ini sudah ditutup.</p>
    {:else if periods.can_close}
      <Tombol onclick={close} isBusy={action.isBusy} class="self-start">Tutup buku {label}</Tombol>
    {:else}
      <p class="text-kecil text-tinta-redup">Selesaikan butir yang belum beres dulu.</p>
    {/if}
  </div>
  <section aria-labelledby="periode-tertutup" class="flex flex-col gap-3">
    <h2 id="periode-tertutup" class="text-judul-kartu font-bold">Periode yang sudah ditutup</h2>
    {#if periods.last_closed}
      {@const lastLabel = formatLocalMonth(periods.last_closed)}
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-kontrol bg-lembar p-4">
        <p>Periode tertutup terakhir: <span class="font-semibold">{lastLabel}</span></p>
        <Tombol variant="garis" onclick={() => (isReopening = true)}>
          Buka kembali<span class="sr-only"> {lastLabel}</span>
        </Tombol>
      </div>
      <DialogBukaPeriode
        month={periods.last_closed}
        monthLabel={lastLabel}
        bind:isOpen={isReopening}
        onDone={(text) => announceToast({ tone: 'berhasil', message: text })}
      />
    {/if}
    {#if periods.periods.length === 0}
      <KeadaanKosong message="Belum ada periode yang ditutup." />
    {:else}
      <Tabel
        caption="Periode tertutup"
        columns={PERIOD_COLUMNS}
        rows={periodRows(periods.periods, data.book.timezone)}
        pageSize={MONTHS_PAGE_SIZE}
      />
    {/if}
  </section>
</div>
