<script lang="ts">
  import type { OrganizationType } from '#lib/features/navigasi/roles.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import type { IconName } from '#lib/ui/ikon.ts';

  interface Props {
    type: OrganizationType;
  }

  let { type }: Props = $props();

  const LINKS: Record<OrganizationType, { label: string; href: string; icon: IconName }[]> = {
    CONSIGNOR: [
      { label: 'Produk', href: '/app/produk', icon: 'kotak' },
      { label: 'Cari toko', href: '/cari/toko', icon: 'toko' },
      { label: 'Ajuan', href: '/app/ajuan', icon: 'perjanjian' },
      { label: 'Stok', href: '/app/stok', icon: 'hitung-sisa' },
      { label: 'Setoran', href: '/app/setoran', icon: 'dompet' },
      { label: 'Pindai', href: '/app/pindai', icon: 'pindai' },
    ],
    STORE: [
      { label: 'Ajuan', href: '/app/ajuan', icon: 'perjanjian' },
      { label: 'Stok', href: '/app/stok', icon: 'hitung-sisa' },
      { label: 'Setoran', href: '/app/setoran', icon: 'dompet' },
      { label: 'Jadwal toko', href: '/app/jadwal', icon: 'kalender' },
      { label: 'Pindai', href: '/app/pindai', icon: 'pindai' },
    ],
    JASTIPER: [],
  };
</script>

{#if LINKS[type].length > 0}
  <nav
    aria-label="Jalan pintas"
    class="mt-6 grid grid-cols-2 gap-3 tablet:grid-cols-3 laptop:grid-cols-6"
  >
    {#each LINKS[type] as link (link.href)}
      <a
        href={link.href}
        class="flex min-h-11 items-center gap-3 rounded-kartu bg-lembar p-3 font-semibold no-underline shadow-lembar transition-[box-shadow,transform] duration-150 hover:shadow-angkat active:translate-y-0 motion-safe:hover:-translate-y-0.5"
      >
        <IkonTile name={link.icon} />
        {link.label}
      </a>
    {/each}
  </nav>
{/if}
