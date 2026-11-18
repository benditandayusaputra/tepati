import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

const PERMANENT_REDIRECT = 308;

export const load: PageServerLoad = () => redirect(PERMANENT_REDIRECT, '/app/pengaturan');
