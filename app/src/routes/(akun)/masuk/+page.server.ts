import { redirect } from '@sveltejs/kit';
import { safeReturnPath } from '#lib/domain/return-path.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals, url }) => {
  const returnPath = safeReturnPath(url.searchParams.get('ke'));
  if (locals.user) redirect(303, returnPath);
  return { returnPath };
};

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const values = { email: text(form, 'email') };
    const result = await postJson(event, '/auth/login', {
      ...values,
      password: text(form, 'password'),
      captcha_token: text(form, 'captcha_token'),
    });
    if (result.status !== 200) return failFrom(result, values);
    redirect(303, safeReturnPath(event.url.searchParams.get('ke')));
  },
};
