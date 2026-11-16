<script lang="ts">
  import Ikon from './Ikon.svelte';
  import { isCurrentItem, type NavItem } from '#lib/features/navigasi/roles.ts';

  interface Props {
    label: string;
    items: NavItem[];
    pathname: string;
  }

  let { label, items, pathname }: Props = $props();
</script>

<nav
  aria-label={label}
  class="fixed inset-x-0 bottom-0 z-10 grid grid-cols-5 border-t border-garis-tipis bg-lembar px-1 pt-1.5 pb-[18px] laptop:inset-y-0 laptop:right-auto laptop:flex laptop:w-60 laptop:flex-col laptop:gap-1 laptop:border-t-0 laptop:border-r laptop:px-3 laptop:pt-24"
>
  {#each items as item (item.href)}
    {@const isCurrent = isCurrentItem(item, pathname)}
    <a
      href={item.href}
      aria-current={isCurrent ? 'page' : undefined}
      class="flex min-h-11 flex-col items-center gap-0.5 rounded-kontrol py-1.5 text-xs no-underline laptop:flex-row laptop:gap-3 laptop:px-3 laptop:text-[15px] {isCurrent
        ? 'font-bold text-karbon laptop:bg-karbon-lembut'
        : 'font-semibold text-tinta-redup'}"
    >
      <Ikon name={item.icon} />
      {item.label}
    </a>
  {/each}
</nav>
