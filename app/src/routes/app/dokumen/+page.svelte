<script lang="ts">
  import { STATUS_LABELS } from '#lib/features/dokumen/types.ts';
  import { formatDate } from '#lib/domain/dates.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>Dokumen: Tepati</title>
</svelte:head>

<h1 class="text-judul font-extrabold">Dokumen</h1>
<p class="mt-1 max-w-[60ch] text-tinta-redup">
  Perjanjian, adendum, dan berita acara yang melibatkan usaha Anda.
</p>

{#if data.documents.length === 0}
  <p class="mt-6 rounded-kontrol bg-lembar p-4 text-tinta-redup">Belum ada dokumen.</p>
{:else}
  <ul class="mt-6 grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
    {#each data.documents as document (document.id)}
      <li>
        <a
          href="/app/dokumen/{document.id}"
          class="flex min-h-11 items-center gap-4 rounded-kartu bg-lembar p-4 no-underline shadow-lembar hover:outline-2"
        >
          <IkonTile name="perjanjian" />
          <span class="flex min-w-0 flex-col">
            <span class="font-bold">{document.kind_label}</span>
            <span class="font-mono text-kecil">{document.number}</span>
            <span class="text-kecil text-tinta-redup">
              {STATUS_LABELS[document.status]}, {formatDate(document.created_at)}
            </span>
          </span>
        </a>
      </li>
    {/each}
  </ul>
{/if}
