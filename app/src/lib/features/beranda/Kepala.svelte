<script lang="ts">
  import Merek from '#lib/ui/Merek.svelte';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  let { isSignedIn = false }: { isSignedIn?: boolean } = $props();

  const SECTIONS = [
    { href: '#cari', label: 'Cari mitra' },
    { href: '#alur', label: 'Alur' },
    { href: '#percaya', label: 'Keamanan' },
    { href: '#siapa', label: 'Untuk siapa' },
  ];
</script>

<div class="sticky top-0 z-20 border-b border-garis-tipis bg-kanvas">
  <header class="wadah flex flex-wrap items-center justify-between gap-4 py-4">
    <Merek />
    <nav aria-label="Utama" class="flex flex-wrap items-center gap-6 text-[15px] font-semibold">
      {#each SECTIONS as section (section.href)}
        <a href={section.href} class="hidden text-tinta-redup no-underline tablet:inline">
          {section.label}
        </a>
      {/each}
      {#if isSignedIn}
        <Tombol href="/app"><Ikon name="beranda" size={18} />Dashboard</Tombol>
      {:else}
        <a href="/masuk" class="text-tinta no-underline">Masuk</a>
        <Tombol href="/daftar">Daftar</Tombol>
      {/if}
    </nav>
  </header>
</div>
