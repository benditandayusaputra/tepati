<script lang="ts">
  import { formatLocalDate } from '#lib/domain/dates.ts';
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import type { Snippet } from 'svelte';
  import { CONFIRMATIONS, ENTRY_KINDS } from './labels';
  import type { JournalEntry } from './types';

  interface Props {
    entry: JournalEntry;
    actions?: Snippet;
  }

  let { entry, actions }: Props = $props();
</script>

<article
  aria-labelledby="jurnal-{entry.id}"
  class="flex flex-col gap-2 rounded-kartu border border-garis-tipis bg-lembar p-4"
>
  <header class="flex flex-wrap items-baseline justify-between gap-2">
    <h2 id="jurnal-{entry.id}" class="font-bold angka">
      <a href="/app/buku/jurnal/{entry.id}" class="underline">{entry.number}</a>
    </h2>
    <span class="text-kecil text-tinta-redup">
      {formatLocalDate(entry.date)}, {ENTRY_KINDS[entry.kind] ?? entry.kind}, {CONFIRMATIONS[
        entry.confirmation
      ] ?? entry.confirmation}
    </span>
  </header>
  <p class="text-kecil">{entry.description}</p>
  <table class="w-full text-kecil">
    <thead>
      <tr class="text-left text-tinta-redup">
        <th scope="col" class="font-semibold">Akun</th>
        <th scope="col" class="pl-3 text-right font-semibold">Debit</th>
        <th scope="col" class="pl-3 text-right font-semibold">Kredit</th>
      </tr>
    </thead>
    <tbody>
      {#each entry.lines as line, index (index)}
        <tr>
          <td>{line.account} {line.account_name}</td>
          <td class="pl-3 text-right angka">{line.debit ? formatRupiah(line.debit) : ''}</td>
          <td class="pl-3 text-right angka">{line.credit ? formatRupiah(line.credit) : ''}</td>
        </tr>
      {/each}
    </tbody>
  </table>
  {#if entry.is_reversed}<p class="text-kecil font-semibold text-cap-merah">Sudah dibalik</p>{/if}
  {@render actions?.()}
</article>
