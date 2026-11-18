import type { ConfirmRequest } from '#lib/ui/konfirmasi.svelte.ts';

export const LOGOUT_PROMPT: ConfirmRequest = {
  title: 'Keluar dari akun?',
  message: 'Anda perlu masuk lagi untuk memakai Tepati di perangkat ini.',
  confirmLabel: 'Keluar',
  tone: 'biasa',
};

export const LOGOUT_EVERYWHERE_PROMPT: ConfirmRequest = {
  title: 'Keluar dari semua perangkat?',
  message: 'Semua perangkat yang masuk ke akun ini, termasuk perangkat ini, harus masuk lagi.',
  confirmLabel: 'Keluar dari semua perangkat',
};
