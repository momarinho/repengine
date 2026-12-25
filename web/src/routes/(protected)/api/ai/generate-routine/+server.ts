import { json } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { generateRoutineWithAi, type AiProviderSelection } from '$lib/server/ai';
import { parseAndValidateRoutineJson } from '$lib/editor/routineJson';
import { toWorkflowPayload } from '$lib/editor/types';

export const POST: RequestHandler = async ({ request }) => {
	const clientApiKey =
		request.headers.get('x-ai-api-key') ||
		request.headers.get('x-gemini-api-key') ||
		request.headers.get('x-openai-api-key') ||
		request.headers.get('x-anthropic-api-key') ||
		undefined;

	const clientProvider = (request.headers.get('x-ai-provider') || undefined) as
		| AiProviderSelection
		| undefined;
	const clientModel = request.headers.get('x-ai-model') || undefined;

	let body: any = {};
	try {
		body = await request.json();
	} catch {
		body = {};
	}

	try {
		const result = await generateRoutineWithAi({
			prompt: body.prompt || '',
			goal: body.goal,
			split: body.split,
			level: body.level,
			equipment: body.equipment,
			constraints: body.constraints,
			apiKey: clientApiKey || body.api_key,
			provider: clientProvider || body.provider,
			model: clientModel || body.model
		});

		// Defensive conversion into blocks (preserving Graph v2 progression & catalog slugs)
		const parsed = parseAndValidateRoutineJson(JSON.stringify(result));
		const blocks =
			parsed.success && parsed.draftBlocks ? toWorkflowPayload(parsed.draftBlocks) : [];

		return json({
			routine_name: result.name || result.routine_name || 'Generated Routine',
			description: result.description || '',
			days: (result.sections || result.days || []).map((s: any, idx: number) => ({
				day_name: s.title || s.day_name || `Day ${idx + 1}`,
				exercises: (s.blocks || s.exercises || [])
					.filter((b: any) =>
						b.node_type_slug === 'exercise' ||
						b.node_type_slug === 'superset' ||
						b.node_type_slug === 'wave' ||
						b.exercise_name ||
						b.name
					)
					.map((b: any) => {
						if (b.node_type_slug === 'superset') {
							return {
								name: `${b.exercise_a_name || 'Exercise A'} + ${b.exercise_b_name || 'Exercise B'}`,
								sets: b.sets || 3,
								reps: `${b.reps_a || '5-8'} / ${b.reps_b || '5-8'}`,
								target_load: Number(b.start_load_b || b.start_load_a || 0),
								rest_seconds: Number(b.rest_seconds || 90),
								progression: `A +${b.increment_a ?? 2.5}kg / B +${b.increment_b ?? 2.5}kg`
							};
						}
						return {
							name: b.exercise_name || b.name || 'Exercise',
							exercise_slug: b.exercise_slug,
							sets: b.sets || 3,
							reps: String(b.reps || b.week_1_reps || '8-10'),
							target_load: Number(b.load_value || b.target_load || 0),
							rest_seconds: Number(b.rest_seconds || 90),
							progression: b.progression?.type
								? `${b.progression.type}${b.progression.increment ? ` (+${b.progression.increment}kg)` : ''}`
								: undefined
						};
					})
			})),
			blocks
		});
	} catch (err: any) {
		return json({ error: err?.message || 'Failed to generate routine' }, { status: 500 });
	}
};
