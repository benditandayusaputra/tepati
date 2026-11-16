import assert from 'node:assert/strict';
import { test } from 'node:test';
import { findCommentLines } from './check.mjs';

const cases = [
  ['ts tanpa komentar', 'a.ts', "const url = 'https://contoh.id';\nconst re = /a\\/\\/b/;\n", []],
  ['ts komentar baris', 'a.ts', 'const a = 1;\n// hitung\nconst b = 2;\n', [2]],
  ['ts komentar dokumentasi', 'a.ts', '/** total */\nexport const total = 1;\n', [1]],
  ['ts ts-ignore', 'a.ts', 'const a = 1;\n// @ts-ignore\nconst b: number = a;\n', [2]],
  ['ts template literal', 'a.ts', 'const a = `x ${1} // y`;\n', []],
  ['css komentar', 'a.css', '/* token */\n@theme { --color-a: #fff; }\n', [1]],
  ['css tanpa komentar', 'a.css', '@utility wadah { max-width: 1240px; }\n', []],
  ['svelte html', 'A.svelte', '<p>a</p>\n<!-- catatan -->\n', [2]],
  ['svelte skrip', 'A.svelte', '<script lang="ts">\n  let a = 1;\n  // hitung\n</script>\n<p>{a}</p>\n', [3]],
  ['svelte gaya', 'A.svelte', '<p>a</p>\n<style>\n  /* x */\n  p { color: red; }\n</style>\n', [3]],
  ['svelte bersih', 'A.svelte', '<script lang="ts">\n  let a = $state(1);\n</script>\n<p>{a}</p>\n', []],
];

for (const [name, path, source, expected] of cases) {
  test(`RK-KOM-05 ${name}`, () => {
    assert.deepEqual(findCommentLines(path, source), expected);
  });
}
