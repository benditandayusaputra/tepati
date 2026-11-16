<script lang="ts">
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let total = $derived(data.holdings.reduce((sum, holding) => sum + holding.units, 0));
</script>

<svelte:head>
  <title>Stok: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Stok titipan</h1>
<p class="mt-1 text-tinta-redup">{total} unit di semua mitra.</p>

{#if data.holdings.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada stok titipan.</p>
{:else}
  <div class="mt-6 overflow-x-auto rounded-kartu bg-lembar p-4 shadow-lembar">
    <table class="w-full text-kecil">
      <caption class="sr-only">Stok gabungan per produk dan mitra</caption>
      <thead>
        <tr class="text-left text-tinta-redup">
          <th scope="col" class="py-1 font-semibold">Produk</th>
          <th scope="col" class="py-1 font-semibold">Mitra</th>
          <th scope="col" class="py-1 text-right font-semibold">Sisa</th>
        </tr>
      </thead>
      <tbody>
        {#each data.holdings as holding (holding.partnership_id + holding.product_id)}
          <tr>
            <td class="py-1.5">{holding.product_name}</td>
            <td class="py-1.5"
              ><a href="/app/mitra/{holding.partnership_id}?tab=stok">{holding.partner_name}</a></td
            >
            <td class="py-1.5 text-right angka">{holding.units} {holding.unit}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
