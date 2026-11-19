<script lang="ts">
  import 'leaflet/dist/leaflet.css';
  import { KIND_STYLES } from '#lib/features/cari/jenis.ts';
  import { createScene, pinIcon, type MapScene } from '#lib/features/cari/peta.ts';
  import type { GeoPoint, ListingKind } from '#lib/features/cari/types.ts';
  import { iconSvg } from '#lib/ui/ikon.ts';

  interface Props {
    point: GeoPoint;
    kind: ListingKind;
    label: string;
  }

  let { point, kind, label }: Props = $props();
  let container: HTMLDivElement | undefined = $state();
  const PLACE_ZOOM = 14;
  const PIN_ICON_PX = 20;

  $effect(() => {
    let isCancelled = false;
    let scene: MapScene | undefined;
    void import('leaflet').then((module) => {
      if (isCancelled || !container) return;
      scene = createScene(module.default, container);
      const style = KIND_STYLES[kind];
      scene.L.marker([point.latitude, point.longitude], {
        icon: pinIcon(scene.L, iconSvg(style.icon, PIN_ICON_PX), style.pin),
        title: label,
      }).addTo(scene.layer);
      scene.map.setView([point.latitude, point.longitude], PLACE_ZOOM);
    });
    return () => {
      isCancelled = true;
      scene?.map.remove();
    };
  });
</script>

<div
  bind:this={container}
  role="region"
  aria-label="Peta lokasi {label}"
  class="relative z-0 h-64 w-full overflow-hidden rounded-kartu bg-karbon-lembut"
></div>
