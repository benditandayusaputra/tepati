import { failFrom, postJson } from '#lib/server/forms.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  default: async (event) => {
    const result = await postJson(event, '/auth/verify-email', { token: event.params.token });
    if (result.status !== 200) return failFrom(result);
    return { isVerified: true };
  },
};
