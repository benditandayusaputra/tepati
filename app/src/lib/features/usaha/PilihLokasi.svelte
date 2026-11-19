<script lang="ts">
  import 'leaflet/dist/leaflet.css';
  import type * as Leaflet from 'leaflet';
  import { currentPosition, type Coordinates } from '#lib/domain/location.ts';
  import { createScene, type MapScene } from '#lib/features/cari/peta.ts';
  import Ikon from '#lib/ui/Ikon.svelte';
  import Tombol from '#lib/ui/Tombol.svelte';
  import { formatCoordinate, placeMarker, PLACE_ZOOM, pointOf, syncMarker } from './peta-lokasi';

  interface Props {
    location: Coordinates | null;
    isEditing: boolean;
  }

  const LOCATION_DENIED = 'Lokasi perangkat tidak bisa dibaca. Ketuk titik usaha di peta.';
  let { location, isEditing }: Props = $props();
  const initialPoint = () => location;
  let point = $state(initialPoint());
  let container: HTMLDivElement | undefined = $state();
  let scene: MapScene | undefined = $state();
  let marker: Leaflet.Marker | undefined;
  let isLocating = $state(false);
  let problem = $state('');

  $effect(() => {
    let isCancelled = false;
    let created: MapScene | undefined;
    void import('leaflet').then((module) => {
      if (isCancelled || !container) return;
      created = createScene(module.default, container);
      created.map.on('click', (event) => {
        if (isEditing) moveTo(pointOf(event.latlng));
      });
      if (point) created.map.setView([point.latitude, point.longitude], PLACE_ZOOM);
      scene = created;
    });
    return () => {
      isCancelled = true;
      created?.map.remove();
    };
  });

  $effect(() => {
    if (!scene || !point) return;
    marker ??= placeMarker(scene, point, moveTo);
    syncMarker(marker, point, isEditing);
  });

  function moveTo(next: Coordinates) {
    point = next;
    problem = '';
  }

  async function locate() {
    isLocating = true;
    const found = await currentPosition();
    isLocating = false;
    if (!found) {
      problem = LOCATION_DENIED;
      return;
    }
    moveTo(found);
    scene?.map.setView([found.latitude, found.longitude], PLACE_ZOOM);
  }

  function useCenter() {
    if (scene) moveTo(pointOf(scene.map.getCenter()));
  }
</script>

<div class="flex flex-col gap-3">
  <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
    <p class="text-kecil font-semibold">Titik lokasi di peta</p>
    <p class="font-mono text-[13px] leading-[18px] text-tinta-redup">
      {point
        ? `${formatCoordinate(point.latitude)}, ${formatCoordinate(point.longitude)}`
        : 'Belum dipasang'}
    </p>
  </div>
  <div
    bind:this={container}
    role="application"
    aria-label="Peta lokasi usaha. Saat mengedit, ketuk peta atau geser penanda untuk memindahkan titik."
    class="relative z-0 h-72 w-full overflow-hidden rounded-kartu bg-karbon-lembut shadow-md shadow-tinta/10"
  ></div>
  {#if isEditing}
    <p class="text-[13px] leading-[18px] text-tinta-redup">
      Ketuk peta atau geser penanda. Dengan papan ketik, geser peta lalu pakai titik tengahnya.
    </p>
    <div class="flex flex-wrap gap-2">
      <Tombol variant="garis" isBusy={isLocating} onclick={() => void locate()}>
        <Ikon name="lokasi" size={18} />Gunakan lokasi saya
      </Tombol>
      <Tombol variant="garis" onclick={useCenter}>Pakai titik tengah peta</Tombol>
    </div>
  {/if}
  {#if problem}
    <p role="alert" class="text-kecil font-semibold text-cap-merah">{problem}</p>
  {/if}
  {#if point}
    <input type="hidden" name="latitude" value={formatCoordinate(point.latitude)} />
    <input type="hidden" name="longitude" value={formatCoordinate(point.longitude)} />
  {/if}
</div>
