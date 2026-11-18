import rawIcons from './ikon.json';

export type IconName = keyof typeof rawIcons;

export interface IconShape {
  tag: string;
  attributes: Record<string, string>;
}

const OPENING_TAG = /<([a-z]+)([^>]*)>/g;
const ATTRIBUTE = /([a-z-]+)="([^"]*)"/g;

export function parseIconMarkup(markup: string): IconShape[] {
  return [...markup.matchAll(OPENING_TAG)].map(([, tag = '', rawAttributes = '']) => ({
    tag,
    attributes: Object.fromEntries(
      [...rawAttributes.matchAll(ATTRIBUTE)].map(([, name = '', value = '']) => [name, value]),
    ),
  }));
}

const ICONS = Object.fromEntries(
  Object.entries(rawIcons).map(([name, markup]) => [name, parseIconMarkup(markup)]),
) as Record<IconName, IconShape[]>;

export function iconShapes(name: IconName): IconShape[] {
  return ICONS[name];
}

const SVG_ATTRIBUTES =
  'viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"';

export function iconSvg(name: IconName, size: number): string {
  return `<svg width="${size}" height="${size}" ${SVG_ATTRIBUTES}>${rawIcons[name]}</svg>`;
}
