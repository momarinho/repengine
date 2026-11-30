import type { PageServerLoad } from './$types';
import type { WorkflowGraph } from '$lib/graph/types';
import { apiFetch, safeJson } from '$lib/server/api';

export const load = (async ({ params, cookies, fetch }) => {
	const token = cookies.get('token');
	const response = await apiFetch(fetch, `/workflows/${params.id}/graph`, token, {
		method: 'GET'
	});

	if (!response.ok) {
		const errorStatus = response.status;
		const errorMessage =
			errorStatus === 404
				? 'Workflow not found.'
				: errorStatus === 401
					? 'Session expired.'
					: 'Failed to load workflow graph.';
		return {
			workflowId: Number(params.id),
			graph: null,
			error: errorMessage
		};
	}

	const graph = await safeJson<WorkflowGraph>(response);
	return {
		workflowId: Number(params.id),
		graph,
		error: null
	};
}) satisfies PageServerLoad;
