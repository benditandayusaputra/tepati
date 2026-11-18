import { describe, expect, it } from 'vitest';
import { BUSINESS_METRICS, JASTIPER_METRICS } from './metrik';

describe('FR-RPT-05 pilihan metrik grafik harian', () => {
  it('metrik pertama toko Omzet, penitip Hak penitip, jastiper Pesanan', () => {
    expect(BUSINESS_METRICS.STORE[0]?.label).toBe('Omzet');
    expect(BUSINESS_METRICS.CONSIGNOR[0]?.label).toBe('Hak penitip');
    expect(JASTIPER_METRICS[0]?.label).toBe('Pesanan');
  });

  it('metrik uang ditulis rupiah dan unit ditulis ribuan', () => {
    const [gross, , units] = BUSINESS_METRICS.STORE;
    expect(gross?.format(262500)).toBe('Rp262.500');
    expect(units?.format(1200)).toBe('1.200');
  });
});
