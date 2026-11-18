<script lang="ts">
  import Merek from '#lib/ui/Merek.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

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
      <a href="/masuk" class="text-tinta no-underline">Masuk</a>
      <Tombol href="/daftar">Daftar</Tombol>
    </nav>
  </header>
</div>
