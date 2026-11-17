import { readFileSync, readdirSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { parseSvg, renameId, type SvgElement } from './svg-tree';

const SAMPLE =
  '<svg viewBox="0 0 10 10" role="img" aria-label="Roti &amp; kopi"><g clip-path="url(#klip)">' +
  '<clipPath id="klip"><rect width="4" height="4"/></clipPath><text x="1">Rp1.750</text></g></svg>';

function countElements(node: SvgElement): number {
  return node.children.reduce(
    (total, child) => total + (child.kind === 'element' ? countElements(child) : 0),
    1,
  );
}

describe('parseSvg', () => {
  it('keeps nesting, self-closing tags, text, and decoded attributes', () => {
    const svg = parseSvg(SAMPLE);
    expect(svg.tag).toBe('svg');
    expect(svg.attributes['aria-label']).toBe('Roti & kopi');
    const group = svg.children[0] as SvgElement;
    expect(
      group.children.map((child) => (child.kind === 'element' ? child.tag : child.text)),
    ).toEqual(['clipPath', 'text']);
    expect((group.children[1] as SvgElement).children).toEqual([{ kind: 'text', text: 'Rp1.750' }]);
  });

  it('renames an id and every url reference to it', () => {
    const renamed = renameId(parseSvg(SAMPLE), 'klip', 'klip-a1') as SvgElement;
    const group = renamed.children[0] as SvgElement;
    expect(group.attributes['clip-path']).toBe('url(#klip-a1)');
    expect((group.children[0] as SvgElement).attributes.id).toBe('klip-a1');
  });

  it('parses every illustration file into one tree with the same element count', () => {
    const folder = new URL('.', import.meta.url);
    for (const file of readdirSync(folder).filter((name) => name.endsWith('.svg'))) {
      const markup = readFileSync(new URL(file, folder), 'utf8');
      const opened = markup.match(/<[a-zA-Z]+[\s>/]/g)?.length ?? 0;
      expect(countElements(parseSvg(markup)), file).toBe(opened);
    }
  });
});
