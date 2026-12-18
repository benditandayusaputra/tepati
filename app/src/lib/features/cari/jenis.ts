import type { IconName } from '#lib/ui/ikon.ts';
import type { IllustrationID } from '#lib/ui/ilustrasi/index.ts';
import type { ListingKind } from './types';

export interface KindStyle {
  label: string;
  icon: IconName;
  illustration: IllustrationID;
  tile: string;
  ink: string;
  pin: string;
  cover: string;
  none: string;
}

export const KIND_STYLES: Record<ListingKind, KindStyle> = {
  toko: {
    label: 'Toko',
    icon: 'toko',
    illustration: 'IL-01',
    tile: 'bg-karbon-lembut text-karbon',
    ink: 'text-karbon',
    pin: 'bg-karbon',
    cover: 'bg-karbon-lembut',
    none: 'Belum ada toko di direktori.',
  },
  penitip: {
    label: 'Penitip',
    icon: 'keranjang',
    illustration: 'IL-04',
    tile: 'bg-salinan-jual text-cap-magenta',
    ink: 'text-cap-magenta',
    pin: 'bg-cap-magenta',
    cover: 'bg-salinan-jual',
    none: 'Belum ada penitip di direktori.',
  },
  jastip: {
    label: 'Jastip',
    icon: 'tas',
    illustration: 'IL-11',
    tile: 'bg-salinan-jastip text-cap-kuning',
    ink: 'text-cap-kuning',
    pin: 'bg-cap-kuning',
    cover: 'bg-salinan-jastip',
    none: 'Belum ada sesi jastip yang dibuka.',
  },
};
