<script lang="ts">
  import { formatRupiah } from '#lib/domain/rupiah.ts';
  import { focusableWhenScrollable } from '#lib/ui/focus.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import type { Snippet } from 'svelte';
  import { COMPARE_HEADERS } from './labels-keuangan';
  import type { LineKind, StatementLine } from './lembar-keuangan';

  interface Props {
    title: string;
    caption: string;
    icon: IconName;
    lines: StatementLine[];
    headers: { current: string; previous: string | null };
    children?: Snippet;
  }

  let { title, caption, icon, lines, headers, children }: Props = $props();

  const id = $props.id();
  const ICON_SIZE = 21;
  const ROW: Record<Exclude<LineKind, 'bagian'>, string> = {
    pos: '',
    subjumlah: 'border-t border-garis-tipis font-semibold',
    jumlah: 'border-y-2 border-tinta bg-karbon-lembut text-isi font-extrabold',
  };
  const LABEL: Record<Exclude<LineKind, 'bagian'>, string> = {
    pos: 'pl-2 hp:pl-4 font-normal',
    subjumlah: 'font-semibold',
    jumlah: 'font-extrabold',
  };
  const HEADER_CELL = 'py-2 pl-2 hp:pl-3 text-right font-semibold';
  const CELL = 'py-2 pl-2 hp:pl-3 text-right whitespace-nowrap angka';

  let hasPrevious = $derived(headers.previous !== null);
  let columnCount = $derived(hasPrevious ? 3 : 2);
</script>

<section
  aria-labelledby="{id}-judul"
  class="flex min-w-0 flex-col overflow-hidden rounded-kartu bg-lembar shadow-md shadow-tinta/10 print:break-inside-avoid print:shadow-none"
>
  <header class="flex items-center gap-3 bg-karbon-lembut px-4 py-3.5 laptop:px-5">
    <span
      class="flex size-10 flex-none items-center justify-center rounded-ikon bg-lembar text-karbon"
    >
      <Ikon name={icon} size={ICON_SIZE} />
    </span>
    <div class="min-w-0">
      <h2 id="{id}-judul" class="text-judul-kartu font-bold">{title}</h2>
      <p class="text-kecil text-tinta-redup">{caption}</p>
    </div>
  </header>
  <div class="flex flex-col gap-3 px-4 pt-2 pb-4 laptop:px-5 laptop:pb-5">
    <div
      role="group"
      aria-labelledby="{id}-judul"
      class="overflow-x-auto"
      {@attach focusableWhenScrollable}
    >
      <table class="w-full text-kecil">
        <caption class="sr-only">{title}, {caption}</caption>
        <thead>
          <tr class="border-b border-garis-tipis text-tinta-redup">
            <th scope="col" class="py-2 text-left font-semibold">{COMPARE_HEADERS.item}</th>
            <th scope="col" class={HEADER_CELL}>{headers.current}</th>
            {#if headers.previous !== null}
              <th scope="col" class={HEADER_CELL}>{headers.previous}</th>
            {/if}
          </tr>
        </thead>
        <tbody>
          {#each lines as line, index (index)}
            {#if line.kind === 'bagian'}
              <tr>
                <th scope="colgroup" colspan={columnCount} class="pt-4 pb-1 text-left text-karbon">
                  {line.label}
                </th>
              </tr>
            {:else}
              <tr class={ROW[line.kind]}>
                <th scope="row" class="py-2 text-left {LABEL[line.kind]}">{line.label}</th>
                <td class={CELL}>{formatRupiah(line.amount ?? 0)}</td>
                {#if hasPrevious}
                  <td class="{CELL} text-tinta-redup">
                    {line.previous === null ? '' : formatRupiah(line.previous)}
                  </td>
                {/if}
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
    </div>
    {@render children?.()}
  </div>
</section>
