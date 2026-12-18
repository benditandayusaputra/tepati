<script lang="ts">
  import { INBOX_FILTERS, inboxHref, type InboxFilter } from './inbox';

  interface Props {
    selected: InboxFilter;
    unread: number;
  }

  let { selected, unread }: Props = $props();
</script>

<nav aria-label="Filter pemberitahuan">
  <ul
    class="flex w-fit max-w-full gap-1 overflow-x-auto rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1"
  >
    {#each INBOX_FILTERS as filter (filter.key)}
      <li>
        <a
          href={inboxHref(filter.key)}
          aria-current={filter.key === selected ? 'page' : undefined}
          class="inline-flex min-h-11 items-center gap-2 rounded-[9px] px-3 text-[15px] font-bold whitespace-nowrap no-underline hp:px-4 {filter.key ===
          selected
            ? 'bg-karbon text-putih'
            : 'text-tinta-redup'}"
        >
          {filter.label}{#if filter.key === 'belum-dibaca' && unread > 0}<span class="angka"
              >{unread}</span
            >{/if}
        </a>
      </li>
    {/each}
  </ul>
</nav>
