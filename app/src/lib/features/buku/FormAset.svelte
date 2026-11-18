<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { ASSET_ACCOUNTS, DEPRECIATION_METHODS, PAID_FROM } from './labels';

  interface Props {
    today: string;
  }

  const DEFAULT_MONTHS = 48;

  let { today }: Props = $props();
  const action = new ActionState();
  const preview = new ActionState();
  let name = $state('');
  let account = $state('1503');
  let acquiredOn = $state('');
  let cost = $state<number | null>(null);
  let residual = $state<number | null>(null);
  let months = $state(DEFAULT_MONTHS);
  let method = $state('STRAIGHT_LINE');
  let paidFrom = $state('CASH');
  let schedule = $state<number[]>([]);

  function body() {
    return {
      name,
      account,
      acquired_on: acquiredOn || today,
      cost: cost ?? 0,
      residual: residual ?? 0,
      useful_months: months,
      method,
      paid_from: paidFrom,
    };
  }

  function showSchedule() {
    void preview.run<{ monthly: number[] }>({
      method: 'POST',
      path: '/ledger/assets/preview',
      body: body(),
      onDone: (result) => {
        schedule = result.monthly;
      },
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/assets',
      body: body(),
      success: `${name} dicatat.`,
    });
  }
</script>

<form
  class="flex flex-col gap-3 rounded-kartu border border-garis-tipis bg-lembar p-5"
  onsubmit={submit}
>
  <h2 class="text-judul-kartu font-bold">Tambah aset tetap</h2>
  {#if action.error || preview.error}
    <p role="alert" class="font-semibold text-cap-merah">{action.error || preview.error}</p>
  {/if}
  {#if action.message}<p role="status" class="text-kecil font-semibold">{action.message}</p>{/if}
  <Isian label="Nama aset" name="name" required maxlength={80} bind:value={name} />
  <Pilihan
    label="Kelompok aset"
    name="account"
    options={optionsOf(ASSET_ACCOUNTS)}
    bind:value={account}
  />
  <Isian
    label="Tanggal perolehan"
    name="acquired_on"
    type="date"
    hint="Kosongkan untuk hari ini."
    bind:value={acquiredOn}
  />
  <IsianRupiah label="Harga perolehan" name="cost" bind:amount={cost} error={action.fields.cost} />
  <IsianRupiah label="Nilai residu" name="residual" bind:amount={residual} />
  <Isian label="Masa manfaat (bulan)" name="months" type="number" min="1" bind:value={months} />
  <Pilihan
    label="Metode"
    name="method"
    options={optionsOf(DEPRECIATION_METHODS)}
    bind:value={method}
  />
  <Pilihan
    label="Dibayar dari"
    name="paid_from"
    options={optionsOf(PAID_FROM)}
    bind:value={paidFrom}
  />
  <Tombol variant="garis" onclick={showSchedule} isBusy={preview.isBusy}
    >Lihat jadwal penyusutan</Tombol
  >
  {#if schedule.length > 0}
    <p class="text-kecil">
      Bulan pertama {formatRupiah(schedule[0] ?? 0)}, jumlah {schedule.length} bulan
      {formatRupiah(schedule.reduce((sum, value) => sum + value, 0))}.
    </p>
  {/if}
  <Tombol type="submit" isBusy={action.isBusy}>Simpan aset</Tombol>
</form>
