import { redirect } from '@sveltejs/kit';
import { safeReturnPath } from '#lib/domain/return-path.ts';
import { failFrom, postJson, text } from '#lib/server/forms.ts';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals, url }) => {
  if (locals.user) redirect(303, safeReturnPath(url.searchParams.get('ke')));
};

export const actions: Actions = {
  default: async (event) => {
    const form = await event.request.formData();
    const values = {
      full_name: text(form, 'full_name'),
      email: text(form, 'email'),
      whatsapp: text(form, 'whatsapp'),
    };
    const result = await postJson(event, '/auth/register', {
      ...values,
      password: text(form, 'password'),
      is_adult: form.get('is_adult') === 'on',
      accepts_terms: form.get('accepts_terms') === 'on',
      captcha_token: text(form, 'captcha_token'),
    });
    if (result.status !== 200) return failFrom(result, values);
    redirect(303, safeReturnPath(event.url.searchParams.get('ke')));
  },
};
