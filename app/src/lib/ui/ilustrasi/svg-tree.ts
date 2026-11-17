export interface SvgElement {
  kind: 'element';
  tag: string;
  attributes: Record<string, string>;
  children: SvgNode[];
}

export interface SvgText {
  kind: 'text';
  text: string;
}

export type SvgNode = SvgElement | SvgText;

const TOKEN = /<\/[a-zA-Z]+\s*>|<([a-zA-Z]+)([^>]*?)(\/?)>|([^<]+)/g;
const ATTRIBUTE = /([^\s=]+)="([^"]*)"/g;
const ENTITIES: Record<string, string> = {
  '&amp;': '&',
  '&lt;': '<',
  '&gt;': '>',
  '&quot;': '"',
  '&#39;': "'",
};

function decode(text: string): string {
  return text.replace(/&(amp|lt|gt|quot|#39);/g, (entity) => ENTITIES[entity] ?? entity);
}

function attributesOf(raw: string): Record<string, string> {
  return Object.fromEntries(
    [...raw.matchAll(ATTRIBUTE)].map(([, name = '', value = '']) => [name, decode(value)]),
  );
}

type Token = [
  string,
  string | undefined,
  string | undefined,
  string | undefined,
  string | undefined,
];

function applyToken(
  stack: SvgElement[],
  [token, tag, rawAttributes = '', selfClosing, text]: Token,
) {
  const parent = stack.at(-1)!;
  if (text !== undefined) {
    if (text.trim()) parent.children.push({ kind: 'text', text: decode(text) });
    return;
  }
  if (tag === undefined) {
    if (token.startsWith('</')) stack.pop();
    return;
  }
  const element: SvgElement = {
    kind: 'element',
    tag,
    attributes: attributesOf(rawAttributes),
    children: [],
  };
  parent.children.push(element);
  if (!selfClosing) stack.push(element);
}

export function parseSvg(markup: string): SvgElement {
  const root: SvgElement = { kind: 'element', tag: 'root', attributes: {}, children: [] };
  const stack: SvgElement[] = [root];
  for (const match of markup.matchAll(TOKEN)) applyToken(stack, match as unknown as Token);
  return root.children.find((node): node is SvgElement => node.kind === 'element')!;
}

export function renameId(node: SvgNode, from: string, to: string): SvgNode {
  if (node.kind === 'text') return node;
  const attributes = Object.fromEntries(
    Object.entries(node.attributes).map(([name, value]) => [
      name,
      value === from ? to : value.replaceAll(`#${from})`, `#${to})`),
    ]),
  );
  return { ...node, attributes, children: node.children.map((child) => renameId(child, from, to)) };
}
