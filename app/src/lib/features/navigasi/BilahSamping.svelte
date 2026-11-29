<script lang="ts">
  import Ikon from '#lib/ui/Ikon.svelte';
  import Merek from '#lib/ui/Merek.svelte';
  import DaftarMenu from './DaftarMenu.svelte';
  import type { NavGroup } from './roles.ts';

  interface Props {
    groups: NavGroup[];
    currentHref: string | undefined;
    workspaceName: string;
    roleLabel: string;
    workspaceHref: string;
  }

  let { groups, currentHref, workspaceName, roleLabel, workspaceHref }: Props = $props();
  let sidebar: HTMLElement | undefined = $state();

  $effect(() => {
    void currentHref;
    sidebar?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: 'nearest' });
  });
</script>

<aside
  bind:this={sidebar}
  class="fixed inset-y-0 left-0 z-20 hidden w-[264px] flex-col overflow-y-auto bg-karbon px-4 pt-6 pb-8 text-putih laptop:flex"
>
  <div class="px-2"><Merek href="/app" isInverse /></div>
  <a
    href={workspaceHref}
    class="mt-6 flex items-center gap-3 rounded-kartu border border-putih/20 bg-putih/10 p-3 text-putih no-underline hover:bg-putih/15 focus-visible:outline-putih"
  >
    <span
      class="flex size-10 flex-none items-center justify-center rounded-ikon bg-lembar text-karbon"
    >
      <Ikon name="toko" size={20} />
    </span>
    <span class="min-w-0 flex-1">
      <span class="block truncate leading-5 font-bold">{workspaceName}</span>
      <span class="block text-kecil text-karbon-lembut">Ruang kerja {roleLabel.toLowerCase()}</span>
    </span>
    <Ikon name="panah-kanan" size={18} />
  </a>
  <nav aria-label="Navigasi utama" class="mt-7">
    <DaftarMenu {groups} {currentHref} isInverse />
  </nav>
</aside>
