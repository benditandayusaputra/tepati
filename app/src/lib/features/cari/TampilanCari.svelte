<script lang="ts">
  import { page } from '$app/state';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import { LIST_VIEW, MAP_VIEW, VIEW_PARAM, hrefWith, viewOf } from './search';
  import type { SearchView } from './types';

  const VIEWS: { key: SearchView; label: string; icon: IconName }[] = [
    { key: LIST_VIEW, label: 'Daftar', icon: 'menu' },
    { key: MAP_VIEW, label: 'Peta', icon: 'lokasi' },
  ];

  let current = $derived(viewOf(page.url));
</script>

<nav
  aria-label="Tampilan hasil"
  class="flex gap-1 rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1"
>
  {#each VIEWS as view (view.key)}
    <a
      href={hrefWith(page.url, { [VIEW_PARAM]: view.key === LIST_VIEW ? null : view.key })}
      aria-current={current === view.key ? 'page' : undefined}
      class="inline-flex min-h-11 flex-1 items-center justify-center gap-2 rounded-[9px] px-4 text-[15px] font-bold no-underline laptop:flex-none {current ===
      view.key
        ? 'bg-karbon text-putih hover:text-putih'
        : 'text-tinta-redup'}"
    >
      <Ikon name={view.icon} size={18} />{view.label}
    </a>
  {/each}
</nav>
