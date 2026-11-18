<script lang="ts">
  import { goto } from '$app/navigation';
  import { accountLabel, cashOptions } from '#lib/features/buku/akun.ts';
  import { QUICK_TYPES } from '#lib/features/buku/labels.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import { optionsOf } from '#lib/features/titip/labels.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  const ACCOUNT_PREFIXES: Record<string, string[]> = {
    MONEY_OUT: ['5', '6', '8', '1401'],
    MONEY_IN: ['4', '7'],
  };

  let { data }: PageProps = $props();
  const action = new ActionState();
  let type = $state('MONEY_OUT');
  let amount = $state<number | null>(null);
  let date = $state('');
  let description = $state('');
  let account = $state('');
  let cashAccount = $state('1101');
  let targetAccount = $state('1102');
  let partnershipID = $state('');
  let accountOptions = $derived(
    data.accounts
      .filter(
        (item) =>
          item.is_active &&
          (ACCOUNT_PREFIXES[type] ?? []).some((prefix) => item.code.startsWith(prefix)),
      )
      .map((item) => ({ value: item.code, label: accountLabel(item) })),
  );
  let cashChoices = $derived(cashOptions(data.accounts));
  let partnerOptions = $derived(
    data.partnerships.map((partnership) => ({
      value: partnership.id,
      label: partnership.partner_name,
    })),
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/ledger/transactions',
      body: {
        type,
        amount: amount ?? 0,
        date: date || data.book.today,
        description,
        account,
        cash_account: cashAccount,
        target_account: targetAccount,
        partnership_id: partnershipID || null,
      },
      onDone: (created) => goto(`/app/buku/jurnal/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Catat transaksi: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Catat transaksi</h1>
<form class="mt-6 flex max-w-lg flex-col gap-4" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <Pilihan label="Jenis" name="type" options={optionsOf(QUICK_TYPES)} bind:value={type} />
  <IsianRupiah label="Jumlah" name="amount" bind:amount />
  <Isian
    label="Tanggal"
    name="date"
    type="date"
    hint="Kosongkan untuk hari ini."
    bind:value={date}
  />
  <Isian label="Keterangan" name="description" required maxlength={300} bind:value={description} />
  {#if accountOptions.length > 0}
    <Pilihan
      label="Untuk"
      name="account"
      placeholder="Pilih akun"
      options={accountOptions}
      bind:value={account}
    />
  {/if}
  <Pilihan label="Kas atau bank" name="cash" options={cashChoices} bind:value={cashAccount} />
  {#if type === 'TRANSFER'}
    <Pilihan label="Pindah ke" name="target" options={cashChoices} bind:value={targetAccount} />
  {/if}
  {#if type === 'MONEY_OUT' && partnerOptions.length > 0}
    <Pilihan
      label="Tandai ke toko mitra"
      name="partnership"
      placeholder="Tidak ditandai"
      options={partnerOptions}
      bind:value={partnershipID}
    />
  {/if}
  <Tombol type="submit" isBusy={action.isBusy}>Simpan transaksi</Tombol>
</form>
