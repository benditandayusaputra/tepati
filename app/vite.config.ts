import adapter from '@sveltejs/adapter-vercel';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';
import { MAP_TILE_SOURCES } from './src/lib/features/cari/lapisan';

const CLOUDFLARE_CHALLENGES = 'https://challenges.cloudflare.com';

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      adapter: adapter({ runtime: 'nodejs22.x' }),
      csp: {
        mode: 'auto',
        directives: {
          'default-src': ['self'],
          'script-src': ['self', CLOUDFLARE_CHALLENGES],
          'frame-src': [CLOUDFLARE_CHALLENGES],
          'style-src': ['self', 'unsafe-inline'],
          'img-src': ['self', 'data:', 'blob:', ...MAP_TILE_SOURCES],
          'font-src': ['self'],
          'connect-src': ['self'],
          'object-src': ['none'],
          'base-uri': ['self'],
          'form-action': ['self'],
          'frame-ancestors': ['none'],
        },
      },
    }),
  ],
  server: { port: 5173, strictPort: true },
  preview: { port: 4173, strictPort: true },
  test: {
    include: ['src/**/*.test.ts'],
    environment: 'node',
    coverage: { provider: 'v8', include: ['src/lib/domain/**', 'src/lib/server/**'] },
  },
});
