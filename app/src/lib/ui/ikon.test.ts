import { describe, expect, it } from 'vitest';
import rawIcons from './ikon.json';
import { iconShapes, iconSvg, parseIconMarkup, type IconName } from './ikon';

describe('ikon dari ikon.json', () => {
  it('menguraikan tag dan atribut', () => {
    expect(
      parseIconMarkup('<circle cx="9" cy="9" r="3.5"></circle><path d="M3 19"></path>'),
    ).toEqual([
      { tag: 'circle', attributes: { cx: '9', cy: '9', r: '3.5' } },
      { tag: 'path', attributes: { d: 'M3 19' } },
    ]);
  });

  it('setiap ikon punya paling sedikit satu bentuk', () => {
    for (const name of Object.keys(rawIcons) as IconName[]) {
      expect(iconShapes(name).length, name).toBeGreaterThan(0);
    }
  });

  it('membuat SVG utuh untuk penanda peta yang bukan komponen Svelte', () => {
    const markup = iconSvg('toko', 20);
    expect(markup.startsWith('<svg width="20" height="20"')).toBe(true);
    expect(markup).toContain(rawIcons.toko);
  });
});
