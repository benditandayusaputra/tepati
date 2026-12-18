<script lang="ts">
  import { page } from '$app/state';
  import KepalaPublik from '#lib/features/publik/KepalaPublik.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import type { LayoutProps } from './$types';

  let { data, children }: LayoutProps = $props();

  const KINDS: { href: string; label: string; icon: IconName }[] = [
    { href: '/cari/toko', label: 'Cari toko', icon: 'toko' },
    { href: '/cari/penitip', label: 'Cari penitip', icon: 'keranjang' },
    { href: '/cari/jastip', label: 'Cari jastip', icon: 'tas' },
  ];
</script>

<KepalaPublik isSignedIn={data.isSignedIn}>
  {#snippet below()}
    <nav aria-label="Jenis mitra" class="wadah flex gap-1 overflow-x-auto pb-2">
      {#each KINDS as kind (kind.href)}
        {@const isCurrent = page.url.pathname === kind.href}
        <a
          href={kind.href}
          aria-current={isCurrent ? 'page' : undefined}
          class="inline-flex min-h-11 flex-none items-center gap-2 rounded-kontrol px-3 text-[15px] font-bold no-underline hp:px-4 {isCurrent
            ? 'bg-karbon text-putih hover:text-putih'
            : 'text-tinta-redup'}"
        >
          <span class="hidden hp:inline-flex"><Ikon name={kind.icon} size={18} /></span>{kind.label}
        </a>
      {/each}
    </nav>
  {/snippet}
</KepalaPublik>
<main class="wadah py-6 laptop:py-8">
  {@render children()}
</main>
