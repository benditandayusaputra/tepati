<script lang="ts">
  import { percentLabel } from '#lib/domain/consignment.ts';
  import { STORE_KINDS } from '#lib/features/usaha/types.ts';
  import IkonTile from '#lib/ui/IkonTile.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import type { StoreCard } from './types';

  interface Props {
    store: StoreCard;
    categoryNames: Record<string, string>;
  }

  let { store, categoryNames }: Props = $props();

  let commission = $derived(
    store.commission_min_bps === null || store.commission_max_bps === null
      ? 'Komisi belum diisi'
      : `Komisi ${percentLabel(store.commission_min_bps)} sampai ${percentLabel(store.commission_max_bps)}`,
  );
  let whatsappHref = $derived(
    `https://wa.me/${store.whatsapp}?text=${encodeURIComponent(`Halo ${store.name}, saya melihat toko Anda di Tepati dan ingin menitipkan produk.`)}`,
  );
</script>

<article class="flex flex-col gap-3 rounded-kartu bg-lembar p-4 shadow-lembar">
  <div class="flex items-start gap-3">
    <IkonTile name="toko" />
    <div class="min-w-0 flex-1">
      <h2 class="text-[17px] leading-6 font-bold">
        <a href="/t/{store.slug}" class="no-underline hover:underline">{store.name}</a>
      </h2>
      <p class="text-kecil text-tinta-redup">
        {STORE_KINDS[store.store_kind] ?? 'Toko'}, {store.city_name}
        {#if store.distance_label}, {store.distance_label}{/if}
      </p>
    </div>
    {#if store.match?.label}
      <span
        class="rounded-kontrol bg-hijau-lembut px-2.5 py-1 text-[13px] font-bold text-cap-hijau"
      >
        {store.match.label}
        {store.match.score}
      </span>
    {/if}
  </div>
  <p class="text-kecil">
    {commission}. Reputasi bayar: {store.reputation_label}.
  </p>
  {#if store.categories.length > 0}
    <p class="text-kecil text-tinta-redup">
      Menerima {store.categories.map((code) => categoryNames[code] ?? code).join(', ')}
    </p>
  {/if}
  {#if store.match && store.match.reasons.length > 0}
    <p class="text-[13px] text-tinta-redup">{store.match.reasons.join('. ')}.</p>
  {/if}
  <div class="flex flex-wrap gap-2">
    {#if store.is_own}
      <span class="text-kecil font-semibold text-tinta-redup">Usaha Anda</span>
    {:else if store.is_partner}
      <span class="text-kecil font-semibold text-cap-hijau">Sudah bermitra</span>
    {:else}
      <Tombol href="/app/ajuan/baru?toko={store.id}&nama={encodeURIComponent(store.name)}"
        >Ajukan kerja sama</Tombol
      >
      <Tombol href={whatsappHref} variant="garis">Tanya lewat WhatsApp</Tombol>
    {/if}
  </div>
</article>
