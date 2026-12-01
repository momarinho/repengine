import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';

export const load = (async ({ params }) => {
	throw redirect(307, `/workflows/${params.id}/edit`);
}) satisfies PageServerLoad;
