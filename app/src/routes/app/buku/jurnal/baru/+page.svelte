<script lang="ts">
  import { goto } from '$app/navigation';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import Isian from '#lib/ui/Isian.svelte';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Pilihan from '#lib/ui/Pilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  interface DraftLine {
    account: string;
    debit: number | null;
    credit: number | null;
  }

  const LINE_COUNT = 4;

  let { data }: PageProps = $props();
  const action = new ActionState();
  let date = $state('');
  let description = $state('');
  let lines = $state<DraftLine[]>(
    Array.from({ length: LINE_COUNT }, () => ({ account: '', debit: null, credit: null })),
  );
  let options = $derived(
    data.accounts.map((account) => ({
      value: account.code,
      label: `${account.code} ${account.name}`,
    })),
  );
  let totalDebit = $derived(lines.reduce((sum, line) => sum + (line.debit ?? 0), 0));
  let totalCredit = $derived(lines.reduce((sum, line) => sum + (line.credit ?? 0), 0));

  function submit(event: SubmitEvent) {
    event.preventDefault();
    const filled = lines
      .filter((line) => line.account !== '')
      .map((line) => ({ account: line.account, debit: line.debit ?? 0, credit: line.credit ?? 0 }));
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/ledger/entries',
      body: { date: date || data.book.today, description, lines: filled },
      onDone: (created) => goto(`/app/buku/jurnal/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Jurnal manual: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Jurnal manual</h1>
<form class="mt-6 flex max-w-3xl flex-col gap-4" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    <Isian
      label="Tanggal"
      name="date"
      type="date"
      hint="Kosongkan untuk hari ini."
      bind:value={date}
    />
    <Isian
      label="Keterangan"
      name="description"
      required
      maxlength={300}
      bind:value={description}
    />
  </div>
  {#each lines as line, index (index)}
    <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-3">
      <Pilihan
        label="Akun baris {index + 1}"
        name="account"
        placeholder="Pilih akun"
        {options}
        bind:value={line.account}
      />
      <IsianRupiah label="Debit baris {index + 1}" name="debit" bind:amount={line.debit} />
      <IsianRupiah label="Kredit baris {index + 1}" name="credit" bind:amount={line.credit} />
    </div>
  {/each}
  <p role="status" class="font-semibold">
    Debit {formatRupiah(totalDebit)}, kredit {formatRupiah(totalCredit)}{totalDebit === totalCredit
      ? ', seimbang'
      : ', belum seimbang'}
  </p>
  <Tombol type="submit" isBusy={action.isBusy}>Posting jurnal</Tombol>
</form>
