<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import Isian from '#lib/ui/Isian.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { groupAccounts, matchesAccount } from './akun';
  import type { Account } from './types';

  interface Props {
    accounts: Account[];
    onEdit: (account: Account) => void;
  }

  let { accounts, onEdit }: Props = $props();
  let query = $state('');
  let groups = $derived(
    groupAccounts(accounts.filter((account) => matchesAccount(account, query))),
  );
</script>

<div class="mt-6 max-w-md">
  <Isian type="search" name="cari-akun" label="Cari akun" bind:value={query} />
</div>
{#if groups.length === 0}
  <div class="mt-4"><KeadaanKosong message="Tidak ada akun yang cocok dengan pencarian." /></div>
{/if}
<div class="mt-4 grid grid-cols-[minmax(0,1fr)] gap-5 laptop:grid-cols-2">
  {#each groups as group (group.key)}
    <section
      aria-labelledby="kelompok-{group.key}"
      class="rounded-kartu border border-garis-tipis bg-lembar p-4"
    >
      <h2 id="kelompok-{group.key}" class="text-judul-kartu font-bold">{group.label}</h2>
      <ul class="mt-2 flex flex-col divide-y divide-garis-tipis">
        {#each group.accounts as account (account.code)}
          <li class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 py-2.5">
            <span class="flex min-w-0 flex-col">
              <span>
                <span class="text-tinta-redup angka">{account.code}</span>
                <span class="font-semibold">{account.name}</span>
              </span>
              <span class="flex flex-wrap items-center gap-2 text-kecil text-tinta-redup">
                <span class="angka">{formatRupiah(account.balance)}</span>
                {#if !account.is_system}<span>Subakun {account.parent_code}</span>{/if}
                {#if !account.is_active}<Chip label="Nonaktif" />{/if}
              </span>
            </span>
            <span class="flex items-center">
              <Tombol variant="garis" onclick={() => onEdit(account)}>
                Ubah<span class="sr-only"> {account.name}</span>
              </Tombol>
            </span>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</div>
