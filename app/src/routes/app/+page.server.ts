import { callApi } from '#lib/server/api.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions } from './$types';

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
