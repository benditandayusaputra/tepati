<script lang="ts">
  import { focusableWhenScrollable } from '#lib/ui/focus.ts';
  import { lowestPartnerID, sheetRows, type ProfitRowKind } from './laba-toko';
  import type { PartnerReport } from './types';

  interface Props {
    report: PartnerReport;
    periodLabel: string;
  }

  let { report, periodLabel }: Props = $props();
  let rows = $derived(sheetRows(report));
  let lowestIndex = $derived(
    report.partners.findIndex((partner) => partner.partnership_id === lowestPartnerID(report)),
  );

  const ROW_CLASS: Record<ProfitRowKind, string> = {
    pos: 'font-normal',
    laba: 'border-t border-b-4 border-double border-tinta font-bold',
    margin: 'font-semibold',
  };

  function cellClass(kind: ProfitRowKind, index: number): string {
    if (index !== lowestIndex) return '';
    return kind === 'margin' ? 'bg-karbon-lembut font-semibold text-cap-merah' : 'bg-karbon-lembut';
  }
</script>

<section
  aria-labelledby="judul-laba"
  class="min-w-0 rounded-lembar border border-garis-tipis bg-lembar pt-[22px] pb-[18px]"
>
  <div class="flex flex-wrap items-baseline justify-between gap-2 px-5">
    <h2 id="judul-laba" class="text-judul-kartu font-bold">Laba per toko, {periodLabel}</h2>
    <p class="text-kecil text-tinta-redup">dalam rupiah</p>
  </div>
  <div
    role="group"
    aria-labelledby="judul-laba"
    class="mt-4 overflow-x-auto px-5"
    {@attach focusableWhenScrollable}
  >
    <table class="w-full border-collapse text-kecil">
      <caption class="sr-only">Laba per toko</caption>
      <thead>
        <tr class="text-tinta-redup">
          <th scope="col" class="py-2 pr-3 text-left font-semibold">Pos</th>
          {#each report.partners as partner, index (partner.partnership_id)}
            <th scope="col" class="px-3 py-2 text-right font-semibold {cellClass('pos', index)}">
              {partner.name}
            </th>
          {/each}
          <th scope="col" class="px-3 py-2 text-right font-semibold">Total</th>
        </tr>
      </thead>
      <tbody>
        {#each rows as row (row.label)}
          <tr class={ROW_CLASS[row.kind]}>
            <th scope="row" class="py-2 pr-3 text-left font-sans [font-weight:inherit]"
              >{row.label}</th
            >
            {#each row.values as value, index (index)}
              <td
                class="px-3 py-2 text-right font-mono whitespace-nowrap {cellClass(
                  row.kind,
                  index,
                )}"
              >
                {value}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <p class="mt-3 px-5 text-kecil text-tinta-redup">
    Margin terhadap penjualan titip. Dihitung dari jurnal yang bertanda toko mitra.
  </p>
</section>
