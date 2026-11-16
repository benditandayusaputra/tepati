<script lang="ts">
  import { formatDate } from '#lib/domain/dates.ts';
  import type { Batch } from './types';

  interface Props {
    batches: Batch[];
  }

  let { batches }: Props = $props();

  const STATUS = {
    SAFE: { label: 'Aman', class: 'text-cap-hijau' },
    NEAR_EXPIRY: { label: 'Mendekati kedaluwarsa', class: 'text-cap-kuning' },
    EXPIRED: { label: 'Kedaluwarsa', class: 'text-cap-merah' },
  } as const;
</script>

{#if batches.length === 0}
  <p class="rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada stok titipan di mitra ini.</p>
{:else}
  <div class="overflow-x-auto rounded-kartu bg-lembar p-4 shadow-lembar">
    <table class="w-full text-kecil">
      <caption class="sr-only">Stok per batch</caption>
      <thead>
        <tr class="text-left text-tinta-redup">
          <th scope="col" class="py-1 font-semibold">Produk</th>
          <th scope="col" class="py-1 font-semibold">Titipan</th>
          <th scope="col" class="py-1 font-semibold">Kedaluwarsa</th>
          <th scope="col" class="py-1 text-right font-semibold">Sisa</th>
          <th scope="col" class="py-1 font-semibold">Tanda</th>
        </tr>
      </thead>
      <tbody>
        {#each batches as batch (batch.id)}
          <tr>
            <td class="py-1.5">{batch.product_name}</td>
            <td class="py-1.5 font-mono">{batch.drop_number}</td>
            <td class="py-1.5"
              >{batch.expiry_date ? formatDate(batch.expiry_date) : 'Tanpa tanggal'}</td
            >
            <td class="py-1.5 text-right angka">{batch.remaining} {batch.unit}</td>
            <td class="py-1.5 font-semibold {STATUS[batch.status].class}"
              >{STATUS[batch.status].label}</td
            >
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
