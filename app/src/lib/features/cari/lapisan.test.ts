import { describe, expect, it } from 'vitest';
import { BASE_LAYERS, MAP_TILE_SOURCES } from './lapisan';

const SUBDOMAIN_SAMPLE = 'a';

function isAllowed(tileOrigin: string): boolean {
  return MAP_TILE_SOURCES.some((source) => {
    if (!source.includes('*')) return source === tileOrigin;
    const [scheme = '', host = ''] = source.split('*.');
    return tileOrigin.startsWith(scheme) && tileOrigin.endsWith(`.${host}`);
  });
}

describe('lapisan peta diizinkan CSP img-src (FR-DIR-12)', () => {
  it.each(BASE_LAYERS)('$label memuat ubin dari sumber yang diizinkan', (layer) => {
    const origin = new URL(layer.url.replace('{s}', SUBDOMAIN_SAMPLE)).origin;
    expect(isAllowed(origin), origin).toBe(true);
  });
});
