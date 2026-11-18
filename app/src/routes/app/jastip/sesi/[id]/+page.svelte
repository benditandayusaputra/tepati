<script lang="ts">
  import { formatDateInZone, formatTimeInZone } from '#lib/domain/zones.ts';
  import AksiSesi from '#lib/features/jastip/AksiSesi.svelte';
  import BagikanTautan from '#lib/features/jastip/BagikanTautan.svelte';
  import DaftarKatalog from '#lib/features/jastip/DaftarKatalog.svelte';
  import DaftarPesanan from '#lib/features/jastip/DaftarPesanan.svelte';
  import FormBarang from '#lib/features/jastip/FormBarang.svelte';
  import { SESSION_STATUS, trustLabel } from '#lib/features/jastip/labels.ts';
  import { sessionOrderRows } from '#lib/features/jastip/pesanan.ts';
  import Chip from '#lib/ui/Chip.svelte';
  import KartuKpi from '#lib/ui/KartuKpi.svelte';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();
  let detail = $derived(data.detail);
  let session = $derived(detail.session);
  let isDraft = $derived(session.status === 'DRAFT');
  let canAddItems = $derived(isDraft || session.status === 'OPEN');
  let rows = $derived(sessionOrderRows(data.orders));
  let tabs = $derived([
    { key: 'katalog', label: 'Katalog' },
    { key: 'pesanan', label: `Pesanan (${data.orders.length})` },
  ]);
</script>

<svelte:head>
  <title>{session.title}: Tepati</title>
</svelte:head>

<div class="flex flex-col gap-6">
  <header class="flex flex-col gap-2">
    <h1 class="text-judul font-extrabold">{session.title}</h1>
    <div class="flex flex-wrap items-center gap-3">
      <Chip label={SESSION_STATUS[session.status] ?? session.status} />
      <span class="text-kecil text-tinta-redup">Kode <span class="angka">{session.code}</span></span
      >
    </div>
    <p class="text-kecil angka">{trustLabel(detail.trust_limit, detail.trust_held)}</p>
  </header>

  <dl class="grid grid-cols-2 gap-2.5 desktop:grid-cols-4">
    <KartuKpi
      label="Pesanan masuk"
      value="{session.order_quota - detail.orders_left} dari {session.order_quota}"
    />
    <KartuKpi label="Sisa unit" value={String(detail.units_left)} />
    <KartuKpi
      label="Batas pesan"
      value={formatDateInZone(session.order_deadline, session.timezone)}
      caption={formatTimeInZone(session.order_deadline, session.timezone)}
    />
    <KartuKpi
      label="Mulai belanja"
      value={formatDateInZone(session.shop_start, session.timezone)}
      caption={formatTimeInZone(session.shop_start, session.timezone)}
    />
  </dl>

  <AksiSesi {session} actions={data.actions} hasItems={detail.items.length > 0} />

  <TabPilihan label="Bagian sesi" {tabs}>
    {#snippet panel(key)}
      {#if key === 'katalog'}
        <div
          class="grid grid-cols-[minmax(0,1fr)] items-start gap-6 laptop:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
        >
          <DaftarKatalog sessionID={session.id} items={detail.items} {isDraft} />
          {#if canAddItems}<FormBarang sessionID={session.id} />{/if}
        </div>
      {:else}
        <DaftarPesanan
          caption="Pesanan {session.title}"
          {rows}
          searchLabel="Cari nomor atau pemesan"
          emptyMessage="Belum ada pesanan di sesi ini."
        >
          {#snippet empty()}
            <KeadaanKosong message="Belum ada pesanan di sesi ini.">
              {#if !isDraft}<Tombol variant="garis" href="#bagikan">Bagikan sesi</Tombol>{/if}
            </KeadaanKosong>
          {/snippet}
        </DaftarPesanan>
      {/if}
    {/snippet}
  </TabPilihan>

  {#if !isDraft}
    <BagikanTautan
      path="/jastip/{session.code}"
      text="Pesan lewat jastip {session.title}:"
      heading="Bagikan sesi"
    />
  {/if}
</div>
