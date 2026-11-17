<script lang="ts">
  import { goto } from '$app/navigation';
  import { ActionState } from '#lib/features/titip/action.svelte.ts';
  import IsianRupiah from '#lib/ui/IsianRupiah.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  const action = new ActionState();
  let amounts = $state<Record<string, number | null>>({});

  function submit(event: SubmitEvent) {
    event.preventDefault();
    const filled = Object.fromEntries(
      Object.entries(amounts).filter((entry): entry is [string, number] => (entry[1] ?? 0) > 0),
    );
    void action.run<{ id: string }>({
      method: 'POST',
      path: '/ledger/opening',
      body: { amounts: filled },
      onDone: (created) => goto(`/app/buku/jurnal/${created.id}`),
    });
  }
</script>

<svelte:head>
  <title>Saldo awal: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Saldo awal</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Isi saldo per {data.book.started_on}. Modal pemilik terisi otomatis sebagai penyeimbang. Akumulasi
  penyusutan diisi sebagai angka positif.
</p>
<form class="mt-6 flex max-w-3xl flex-col gap-4" onsubmit={submit}>
  {#if action.error}<p role="alert" class="font-semibold text-cap-merah">{action.error}</p>{/if}
  <div class="grid grid-cols-[minmax(0,1fr)] gap-3 tablet:grid-cols-2">
    {#each data.accounts as account (account.code)}
      <IsianRupiah
        label="{account.code} {account.name}"
        name="amount-{account.code}"
        bind:amount={
          () => amounts[account.code] ?? null, (value) => (amounts[account.code] = value)
        }
      />
    {/each}
  </div>
  <Tombol type="submit" isBusy={action.isBusy}>Simpan saldo awal</Tombol>
</form>
