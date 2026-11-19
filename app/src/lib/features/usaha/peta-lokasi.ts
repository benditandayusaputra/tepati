import type * as Leaflet from 'leaflet';
import type { Coordinates } from '#lib/domain/location.ts';
import { pinIcon, type MapScene } from '#lib/features/cari/peta.ts';
import { iconSvg } from '#lib/ui/ikon.ts';

export const PLACE_ZOOM = 17;
const PIN_ICON_PX = 20;
const COORDINATE_DIGITS = 6;

export function formatCoordinate(value: number): string {
  return value.toFixed(COORDINATE_DIGITS);
}

export function pointOf(latLng: Leaflet.LatLng): Coordinates {
  return { latitude: latLng.lat, longitude: latLng.lng };
}

export function placeMarker(
  scene: MapScene,
  point: Coordinates,
  onMove: (point: Coordinates) => void,
): Leaflet.Marker {
  const marker = scene.L.marker([point.latitude, point.longitude], {
    icon: pinIcon(scene.L, iconSvg('toko', PIN_ICON_PX), 'bg-karbon'),
    title: 'Lokasi usaha',
    draggable: true,
  }).addTo(scene.layer);
  marker.on('dragend', () => onMove(pointOf(marker.getLatLng())));
  return marker;
}

export function syncMarker(marker: Leaflet.Marker, point: Coordinates, isEditing: boolean): void {
  marker.setLatLng([point.latitude, point.longitude]);
  if (isEditing) marker.dragging?.enable();
  else marker.dragging?.disable();
}
