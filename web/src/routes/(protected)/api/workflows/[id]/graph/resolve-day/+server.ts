import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { apiFetch, safeJson } from '$lib/server/api';

export const GET: RequestHandler = async ({ params, url, cookies, fetch }) => {
	const token = cookies.get('token');
	const query = url.searchParams.toString();
	const path = query ? `/workflows/${params.id}/graph/resolve-day?${query}` : `/workflows/${params.id}/graph/resolve-day`;

	const response = await apiFetch(fetch, path, token, {
		method: 'GET'
	});

	const body = await safeJson<unknown>(response);
	return json(body, { status: response.status });
};
