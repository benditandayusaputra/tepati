<script lang="ts">
  import type { PartnershipSummary } from '#lib/features/titip/types.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';

  interface Props {
    partnerships: PartnershipSummary[];
  }

  let { partnerships }: Props = $props();
  let active = $derived(partnerships.filter((partnership) => partnership.status === 'ACTIVE'));
</script>

<section aria-labelledby="mitra-antar" class="flex flex-col gap-3">
  <h2 id="mitra-antar" class="text-judul-kartu font-bold">Toko mitra</h2>
  {#if active.length === 0}
    <KeadaanKosong message="Belum ada mitra aktif." icon="mitra">
      <Tombol href="/cari/toko">Cari toko</Tombol>
    </KeadaanKosong>
  {:else}
    <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 laptop:grid-cols-2">
      {#each active as partnership (partnership.id)}
        <li class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar">
          <a href="/app/jadwal/toko/{partnership.partner_org_id}" class="font-bold"
            >{partnership.partner_name}</a
          >
          <div class="grid grid-cols-[minmax(0,1fr)] gap-2 tablet:grid-cols-3">
            <Tombol href="/app/antar/rencana?mitra={partnership.id}" variant="garis"
              >Ajukan rencana antar</Tombol
            >
            <Tombol href="/app/titipan/surat-jalan?mitra={partnership.id}">Buat Surat Jalan</Tombol>
            <Tombol href="/app/antar/gagal/baru?mitra={partnership.id}" variant="tolak"
              >Catat antar gagal</Tombol
            >
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</section>
