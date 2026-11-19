import { redirect, type RequestEvent } from '@sveltejs/kit';
import { failFrom, optionalNumber, postJson, sendJson, text, texts } from '#lib/server/forms.ts';
import {
  baseRequests,
  jastiperBody,
  photoRequests,
  type OrgRequest,
} from '#lib/server/organization-form.ts';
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

function save(event: RequestEvent, request: { path: string; body: unknown; section: string }) {
  return runRequests(
    event,
    [{ method: 'PUT', path: request.path, body: request.body }],
    request.section,
  );
}

async function runRequests(event: RequestEvent, requests: OrgRequest[], section: string) {
  for (const request of requests) {
    const result =
      request.method === 'POST'
        ? await postJson(event, request.path, request.body)
        : await sendJson(event, { ...request, method: request.method });
    if (result.status !== 200) return failFrom(result, {}, section);
  }
  return { savedSection: section };
}

export const actions: Actions = {
  base: async (event) => {
    const form = await event.request.formData();
    return runRequests(event, baseRequests(form), 'base');
  },
  photos: async (event) => {
    const form = await event.request.formData();
    return runRequests(event, photoRequests(form), 'photos');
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
      body: jastiperBody(form),
      section: 'jastiper',
    });
  },
  listing: async (event) => {
    const form = await event.request.formData();
    const body = { is_listed: text(form, 'is_listed') === 'true' };
    return save(event, { path: '/orgs/mine/listing', body, section: 'listing' });
  },
};
