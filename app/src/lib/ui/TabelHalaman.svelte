<script lang="ts">
  import Tombol from './Tombol.svelte';

  interface Props {
    label: string;
    page: number;
    pageCount: number;
    onChange: (page: number) => void;
  }

  let { label, page, pageCount, onChange }: Props = $props();
  let isFirst = $derived(page <= 1);
  let isLast = $derived(page >= pageCount);

  const EDGE_CLASS = 'aria-disabled:cursor-not-allowed aria-disabled:text-tinta-redup';

  function previous() {
    if (isFirst) return;
    onChange(page - 1);
  }

  function next() {
    if (isLast) return;
    onChange(page + 1);
  }
</script>

<nav aria-label="Halaman {label}" class="flex items-center justify-between gap-3">
  <Tombol
    variant="garis"
    aria-disabled={isFirst ? 'true' : undefined}
    class={EDGE_CLASS}
    onclick={previous}
  >
    Sebelumnya
  </Tombol>
  <p aria-live="polite" class="text-kecil angka">Halaman {page} dari {pageCount}</p>
  <Tombol
    variant="garis"
    aria-disabled={isLast ? 'true' : undefined}
    class={EDGE_CLASS}
    onclick={next}
  >
    Berikutnya
  </Tombol>
</nav>
