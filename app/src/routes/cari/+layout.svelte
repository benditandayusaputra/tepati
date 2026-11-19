<script lang="ts">
  import { afterNavigate } from '$app/navigation';
  import { page } from '$app/state';
  import { homeHrefOf, isSameOriginReferrer } from '#lib/features/cari/search.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { LayoutProps } from './$types';

  let { data, children }: LayoutProps = $props();

  const KINDS: { href: string; label: string; icon: IconName }[] = [
    { href: '/cari/toko', label: 'Cari toko', icon: 'toko' },
    { href: '/cari/penitip', label: 'Cari penitip', icon: 'keranjang' },
    { href: '/cari/jastip', label: 'Cari jastip', icon: 'tas' },
  ];

  let hasPrevious = $state(false);

  afterNavigate(({ from }) => {
    hasPrevious ||= Boolean(from) || isSameOriginReferrer(document.referrer, location.origin);
  });

  function goBack(event: MouseEvent) {
    if (!hasPrevious) return;
    event.preventDefault();
    history.back();
  }

  let loginHref = $derived(`/masuk?ke=${encodeURIComponent(page.url.pathname + page.url.search)}`);
</script>

<div class="sticky top-0 z-20 border-b border-garis-tipis bg-kanvas">
  <header class="wadah flex flex-wrap items-center justify-between gap-3 py-3">
    <div class="flex items-center gap-1">
      <a
        href={homeHrefOf(data.isSignedIn)}
        aria-label="Kembali ke halaman sebelumnya"
        onclick={goBack}
        class="-ml-3 inline-grid min-h-11 min-w-11 place-items-center rounded-kontrol text-tinta no-underline"
      >
        <Ikon name="kembali" size={24} />
      </a>
      <Merek href="/" />
    </div>
    <nav aria-label="Akun" class="flex items-center gap-4 text-[15px] font-semibold">
      {#if data.isSignedIn}
        <Tombol href="/app"><Ikon name="beranda" size={18} />Dashboard</Tombol>
      {:else}
        <a href={loginHref} class="text-tinta no-underline">Masuk</a>
        <Tombol href="/daftar">Daftar</Tombol>
      {/if}
    </nav>
  </header>
  <nav aria-label="Jenis mitra" class="wadah flex gap-1 overflow-x-auto pb-2">
    {#each KINDS as kind (kind.href)}
      {@const isCurrent = page.url.pathname === kind.href}
      <a
        href={kind.href}
        aria-current={isCurrent ? 'page' : undefined}
        class="inline-flex min-h-11 flex-none items-center gap-2 rounded-kontrol px-4 text-[15px] font-bold no-underline {isCurrent
          ? 'bg-karbon text-putih hover:text-putih'
          : 'text-tinta-redup'}"
      >
        <Ikon name={kind.icon} size={18} />{kind.label}
      </a>
    {/each}
  </nav>
</div>
<main class="wadah py-6 laptop:py-8">
  {@render children()}
</main>
