<script lang="ts">
  import AktifkanBuku from '#lib/features/buku/AktifkanBuku.svelte';
  import MenuBuku from '#lib/features/buku/MenuBuku.svelte';
  import RingkasanBuku from '#lib/features/buku/RingkasanBuku.svelte';
  import { summarySentence, taxAdvice } from '#lib/features/buku/ringkasan.ts';
  import KartuSaran from '#lib/features/dasbor/KartuSaran.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Buku: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Buku {data.book.name}</h1>

{#if !data.book.is_active}
  <AktifkanBuku book={data.book} />
{:else if data.summary}
  <p class="mt-1 max-w-[60ch] text-tinta-redup">{summarySentence(data.summary)}</p>
  {#if data.summary.tax_due}
    <div class="mt-4 max-w-xl">
      <KartuSaran advice={taxAdvice(data.summary.tax_due)} />
    </div>
  {/if}
  <RingkasanBuku summary={data.summary} role={data.book.role} />
  <div class="mt-8">
    <MenuBuku role={data.book.role} />
  </div>
{/if}
