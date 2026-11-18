<script lang="ts">
  import 'leaflet/dist/leaflet.css';
  import Ikon from '#lib/ui/Ikon.svelte';
  import { KIND_STYLES } from './jenis';
  import { createScene, drawMarkers, drawOrigin, fitPoints, type MapScene } from './peta';
  import type { GeoPoint, Listing } from './types';

  interface Props {
    listings: Listing[];
    origin: GeoPoint | null;
    onOpen: (listing: Listing) => void;
    onPick: (point: GeoPoint) => void;
  }

  let { listings, origin, onOpen, onPick }: Props = $props();
  let container: HTMLDivElement | undefined = $state();
  let scene: MapScene | undefined = $state();
  let kinds = $derived([...new Set(listings.map((listing) => listing.kind))]);

  $effect(() => {
    let isCancelled = false;
    let created: MapScene | undefined;
    void import('leaflet').then((module) => {
      if (isCancelled || !container) return;
      created = createScene(module.default, container);
      created.map.on('click', (event) =>
        onPick({ latitude: event.latlng.lat, longitude: event.latlng.lng }),
      );
      scene = created;
    });
    return () => {
      isCancelled = true;
      created?.map.remove();
    };
  });

  $effect(() => {
    if (!scene) return;
    const points = drawMarkers(scene, listings, onOpen);
    if (origin) points.push(drawOrigin(scene, origin));
    fitPoints(scene, points);
  });
</script>

<section
  aria-label="Peta lokasi"
  class="flex flex-col gap-3 rounded-panel bg-lembar p-3 shadow-lembar laptop:p-4"
>
  <div class="flex flex-wrap items-center justify-between gap-x-5 gap-y-2">
    <ul
      class="flex flex-wrap gap-x-4 gap-y-2 text-kecil font-semibold"
      aria-label="Keterangan penanda"
    >
      {#each kinds as kind (kind)}
        <li class="flex items-center gap-2">
          <span
            class="grid size-7 place-items-center rounded-full text-putih {KIND_STYLES[kind].pin}"
          >
            <Ikon name={KIND_STYLES[kind].icon} size={16} />
          </span>
          {KIND_STYLES[kind].label}
        </li>
      {/each}
      <li class="flex items-center gap-2">
        <span class="grid size-7 place-items-center rounded-full bg-cap-merah text-putih">
          <Ikon name="akun" size={16} />
        </span>
        Titik asal Anda
      </li>
    </ul>
    <p class="text-kecil text-tinta-redup">
      Ganti lapisan peta di pojok kanan atas. Ketuk peta untuk memasang titik asal.
    </p>
  </div>
  <div
    bind:this={container}
    role="application"
    aria-label="Peta lokasi mitra. Penanda bernomor sama dengan nomor kartu di bawah peta."
    class="relative z-0 h-[min(70dvh,560px)] w-full overflow-hidden rounded-kartu bg-karbon-lembut"
  ></div>
</section>
