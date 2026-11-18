import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Dialog from './Dialog.svelte';

const children = createRawSnippet(() => ({ render: () => '<p>Toko punya waktu 72 jam.</p>' }));
const actions = createRawSnippet(() => ({ render: () => '<button>Batal</button>' }));

describe('NFR-12 dialog bernama dari judulnya', () => {
  it('dialog tertutup tetap dirujuk ke judulnya', () => {
    const { body } = render(Dialog, { props: { title: 'Tolak hitungan?', children } });
    const labelledBy = body.match(/<dialog[^>]*aria-labelledby="([^"]+)"/)?.[1];
    expect(labelledBy).toBeTruthy();
    expect(body).toContain(`<h2 id="${labelledBy}"`);
    expect(body).toContain('Tolak hitungan?');
    expect(body).not.toMatch(/<dialog[^>]*\sopen/);
  });

  it('tombol tutup bernama dan aksi tampil di kaki', () => {
    const { body } = render(Dialog, { props: { title: 'Tolak hitungan?', children, actions } });
    expect(body).toContain('aria-label="Tutup"');
    expect(body).toContain('<button>Batal</button>');
  });
});
