import type * as Leaflet from 'leaflet';
import { iconSvg } from '#lib/ui/ikon.ts';
import { KIND_STYLES } from './jenis';
import type { GeoPoint, Listing } from './types';

export const INDONESIA_CENTER: GeoPoint = { latitude: -2.5, longitude: 118 };
const COUNTRY_ZOOM = 5;
const MAX_FIT_ZOOM = 15;
const FIT_PADDING_PX = 40;
const PIN_WIDTH_PX = 40;
const PIN_HEIGHT_PX = 48;
const PIN_ICON_PX = 20;
const OSM_ATTRIBUTION =
  '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>';

interface BaseLayer {
  label: string;
  url: string;
  attribution: string;
  maxZoom: number;
}

const BASE_LAYERS: BaseLayer[] = [
  {
    label: 'Jalan',
    url: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
    attribution: OSM_ATTRIBUTION,
    maxZoom: 19,
  },
  {
    label: 'Terang',
    url: 'https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}{r}.png',
    attribution: `${OSM_ATTRIBUTION}, &copy; <a href="https://carto.com/attributions">CARTO</a>`,
    maxZoom: 19,
  },
  {
    label: 'Satelit',
    url: 'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
    attribution: 'Citra &copy; Esri, Maxar, Earthstar Geographics',
    maxZoom: 18,
  },
];

export type LeafletModule = typeof Leaflet;

export interface MapScene {
  L: LeafletModule;
  map: Leaflet.Map;
  layer: Leaflet.LayerGroup;
}

export function createScene(L: LeafletModule, container: HTMLElement): MapScene {
  const map = L.map(container, { scrollWheelZoom: false }).setView(
    [INDONESIA_CENTER.latitude, INDONESIA_CENTER.longitude],
    COUNTRY_ZOOM,
  );
  const tiles = Object.fromEntries(
    BASE_LAYERS.map((base) => [
      base.label,
      L.tileLayer(base.url, { attribution: base.attribution, maxZoom: base.maxZoom }),
    ]),
  );
  Object.values(tiles)[0]?.addTo(map);
  L.control.layers(tiles, {}, { position: 'topright' }).addTo(map);
  L.control.scale({ imperial: false }).addTo(map);
  return { L, map, layer: L.layerGroup().addTo(map) };
}

function pinIcon(L: LeafletModule, face: string, tone: string): Leaflet.DivIcon {
  return L.divIcon({
    className: '',
    iconSize: [PIN_WIDTH_PX, PIN_HEIGHT_PX],
    iconAnchor: [PIN_WIDTH_PX / 2, PIN_HEIGHT_PX],
    html: `<span class="relative block size-10 -rotate-45 rounded-[50%_50%_50%_0] border-2 border-putih shadow-lg shadow-tinta/30 ${tone}"><span class="absolute inset-0 grid rotate-45 place-items-center text-putih">${face}</span></span>`,
  });
}

function numberBadge(number: number): string {
  return `<span class="absolute -top-2 -right-2 grid size-5 place-items-center rounded-full border border-putih bg-tinta text-[11px] leading-none font-bold text-putih">${number}</span>`;
}

export function drawMarkers(
  scene: MapScene,
  listings: Listing[],
  onOpen: (listing: Listing) => void,
): Leaflet.LatLng[] {
  scene.layer.clearLayers();
  return listings.flatMap((listing, index) => {
    if (!listing.location) return [];
    const style = KIND_STYLES[listing.kind];
    const point = scene.L.latLng(listing.location.latitude, listing.location.longitude);
    const title = [style.label, listing.title, listing.distanceLabel].filter(Boolean).join(', ');
    const face = iconSvg(style.icon, PIN_ICON_PX) + numberBadge(index + 1);
    const marker = scene.L.marker(point, { icon: pinIcon(scene.L, face, style.pin), title })
      .on('click', () => onOpen(listing))
      .addTo(scene.layer);
    marker.getElement()?.setAttribute('aria-label', title);
    return [point];
  });
}

export function drawOrigin(scene: MapScene, origin: GeoPoint): Leaflet.LatLng {
  const point = scene.L.latLng(origin.latitude, origin.longitude);
  scene.L.marker(point, {
    icon: pinIcon(scene.L, iconSvg('akun', PIN_ICON_PX), 'bg-cap-merah'),
    title: 'Titik asal Anda',
    keyboard: false,
    zIndexOffset: 1000,
  }).addTo(scene.layer);
  return point;
}

export function fitPoints(scene: MapScene, points: Leaflet.LatLng[]): void {
  if (points.length === 0) return;
  scene.map.fitBounds(scene.L.latLngBounds(points), {
    padding: [FIT_PADDING_PX, FIT_PADDING_PX],
    maxZoom: MAX_FIT_ZOOM,
  });
}
