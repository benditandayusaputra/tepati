import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import ProfilJastiper from './ProfilJastiper.svelte';

const props = {
  profile: { home_city_code: '33.74', frequent_city_codes: ['31.71'], categories: [], bio: '' },
  homeCityCode: '33.74',
  homeCityName: 'Kota Semarang',
  categories: [],
  errors: {},
};

describe('profil jastiper', () => {
  it('FR-ORG-07 bio jastiper sampai 500 karakter', () => {
    const { body } = render(ProfilJastiper, { props });
    expect(body).toMatch(/<textarea[^>]*maxlength="500"/);
  });

  it('FR-ORG-07 kota yang sering dikunjungi ikut tersimpan', () => {
    const { body } = render(ProfilJastiper, { props });
    expect(body).toMatch(/<input[^>]*name="frequent_city_codes"[^>]*value="31.71"/);
  });
});
