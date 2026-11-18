import { failFrom, postJson } from '#lib/server/forms.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  default: async (event) => {
    const result = await postJson<{ email: string }>(event, '/auth/email-change/confirm', {
      token: event.params.token,
    });
    const data = result.envelope.data;
    if (result.status !== 200 || !data) return failFrom(result);
    return { email: data.email };
  },
};
