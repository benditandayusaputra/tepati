<script lang="ts">
  import KepalaHalaman from '#lib/ui/KepalaHalaman.svelte';
  import KartuSesiSaya from '#lib/features/jastip/KartuSesiSaya.svelte';
  import { SESSION_GROUP_LABEL, trustLabel } from '#lib/features/jastip/labels.ts';
  import {
    sessionCards,
    SESSION_GROUPS,
    shoppingFirst,
    type SessionGroup,
  } from '#lib/features/jastip/sesi.ts';
  import KeadaanKosong from '#lib/ui/KeadaanKosong.svelte';
  import TabPilihan from '#lib/ui/TabPilihan.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import TungguMuat from '#lib/ui/TungguMuat.svelte';
  import type { PageProps } from './$types';

  let { data }: PageProps = $props();

  const NEW_SESSION = 'Buka sesi baru';
  const FROZEN =
    'Ada pengembalian dana lewat tempo. Semua sesi dibekukan sampai pengembalian dikonfirmasi.';
  const EMPTY: Record<SessionGroup, string> = {
    berjalan: 'Belum ada sesi berjalan.',
    draf: 'Belum ada draf sesi.',
    riwayat: 'Belum ada sesi yang selesai atau dibatalkan.',
  };
</script>

<svelte:head>
  <title>Sesi jastip: Tepati</title>
</svelte:head>

<KepalaHalaman
  title="Sesi jastip"
  icon="tas"
  illustration="IL-09"
  tone="jastip"
  description="Buka, ubah, dan tutup sesi. Kemajuan pesanan dan belanja tiap sesi ada di kartunya."
>
  {#snippet actions()}
    <Tombol href="/app/jastip/sesi/baru">{NEW_SESSION}</Tombol>
  {/snippet}
</KepalaHalaman>

<div class="mt-6 flex flex-col gap-4">
  <TungguMuat data={data.page} label="Memuat sesi">
    {#snippet children({ dashboard, summary })}
      {@const cards = sessionCards(dashboard.sessions, summary.sessions)}
      {@const groups = { ...cards, berjalan: shoppingFirst(cards.berjalan) }}
      <p class="text-kecil angka">{trustLabel(dashboard.trust_limit, dashboard.trust_held)}</p>
      {#if dashboard.is_frozen}
        <p role="alert" class="font-semibold text-cap-merah">{FROZEN}</p>
      {/if}
      <TabPilihan
        label="Filter sesi"
        tabs={SESSION_GROUPS.map((key) => ({
          key,
          label: `${SESSION_GROUP_LABEL[key]} (${groups[key].length})`,
        }))}
      >
        {#snippet panel(key)}
          {@const models = groups[key as SessionGroup]}
          {#if models.length === 0}
            <KeadaanKosong
              illustration={key === 'berjalan' ? 'IL-09' : undefined}
              message={EMPTY[key as SessionGroup]}
            >
              {#if key === 'berjalan'}<Tombol href="/app/jastip/sesi/baru">{NEW_SESSION}</Tombol
                >{/if}
            </KeadaanKosong>
          {:else}
            <ul class="grid grid-cols-[minmax(0,1fr)] gap-3 hp:grid-cols-2 desktop:grid-cols-3">
              {#each models as model (model.session.id)}<KartuSesiSaya {model} />{/each}
            </ul>
          {/if}
        {/snippet}
      </TabPilihan>
    {/snippet}
  </TungguMuat>
</div>
