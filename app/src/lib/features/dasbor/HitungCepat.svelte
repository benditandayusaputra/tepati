<script lang="ts">
  import { formatThousands } from '#lib/domain/rupiah.ts';
  import type { PartnershipSummary } from '#lib/features/titip/types.ts';
  import { LABELS, quickCountLabel, shelfLabel } from './labels';

  interface Props {
    partnerships: PartnershipSummary[];
  }

  let { partnerships }: Props = $props();

  const id = $props.id();
</script>

{#if partnerships.length > 0}
  <section aria-labelledby="{id}-judul" class="flex flex-col gap-3">
    <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.quickCount}</h2>
    <ul class="flex flex-col gap-2">
      {#each partnerships as partnership (partnership.id)}
        <li>
          <a
            href="/app/hitung/baru?mitra={partnership.id}"
            class="flex min-h-11 items-center justify-between gap-3 rounded-kontrol bg-lembar p-3.5 no-underline"
          >
            <span class="font-semibold">{quickCountLabel(partnership.partner_name)}</span>
            <span class="text-kecil text-tinta-redup angka">
              {shelfLabel(formatThousands(partnership.stock_units))}
            </span>
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
