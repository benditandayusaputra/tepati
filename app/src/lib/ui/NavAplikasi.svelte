<script lang="ts">
  import Ikon from './Ikon.svelte';
  import type { NavItem } from '#lib/features/navigasi/roles.ts';

  interface Props {
    label: string;
    items: NavItem[];
    currentHref: string | undefined;
    onMore?: () => void;
  }

  let { label, items, currentHref, onMore }: Props = $props();
  const ITEM_CLASS =
    'flex min-h-12 flex-col items-center justify-center gap-0.5 rounded-kontrol py-1 text-xs no-underline';
</script>

<nav
  aria-label={label}
  class="fixed inset-x-0 bottom-0 z-20 grid grid-cols-5 border-t border-garis-tipis bg-lembar px-1 pt-1.5 pb-[max(14px,env(safe-area-inset-bottom))] laptop:hidden"
>
  {#each items as item (item.href)}
    {@const isCurrent = item.href === currentHref}
    <a
      href={item.href}
      aria-current={isCurrent ? 'page' : undefined}
      class="{ITEM_CLASS} {isCurrent ? 'font-bold text-karbon' : 'font-semibold text-tinta-redup'}"
    >
      <span class="rounded-full px-3 py-0.5 {isCurrent ? 'bg-karbon-lembut' : ''}">
        <Ikon name={item.icon} />
      </span>
      {item.label}
    </a>
  {/each}
  <button
    type="button"
    aria-haspopup="dialog"
    class="{ITEM_CLASS} font-semibold text-tinta-redup"
    onclick={onMore}
  >
    <span class="px-3 py-0.5"><Ikon name="lainnya" /></span>
    Lainnya
  </button>
</nav>
