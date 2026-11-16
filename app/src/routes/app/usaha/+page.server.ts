import { redirect, type RequestEvent } from '@sveltejs/kit';
import { failFrom, optionalNumber, sendJson, text, texts } from '#lib/server/forms.ts';
import { baseValues } from '#lib/server/organization-form.ts';
import { loadMyOrganization } from '#lib/server/organization.ts';
import { loadCategories, loadProvinces } from '#lib/server/regions.ts';
import type { Actions, PageServerLoad } from './$types';

const BASIS_POINTS_PER_PERCENT = 100;

export const load: PageServerLoad = async (event) => {
  const mine = await loadMyOrganization(event);
  if (!mine) redirect(303, '/app/usaha/baru');
  const [provinces, categories] = await Promise.all([loadProvinces(event), loadCategories(event)]);
  return { mine, provinces, categories };
};

function percentToBasisPoints(form: FormData, name: string): number | null {
  const percent = optionalNumber(form, name);
  return percent === null ? null : Math.round(percent * BASIS_POINTS_PER_PERCENT);
}

interface SaveRequest {
  path: string;
  body: unknown;
  section: string;
}

async function save(event: RequestEvent, { path, body, section }: SaveRequest) {
  const result = await sendJson(event, { method: 'PUT', path, body });
  if (result.status !== 200) return failFrom(result, {}, section);
  return { savedSection: section };
}

export const actions: Actions = {
  base: async (event) => {
    const values = baseValues(await event.request.formData());
    const result = await sendJson(event, { method: 'PATCH', path: '/orgs/mine', body: values });
    if (result.status !== 200) return failFrom(result, values, 'base');
    return { savedSection: 'base' };
  },
  store: async (event) => {
    const form = await event.request.formData();
    return save(event, {
      path: '/orgs/mine/store-profile',
      body: {
        store_kind: text(form, 'store_kind'),
        accepted_models: texts(form, 'accepted_models'),
        commission_min_bps: percentToBasisPoints(form, 'commission_min'),
        commission_max_bps: percentToBasisPoints(form, 'commission_max'),
        consignor_requirements: text(form, 'consignor_requirements'),
        accepted_category_codes: texts(form, 'accepted_category_codes'),
      },
      section: 'store',
    });
  },
  consignor: async (event) => {
    const form = await event.request.formData();
    return save(event, {
      path: '/orgs/mine/consignor-profile',
      body: {
        delivery_radius_km: optionalNumber(form, 'delivery_radius_km'),
        delivery_weekdays: texts(form, 'delivery_weekdays').map(Number),
        target_store_kinds: texts(form, 'target_store_kinds'),
        nib: text(form, 'nib'),
        distribution_permit: text(form, 'distribution_permit'),
        halal_certificate: text(form, 'halal_certificate'),
        can_send_samples: form.get('can_send_samples') === 'on',
      },
      section: 'consignor',
    });
  },
  jastiper: async (event) => {
    const form = await event.request.formData();
    return save(event, {
      path: '/orgs/mine/jastiper-profile',
      body: {
        home_city_code: text(form, 'home_city_code'),
        frequent_city_codes: [],
        categories: texts(form, 'categories'),
        bio: text(form, 'bio'),
      },
      section: 'jastiper',
    });
  },
  listing: async (event) => {
    const form = await event.request.formData();
    const body = { is_listed: text(form, 'is_listed') === 'true' };
    return save(event, { path: '/orgs/mine/listing', body, section: 'listing' });
  },
};
