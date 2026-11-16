import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const values = { email: text(form, 'email') };
    const result = await postJson(event, '/auth/password-reset', {
      ...values,
      captcha_token: text(form, 'captcha_token'),
    });
    if (result.status !== 200) return failFrom(result, values);
    return { isSent: true, email: values.email };
  },
};
