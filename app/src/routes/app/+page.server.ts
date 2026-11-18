import type { RequestEvent } from '@sveltejs/kit';
import type { DeliveryPlan } from '#lib/features/antar/types.ts';
import type {
  BusinessDashboard,
  BuyerSummary,
  Home,
  JastiperSummary,
} from '#lib/features/dasbor/types.ts';
import type { JastipSession } from '#lib/features/jastip/types.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import type { TaskInbox } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { callApi } from '#lib/server/api.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import { loadOptional } from '#lib/server/load.ts';
import type { Actions, PageServerLoad } from './$types';

const EMPTY_INBOX: TaskInbox = { tasks: [], open_count: 0, server_time: new Date(0).toISOString() };

type HomeLoader = (event: RequestEvent) => Promise<Home>;

const businessDashboard = (event: RequestEvent) =>
  loadOptional<BusinessDashboard | null>(event, '/dashboard', null);
const deliveryPlans = (event: RequestEvent) =>
  loadOptional<DeliveryPlan[]>(event, '/delivery-plans', []);

const consignorHome: HomeLoader = async (event) => {
  const [dashboard, plans] = await Promise.all([businessDashboard(event), deliveryPlans(event)]);
  return { kind: 'usaha', dashboard, plans, partnerships: [] };
};

const storeHome: HomeLoader = async (event) => {
  const [dashboard, plans, partnerships] = await Promise.all([
    businessDashboard(event),
    deliveryPlans(event),
    loadOptional<PartnershipSummary[]>(event, '/partnerships', []),
  ]);
  return { kind: 'usaha', dashboard, plans, partnerships };
};

const jastiperHome: HomeLoader = async (event) => ({
  kind: 'jastiper',
  dashboard: await loadOptional<JastiperSummary | null>(event, '/jastip/summary', null),
});

const buyerHome: HomeLoader = async (event) => {
  const [dashboard, sessions] = await Promise.all([
    loadOptional<BuyerSummary | null>(event, '/jastip/buyer-summary', null),
    loadOptional<JastipSession[]>(event, '/public/jastip', []),
  ]);
  return { kind: 'pemesan', dashboard, sessions };
};

const HOME_LOADERS: Record<Role, HomeLoader> = {
  penitip: consignorHome,
  toko: storeHome,
  jastiper: jastiperHome,
  pemesan: buyerHome,
};

export const load: PageServerLoad = async (event) => {
  const { role } = await event.parent();
  return {
    inbox: await loadOptional<TaskInbox>(event, '/tasks', EMPTY_INBOX),
    home: HOME_LOADERS[role](event),
  };
};

export const actions: Actions = {
  resend: async (event) => {
    const form = await event.request.formData();
    const result = await postJson(event, '/auth/verify-email/resend', {
      captcha_token: text(form, 'captcha_token'),
    });
    if (result.status !== 200) return failFrom(result);
    return { isResent: true };
  },
  snooze: async (event) => {
    const result = await callApi(event, { method: 'POST', path: '/auth/passkey-prompt/snooze' });
    if (result.status !== 200) return failFrom(result);
    return { isSnoozed: true };
  },
};
