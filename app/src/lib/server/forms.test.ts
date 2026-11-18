import { describe, expect, it } from 'vitest';
import { optionalNumber, text, texts } from './forms';
import { baseValues, jastiperBody } from './organization-form';
import { summaryOf } from './organization';
import type { MyOrganization } from '#lib/features/usaha/types.ts';

describe('pembaca isian formulir', () => {
  it('membaca teks, daftar centang, dan angka opsional', () => {
    const form = new FormData();
    form.set('name', 'Warung Bu Sari');
    form.append('models', 'COMMISSION');
    form.append('models', 'FIXED_DEPOSIT');
    form.set('radius', ' 12 ');
    form.set('empty', '');
    expect(text(form, 'name')).toBe('Warung Bu Sari');
    expect(text(form, 'missing')).toBe('');
    expect(texts(form, 'models')).toEqual(['COMMISSION', 'FIXED_DEPOSIT']);
    expect(optionalNumber(form, 'radius')).toBe(12);
    expect(optionalNumber(form, 'empty')).toBeNull();
  });
});

describe('formulir usaha', () => {
  it('FR-ORG-01 profil dasar memuat tujuh isian', () => {
    const form = new FormData();
    form.set('name', 'Kue Rina');
    form.set('city_code', '33.74');
    expect(baseValues(form)).toEqual({
      name: 'Kue Rina',
      description: '',
      whatsapp: '',
      address: '',
      province_code: '',
      city_code: '33.74',
      district: '',
    });
  });

  it('ringkasan usaha hanya memuat yang dipakai navigasi', () => {
    expect(summaryOf(null)).toBeNull();
    const mine = {
      organization: {
        id: 'o1',
        type: 'STORE',
        slug: 'warung',
        name: 'Warung',
        timezone: 'Asia/Jayapura',
      },
    } as MyOrganization;
    expect(summaryOf(mine)).toEqual({
      id: 'o1',
      type: 'STORE',
      slug: 'warung',
      name: 'Warung',
      timezone: 'Asia/Jayapura',
    });
  });
});

describe('formulir profil jastiper', () => {
  it('FR-ORG-07 simpan profil jastiper membawa kota yang sering dikunjungi', () => {
    const form = new FormData();
    form.set('home_city_code', '33.74');
    form.append('frequent_city_codes', '31.71');
    form.append('frequent_city_codes', '34.71');
    form.append('categories', 'FASHION');
    form.set('bio', 'Jastip Jakarta tiap pekan.');
    expect(jastiperBody(form)).toEqual({
      home_city_code: '33.74',
      frequent_city_codes: ['31.71', '34.71'],
      categories: ['FASHION'],
      bio: 'Jastip Jakarta tiap pekan.',
    });
  });
});
