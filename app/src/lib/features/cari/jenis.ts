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
  },
  penitip: {
    label: 'Penitip',
    icon: 'keranjang',
    illustration: 'IL-04',
    tile: 'bg-salinan-jual text-cap-magenta',
    ink: 'text-cap-magenta',
    pin: 'bg-cap-magenta',
    cover: 'bg-salinan-jual',
  },
  jastip: {
    label: 'Jastip',
    icon: 'tas',
    illustration: 'IL-11',
    tile: 'bg-salinan-jastip text-cap-kuning',
    ink: 'text-cap-kuning',
    pin: 'bg-cap-kuning',
    cover: 'bg-salinan-jastip',
  },
};
