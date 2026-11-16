import { redirect } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { Actions } from './$types';

export const actions: Actions = {
  logout: async (event) => {
    await callApi(event, { method: 'POST', path: '/auth/logout' });
    redirect(303, '/masuk');
  },
};
