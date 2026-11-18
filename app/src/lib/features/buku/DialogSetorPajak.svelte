<script lang="ts">
  import { formatLocalMonth } from '#lib/domain/dates.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Dialog from '#lib/ui/Dialog.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { AccountOption } from './akun';
  import type { TaxMonth } from './types-laporan';

  interface Props {
    month: TaxMonth;
    cashOptions: AccountOption[];
    today: string;
    isOpen: boolean;
    onDone: (message: string) => void;
  }

  const NTPN_LENGTH = 16;
  const DEFAULT_CASH = '1101';

  let { month, cashOptions, today, isOpen = $bindable(), onDone }: Props = $props();
  const action = new ActionState();
  let label = $derived(formatLocalMonth(month.month));
  let paidOn = $derived(today);
  let amount = $derived<number | null>(month.tax);
  let ntpn = $state('');
  let cashAccount = $state(DEFAULT_CASH);

  function save(event: SubmitEvent) {
    event.preventDefault();
    void action.run({
      method: 'POST',
      path: '/ledger/tax/payments',
      body: {
        month: month.month,
        paid_on: paidOn,
        amount: amount ?? 0,
        ntpn,
        cash_account: cashAccount,
      },
      onDone: () => {
        isOpen = false;
        ntpn = '';
        onDone(`Setor PPh final ${label} dicatat.`);
      },
    });
  }
</script>

<Dialog title="Catat setor PPh final {label}" bind:isOpen>
  <form id="setor-pajak" class="mt-4 flex flex-col gap-4" onsubmit={save}>
    {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
    <Isian
      label="Tanggal setor"
      name="paid_on"
      type="date"
      max={today}
      required
      error={action.fields.paid_on}
      bind:value={paidOn}
    />
    <IsianRupiah label="Jumlah disetor" name="amount" error={action.fields.amount} bind:amount />
    <Isian
      label="NTPN"
      name="ntpn"
      required
      maxlength={NTPN_LENGTH}
      autocapitalize="characters"
      hint="16 huruf atau angka di bukti setor dari bank atau kantor pos."
      error={action.fields.ntpn}
      bind:value={ntpn}
    />
    <Pilihan
      label="Dibayar dari"
      name="cash_account"
      options={cashOptions}
      error={action.fields.cash_account}
      bind:value={cashAccount}
    />
    <p class="text-kecil text-tinta-redup">
      Selisih antara jumlah disetor dan perkiraan dibukukan ke beban pajak.
    </p>
  </form>
  {#snippet actions()}
    <Tombol variant="garis" onclick={() => (isOpen = false)}>Batal</Tombol>
    <Tombol type="submit" form="setor-pajak" isBusy={action.isBusy}>Simpan setor</Tombol>
  {/snippet}
</Dialog>
