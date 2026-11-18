<script lang="ts">
  import type { Book } from '#lib/features/buku/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { LABELS } from './labels';

  interface Props {
    book: Book | null;
  }

  let { book }: Props = $props();

  const id = $props.id();
</script>

{#if book === null}
  <KeadaanKosong icon="buku" message={LABELS.bookUnavailable} />
{:else if book.is_active}
  <section
    aria-labelledby="{id}-judul"
    class="flex flex-col items-start gap-3 rounded-kartu bg-lembar p-4 shadow-lembar laptop:p-5"
  >
    <h2 id="{id}-judul" class="text-judul-kartu font-bold">{LABELS.bookTitle}</h2>
    <p>{LABELS.bookActive}</p>
    <Tombol href="/app/buku/laporan">{LABELS.bookOpen}</Tombol>
  </section>
{:else}
  <KeadaanKosong illustration="IL-08" message={LABELS.bookInactive}>
    <Tombol href="/app/buku">{LABELS.bookEnable}</Tombol>
  </KeadaanKosong>
{/if}
