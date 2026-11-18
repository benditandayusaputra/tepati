import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { extname, resolve } from 'node:path';
import postcss from 'postcss';
import { parse as parseSvelte } from 'svelte/compiler';
import ts from 'typescript';

const SCRIPT_EXTENSIONS = new Set(['.ts', '.js', '.mjs', '.cjs']);

export function findCommentLines(path, source) {
  const extension = extname(path);
  if (SCRIPT_EXTENSIONS.has(extension)) return scriptCommentOffsets(source).map(toLine(source));
  if (extension === '.css') return cssCommentOffsets(source).map(toLine(source));
  if (extension === '.svelte') return svelteCommentOffsets(source).map(toLine(source));
  return [];
}

function scriptCommentOffsets(source) {
  const file = ts.createSourceFile('x.ts', source, ts.ScriptTarget.Latest, true);
  const offsets = new Set();
  const collect = (ranges) => ranges?.forEach((range) => offsets.add(range.pos));
  const visit = (node) => {
    collect(ts.getLeadingCommentRanges(source, node.getFullStart()));
    collect(ts.getTrailingCommentRanges(source, node.getEnd()));
    node.getChildren(file).forEach(visit);
  };
  visit(file);
  return [...offsets].sort((a, b) => a - b);
}

function cssCommentOffsets(source) {
  const offsets = [];
  postcss.parse(source).walkComments((comment) => offsets.push(comment.source.start.offset));
  return offsets;
}

function svelteCommentOffsets(source) {
  const root = parseSvelte(source, { modern: true });
  const offsets = [...markupCommentOffsets(root.fragment)];
  for (const script of [root.instance, root.module].filter(Boolean)) {
    const start = script.content.start;
    const body = source.slice(start, script.content.end);
    offsets.push(...scriptCommentOffsets(body).map((offset) => start + offset));
  }
  if (root.css) {
    const start = root.css.content.start;
    offsets.push(...cssCommentOffsets(root.css.content.styles).map((offset) => start + offset));
  }
  return offsets.sort((a, b) => a - b);
}

function markupCommentOffsets(node) {
  if (!node || typeof node !== 'object') return [];
  if (Array.isArray(node)) return node.flatMap(markupCommentOffsets);
  const own = node.type === 'Comment' ? [node.start] : [];
  const children = Object.entries(node)
    .filter(([key]) => key !== 'parent' && key !== 'metadata')
    .flatMap(([, value]) => markupCommentOffsets(value));
  return [...own, ...children];
}

function toLine(source) {
  return (offset) => source.slice(0, offset).split('\n').length;
}

const CHECKED_EXTENSIONS = new Set([...SCRIPT_EXTENSIONS, '.css', '.svelte']);

function trackedFiles(root) {
  const output = execFileSync('git', ['ls-files', '-co', '--exclude-standard'], {
    cwd: root,
    encoding: 'utf8',
  });
  return output.split('\n');
}

function main(args) {
  const root = process.env.INIT_CWD ?? process.cwd();
  const candidates = args.length > 0 ? args : trackedFiles(root);
  const paths = candidates.filter(
    (path) => CHECKED_EXTENSIONS.has(extname(path)) && existsSync(resolve(root, path)),
  );
  let failed = false;
  for (const path of paths) {
    const lines = findCommentLines(path, readFileSync(resolve(root, path), 'utf8'));
    for (const line of lines) {
      console.error(`${path}:${line}: komentar dilarang (RK-KOM-01)`);
      failed = true;
    }
  }
  process.exitCode = failed ? 1 : 0;
}

if (process.argv[1]?.endsWith('check.mjs')) {
  main(process.argv.slice(2));
}
