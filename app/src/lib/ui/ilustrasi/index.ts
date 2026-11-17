import { parseSvg, type SvgElement } from './svg-tree';

type Tens = '0' | '1';
type Ones = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9';
export type IllustrationID = `IL-${Tens}${Ones}`;

const FILES = import.meta.glob<string>('./IL-*.svg', {
  query: '?raw',
  import: 'default',
  eager: true,
});

const TREES = new Map<string, SvgElement>(
  Object.entries(FILES).map(([path, markup]) => [path.slice(2, 7), parseSvg(markup)]),
);

export function illustration(id: IllustrationID): SvgElement {
  const tree = TREES.get(id);
  if (!tree) throw new Error(`illustration ${id} missing`);
  return tree;
}
