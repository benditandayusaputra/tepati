<script lang="ts">
  interface Props {
    currentHref: '/app/hitung' | '/app/setoran';
  }

  let { currentHref }: Props = $props();

  const TABS = [
    { href: '/app/hitung', label: 'Hitung sisa' },
    { href: '/app/setoran', label: 'Setoran' },
  ];
</script>

<nav
  aria-label="Hitung sisa dan setoran"
  class="flex gap-1 overflow-x-auto rounded-ikon border-[1.5px] border-garis-tipis bg-lembar p-1.5"
>
  {#each TABS as tab (tab.href)}
    {@const isCurrent = tab.href === currentHref}
    <a
      href={tab.href}
      aria-current={isCurrent ? 'page' : undefined}
      class="inline-flex min-h-11 shrink-0 items-center rounded-[9px] px-5 text-[15px] font-bold whitespace-nowrap no-underline {isCurrent
        ? 'bg-karbon text-putih'
        : 'text-tinta-redup'}"
    >
      {tab.label}
    </a>
  {/each}
</nav>
