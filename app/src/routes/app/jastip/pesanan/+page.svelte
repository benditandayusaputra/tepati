<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import DaftarPesanan from '#lib/features/jastip/DaftarPesanan.svelte';
  import { buyerRows, incomingRows, type OrderRow } from '#lib/features/jastip/pesanan.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TungguMuat from '#lib/ui/TungguMuat.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const JASTIPER_COPY = {
    title: 'Pesanan masuk',
    intro:
      'Semua pesanan dari semua sesi. Filter menurut status atau sesi, atau cari nomor dan nama pemesan.',
  };
  const BUYER_COPY = {
    title: 'Pesanan saya',
    intro: 'Pesanan jastip Anda, dari yang masih berjalan sampai yang sudah selesai.',
  };
  let copy = $derived(data.isJastiper ? JASTIPER_COPY : BUYER_COPY);

  function sessionOptions(rows: OrderRow[]): { value: string; label: string }[] {
    const titles = new Map(rows.map((row) => [row.sessionID, row.title]));
    return [...titles].map(([value, label]) => ({ value, label }));
  }
</script>

<svelte:head>
  <title>{copy.title}: Tepati</title>
</svelte:head>

<KepalaHalaman
  title={copy.title}
  icon="keranjang"
  illustration="IL-10"
  tone="jastip"
  description={copy.intro}
/>

<div class="mt-6 flex flex-col gap-6">
  <TungguMuat data={data.page} label="Memuat pesanan">
    {#snippet children({ incoming, mine })}
      {@const ownRows = buyerRows(mine, data.timezone)}
      {#if data.isJastiper}
        {@const rows = incomingRows(incoming, data.timezone)}
        <DaftarPesanan
          caption="Pesanan masuk"
          {rows}
          searchLabel="Cari nomor, pemesan, atau sesi"
          sessions={sessionOptions(rows)}
          emptyMessage="Belum ada pesanan masuk."
        >
          {#snippet empty()}
            <KeadaanKosong message="Belum ada pesanan masuk.">
              <Tombol variant="garis" href="/app/jastip/sesi">Lihat sesi</Tombol>
            </KeadaanKosong>
          {/snippet}
        </DaftarPesanan>
        {#if ownRows.length > 0}
          <section aria-labelledby="pesanan-pemesan" class="flex flex-col gap-3">
            <h2 id="pesanan-pemesan" class="text-judul-kartu font-bold">
              Pesanan saya sebagai pemesan
            </h2>
            <DaftarPesanan
              caption="Pesanan saya"
              rows={ownRows}
              searchLabel="Cari nomor, jastiper, atau sesi"
              emptyMessage="Belum ada pesanan."
            />
          </section>
        {/if}
      {:else}
        <DaftarPesanan
          caption="Pesanan saya"
          rows={ownRows}
          searchLabel="Cari nomor, jastiper, atau sesi"
          emptyMessage="Belum ada pesanan."
        >
          {#snippet empty()}
            <KeadaanKosong illustration="IL-10" message="Belum ada pesanan.">
              <Tombol href="/jastip">Cari sesi jastip</Tombol>
            </KeadaanKosong>
          {/snippet}
        </DaftarPesanan>
      {/if}
    {/snippet}
  </TungguMuat>
</div>
