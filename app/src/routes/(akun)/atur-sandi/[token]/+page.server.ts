import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const result = await postJson(event, '/auth/password-reset/confirm', {
      token: event.params.token,
      password: text(form, 'password'),
    });
    if (result.status !== 200) return failFrom(result);
    return { isChanged: true };
  },
};
