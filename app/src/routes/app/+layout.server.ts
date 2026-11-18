import { redirect } from '@sveltejs/kit';
import { roleOf } from '#lib/features/navigasi/roles.ts';
import { NOTIFICATIONS_DEPENDENCY, type InboxPage } from '#lib/features/pemberitahuan/inbox.ts';
import { previewOf } from '#lib/features/pemberitahuan/preview.ts';
import { loadOptional } from '#lib/server/load.ts';
import { loadMyOrganization, summaryOf } from '#lib/server/organization.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
  const { locals, url } = event;
  if (!locals.user) redirect(303, `/masuk?ke=${encodeURIComponent(url.pathname + url.search)}`);
  event.depends(NOTIFICATIONS_DEPENDENCY);
  const [myOrganization, inbox] = await Promise.all([
    loadMyOrganization(event),
    loadOptional<InboxPage | null>(event, '/notifications', null),
  ]);
  const organization = summaryOf(myOrganization);
  return {
    user: locals.user,
    organization,
    role: roleOf(organization?.type ?? null),
    notificationPreview: previewOf(inbox),
  };
};
