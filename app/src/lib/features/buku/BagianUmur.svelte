<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import Tabel from '#lib/ui/Tabel.svelte';
  import type { KpiTone } from '#lib/ui/types.ts';
  import { AGING_PAGE_SIZE } from './riwayat';
  import type { AgingAccount } from './types-laporan';
  import { agingColumns, agingRows, partyLabelOf } from './umur';

  interface Props {
    account: AgingAccount;
    labels: string[];
  }

  let { account, labels }: Props = $props();
  const id = $props.id();

  const WARNING_BUCKET = 2;
  const DANGER_BUCKET = 3;

  function toneOf(index: number, amount: number): KpiTone {
    if (amount <= 0) return 'umum';
    if (index === DANGER_BUCKET) return 'bahaya';
    return index === WARNING_BUCKET ? 'peringatan' : 'umum';
  }
</script>

<section aria-labelledby="{id}-judul" class="rounded-kartu border border-garis-tipis bg-lembar p-4">
  <h2 id="{id}-judul" class="text-judul-kartu font-bold">{account.code} {account.name}</h2>
  <dl class="mt-3 grid grid-cols-2 gap-2.5 desktop:grid-cols-4">
    {#each account.buckets as amount, index (index)}
      <KartuKpi
        label={labels[index] ?? ''}
        value={formatRupiah(amount)}
        tone={toneOf(index, amount)}
        caption={toneOf(index, amount) === 'umum' ? undefined : 'Perlu perhatian'}
      />
    {/each}
  </dl>
  <div class="mt-4">
    <Tabel
      caption="Umur {account.name}"
      columns={agingColumns(labels, partyLabelOf(account))}
      rows={agingRows(account)}
      isSearchable
      searchLabel="Cari mitra atau pesanan"
      pageSize={AGING_PAGE_SIZE}
      initialSort={{ key: 'jumlah', direction: 'descending' }}
    />
  </div>
</section>
