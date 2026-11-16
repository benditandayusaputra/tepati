import { loadCategories } from '#lib/server/regions.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({ categories: await loadCategories(event) });
