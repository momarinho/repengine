import type { PageServerLoad } from './$types';
import type { Workflow } from '$lib/editor/types';
import { normalizeWorkflow } from '$lib/editor/normalize';
import { normalizePlayerRoutine } from '$lib/player/normalize';
import {
	applyGraphHydration,
	extractDayIDsFromRoutine,
	type GraphStateResponse,
	type ResolvedWorkoutDay
} from '$lib/player/graphHydration';
import type { ProgressionState } from '$lib/progression-states/types';
import type { TrainingMax } from '$lib/training-maxes/types';
import { apiFetch, safeJson } from '$lib/server/api';
import type { PaginatedWorkoutSessions, WorkoutSession } from '$lib/workout-sessions/types';

type LoadResult = {
	routine: ReturnType<typeof normalizePlayerRoutine>;
	sessionHistory: WorkoutSession[];
	progressionStates: ProgressionState[];
	trainingMaxes: TrainingMax[];
	graphState: GraphStateResponse | null;
	error: string | null;
};

export const load = (async ({ params, cookies, fetch, url }) => {
	const token = cookies.get('token');
	const workflowResponse = await apiFetch(fetch, `/workflows/${params.id}`, token, {
		method: 'GET'
	});

	if (!workflowResponse.ok) {
		const errorStatus = workflowResponse.status;
		const errorMessage =
			errorStatus === 404
				? 'Routine not found.'
				: errorStatus === 401
					? 'Your session expired.'
					: 'Failed to load workout.';

		return {
			routine: null,
			sessionHistory: [],
			progressionStates: [],
			trainingMaxes: [],
			graphState: null,
			error: errorMessage
		} satisfies LoadResult;
	}

	const workflow = normalizeWorkflow(await safeJson<Workflow>(workflowResponse));
	const baseRoutine = normalizePlayerRoutine(workflow, url.searchParams.get('section'));
	const dayIDs = extractDayIDsFromRoutine(baseRoutine);

	const [sessionsResponse, progressionResponse, tmsResponse, graphStateResponse, ...resolvedDayResponses] =
		await Promise.all([
			apiFetch(fetch, `/workflows/${params.id}/sessions?limit=30`, token, { method: 'GET' }),
			apiFetch(fetch, `/workflows/${params.id}/progression-states`, token, { method: 'GET' }),
			apiFetch(fetch, '/training-maxes', token, { method: 'GET' }),
			apiFetch(fetch, `/workflows/${params.id}/graph/state`, token, { method: 'GET' }),
			...dayIDs.map((dayId) =>
				apiFetch(fetch, `/workflows/${params.id}/graph/resolve-day?day_id=${encodeURIComponent(dayId)}`, token, {
					method: 'GET'
				})
			)
		]);

	const sessionsPayload = sessionsResponse.ok
		? await safeJson<PaginatedWorkoutSessions>(sessionsResponse)
		: null;
	const progressionPayload = progressionResponse.ok
		? await safeJson<ProgressionState[]>(progressionResponse)
		: null;
	const tmsPayload = tmsResponse.ok ? await safeJson<TrainingMax[]>(tmsResponse) : null;
	const graphStatePayload = graphStateResponse.ok
		? await safeJson<GraphStateResponse>(graphStateResponse)
		: null;

	const resolvedDays: ResolvedWorkoutDay[] = [];
	for (const res of resolvedDayResponses) {
		if (res.ok) {
			const day = await safeJson<ResolvedWorkoutDay>(res);
			if (day && Array.isArray(day.items)) {
				resolvedDays.push(day);
			}
		}
	}

	const hydrated = applyGraphHydration(
		baseRoutine,
		progressionPayload ?? [],
		resolvedDays,
		graphStatePayload
	);

	return {
		routine: hydrated.routine,
		sessionHistory: sessionsPayload?.data ?? [],
		progressionStates: hydrated.progressionStates,
		trainingMaxes: tmsPayload ?? [],
		graphState: hydrated.graphState,
		error: hydrated.routine ? null : 'Routine payload is invalid for the player.'
	} satisfies LoadResult;
}) satisfies PageServerLoad;
