import type { Holding, PartnershipSummary, Product } from '#lib/features/titip/types.ts';
import { describe, expect, it } from 'vitest';
import { PARTNERSHIP_VIEW } from './mitra';
import { PRODUCT_VIEW } from './produk';
import { PARTNER_STOCK_VIEW, PRODUCT_STOCK_VIEW } from './stok';

describe('foto mini di daftar', () => {
  it('FR-PRT-01 mitra memakai logo atau foto pertama mitra', () => {
    const partnership = { id: 'p1', partner_image_file_id: 'logo-sri' } as PartnershipSummary;
    expect(PARTNERSHIP_VIEW.thumbnailIcon).toBe('toko');
    expect(PARTNERSHIP_VIEW.rowOf(partnership).imageFileID).toBe('logo-sri');
  });

  it('FR-PRD-01 produk memakai foto produk, kosong tetap null untuk ikon cadangan', () => {
    const product = { id: 'r1', photo_file_id: null, is_perishable: false } as Product;
    expect(PRODUCT_VIEW.thumbnailIcon).toBe('kotak');
    expect(PRODUCT_VIEW.rowOf(product).imageFileID).toBeNull();
  });

  it('FR-STK-02 stok per produk dan per mitra membawa foto produk', () => {
    const holding = {
      product_id: 'roti',
      product_name: 'Roti Manis',
      photo_file_id: 'foto-roti',
      unit: 'bungkus',
      partnership_id: 'p1',
      partner_name: 'Warung Bu Sri',
      units: 4,
      nearest_expiry: null,
      status: 'SAFE',
    } as Holding;
    expect(PARTNER_STOCK_VIEW.rowOf(holding).imageFileID).toBe('foto-roti');
    const stock = { ...holding, partners: 1 };
    expect(PRODUCT_STOCK_VIEW.rowOf(stock).imageFileID).toBe('foto-roti');
  });
});
