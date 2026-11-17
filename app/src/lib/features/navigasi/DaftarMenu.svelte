<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { NavGroup } from './roles.ts';

  interface Props {
    groups: NavGroup[];
    currentHref: string | undefined;
    isInverse?: boolean;
    onNavigate?: () => void;
  }

  let { groups, currentHref, isInverse = false, onNavigate }: Props = $props();
  const uid = $props.id();

  function itemClass(isCurrent: boolean): string {
    if (isInverse) {
      return isCurrent
        ? 'bg-lembar text-karbon font-bold'
        : 'text-putih font-semibold hover:bg-putih/10 focus-visible:outline-putih';
    }
    return isCurrent
      ? 'bg-karbon-lembut text-karbon font-bold'
      : 'text-tinta font-semibold hover:bg-kanvas';
  }
</script>

<div class="flex flex-col gap-6">
  {#each groups as group, index (group.label)}
    {@const headingID = `${uid}-kelompok-${index}`}
    <div>
      <p
        id={headingID}
        class="px-3 text-kecil font-semibold {isInverse
          ? 'text-karbon-lembut'
          : 'text-tinta-redup'}"
      >
        {group.label}
      </p>
      <ul aria-labelledby={headingID} class="mt-2 flex flex-col gap-1">
        {#each group.items as item (item.href + item.label)}
          {@const isCurrent = item.href === currentHref}
          <li>
            <a
              href={item.href}
              aria-current={isCurrent ? 'page' : undefined}
              class="flex min-h-11 items-center gap-3 rounded-kontrol px-3 text-[15px] no-underline {itemClass(
                isCurrent,
              )}"
              onclick={onNavigate}
            >
              <Ikon name={item.icon} size={20} />
              {item.label}
            </a>
          </li>
        {/each}
      </ul>
    </div>
  {/each}
</div>
