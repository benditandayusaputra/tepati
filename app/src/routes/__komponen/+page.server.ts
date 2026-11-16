import { error } from '@sveltejs/kit';
import { APP_ENV } from '$app/env/public';
import type { PageServerLoad } from './$types';

const SHOWCASE_ENVIRONMENTS = new Set(['development', 'test']);

export const load: PageServerLoad = () => {
  if (!SHOWCASE_ENVIRONMENTS.has(APP_ENV)) error(404);
};
