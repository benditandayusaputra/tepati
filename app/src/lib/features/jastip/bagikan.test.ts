import { describe, expect, it } from 'vitest';
import { whatsAppHref } from './bagikan';

describe('bagikan sesi', () => {
  it('tautan WhatsApp menyandikan teks dan alamat', () => {
    expect(whatsAppHref('Pesan lewat jastip A & B:', 'https://tepati.id/jastip/AB12')).toBe(
      'https://wa.me/?text=Pesan%20lewat%20jastip%20A%20%26%20B%3A%20https%3A%2F%2Ftepati.id%2Fjastip%2FAB12',
    );
  });
});
