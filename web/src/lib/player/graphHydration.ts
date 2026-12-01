import type { PlayerBlock, PlayerRoutine } from '$lib/player/types';
import type { ProgressionState } from '$lib/progression-states/types';

export type GraphExerciseState = {
	load?: number;
	stage?: string;
	reps?: string;
	min_reps?: number;
	max_reps?: number;
	sets?: number;
	consecutive_successes?: number;
	consecutive_failures?: number;
	at_equipment_cap?: boolean;
};

export type GraphStateResponse = {
	workflow_id?: number;
	user_id?: number;
	current_day_id?: string;
	cycle_count?: number;
	week_count?: number;
	variables?: Record<string, unknown>;
	training_maxes?: Record<string, number>;
	exercise_states?: Record<string, GraphExerciseState>;
};

export type ResolvedWorkoutItem = {
	node_id: string;
	type: string;
	exercise_name?: string;
	target_load?: number;
	load_unit?: string;
	sets?: number;
	target_reps?: string;
	min_reps?: number;
	max_reps?: number;
	target_rpe?: number;
	rest_seconds?: number;
	notes?: string;
	equipment_cap?: number;
	at_equipment_cap?: boolean;
	warmup_sets?: Array<{ set_number: number; percentage: number; load: number; reps: number }>;
	duration?: number;
	exercise_a_name?: string;
	exercise_b_name?: string;
	target_load_a?: number;
	target_load_b?: number;
	load_unit_a?: string;
	load_unit_b?: string;
	reps_a?: string;
	reps_b?: string;
	min_reps_a?: number;
	max_reps_a?: number;
	min_reps_b?: number;
	max_reps_b?: number;
	equipment_cap_a?: number;
	equipment_cap_b?: number;
	at_equipment_cap_a?: boolean;
	at_equipment_cap_b?: boolean;
};

export type ResolvedWorkoutDay = {
	day_id: string;
	day_name: string;
	subtitle?: string;
	estimated_minutes?: number;
	items: ResolvedWorkoutItem[];
};

function formatLoadValue(val: number, unit: string): string {
	const clean = Number.isInteger(val) ? String(val) : String(Number(val.toFixed(2)));
	return `${clean} ${unit || 'kg'}`.trim();
}

function findExerciseState(
	states: Record<string, GraphExerciseState> | undefined,
	name: string | undefined
): GraphExerciseState | undefined {
	if (!states || !name) return undefined;
	if (states[name]) return states[name];
	const needle = name.trim().toLowerCase();
	for (const [k, v] of Object.entries(states)) {
		if (k.trim().toLowerCase() === needle) return v;
	}
	return undefined;
}

export function extractDayIDsFromRoutine(routine: PlayerRoutine | null): string[] {
	if (!routine) return [];
	const ids: string[] = [];
	const seen = new Set<string>();
	let fallbackIdx = 1;
	for (const block of routine.blocks) {
		if (block.node_type_slug !== 'section') continue;
		const nodeId = typeof block.data?.node_id === 'string' && block.data.node_id.trim() !== ''
			? block.data.node_id.trim()
			: `day_${fallbackIdx}`;
		fallbackIdx += 1;
		if (!seen.has(nodeId)) {
			seen.add(nodeId);
			ids.push(nodeId);
		}
	}
	return ids;
}

export function applyGraphHydration(
	routine: PlayerRoutine | null,
	existingStates: ProgressionState[],
	resolvedDays: ResolvedWorkoutDay[],
	graphState: GraphStateResponse | null
): {
	routine: PlayerRoutine | null;
	progressionStates: ProgressionState[];
	graphState: GraphStateResponse | null;
} {
	if (!routine) {
		return { routine: null, progressionStates: existingStates, graphState };
	}

	const resolvedByNodeId = new Map<string, ResolvedWorkoutItem>();
	for (const day of resolvedDays) {
		for (const item of day?.items ?? []) {
			if (item?.node_id) {
				resolvedByNodeId.set(item.node_id, item);
			}
		}
	}

	const exStates = graphState?.exercise_states;
	if (resolvedByNodeId.size === 0 && (!exStates || Object.keys(exStates).length === 0)) {
		return { routine, progressionStates: existingStates, graphState };
	}

	const statesByBlockId = new Map<number, ProgressionState>();
	const otherStates: ProgressionState[] = [];
	for (const st of existingStates) {
		if (st.workflow_block_id > 0) {
			statesByBlockId.set(st.workflow_block_id, {
				...st,
				metadata: { ...(st.metadata ?? {}) }
			});
		} else {
			otherStates.push(st);
		}
	}

	const nowIso = new Date().toISOString();

	const hydratedBlocks: PlayerBlock[] = routine.blocks.map((block) => {
		const data = { ...(block.data ?? {}) };
		const nodeId = typeof data.node_id === 'string' ? data.node_id : '';
		const resolved = nodeId ? resolvedByNodeId.get(nodeId) : undefined;

		if (block.node_type_slug === 'superset') {
			const exA = (typeof data.exercise_a_name === 'string' ? data.exercise_a_name : resolved?.exercise_a_name) ?? '';
			const exB = (typeof data.exercise_b_name === 'string' ? data.exercise_b_name : resolved?.exercise_b_name) ?? '';
			const unitA = (typeof data.load_unit_a === 'string' && data.load_unit_a) || resolved?.load_unit_a || 'kg';
			const unitB = (typeof data.load_unit_b === 'string' && data.load_unit_b) || resolved?.load_unit_b || 'kg';

			const stateA = findExerciseState(exStates, exA);
			const stateB = findExerciseState(exStates, exB);

			const loadA = resolved?.target_load_a !== undefined
				? resolved.target_load_a
				: stateA?.load !== undefined
					? stateA.load
					: typeof data.start_load_a === 'number'
						? data.start_load_a
						: undefined;
			const loadB = resolved?.target_load_b !== undefined
				? resolved.target_load_b
				: stateB?.load !== undefined
					? stateB.load
					: typeof data.start_load_b === 'number'
						? data.start_load_b
						: undefined;

			const repsA = stateA?.reps || resolved?.reps_a || (typeof data.reps_a === 'string' ? data.reps_a : undefined);
			const repsB = stateB?.reps || resolved?.reps_b || (typeof data.reps_b === 'string' ? data.reps_b : undefined);
			const atCapA = Boolean(resolved?.at_equipment_cap_a || stateA?.at_equipment_cap);
			const atCapB = Boolean(resolved?.at_equipment_cap_b || stateB?.at_equipment_cap);

			if (loadA !== undefined) data.start_load_a = loadA;
			if (loadB !== undefined) data.start_load_b = loadB;
			if (repsA) data.reps_a = repsA;
			if (repsB) data.reps_b = repsB;
			if (atCapA) data.at_equipment_cap_a = true;
			if (atCapB) data.at_equipment_cap_b = true;

			if (block.workflowBlockID && (stateA || stateB || resolved)) {
				const prev = statesByBlockId.get(block.workflowBlockID);
				const meta: Record<string, unknown> = { ...(prev?.metadata ?? {}), graph_source: true };
				if (stateA && loadA !== undefined) {
					meta.suggested_load_a = formatLoadValue(loadA, unitA);
				} else if (resolved && resolved.target_load_a !== undefined && resolved.target_load_a > 0) {
					meta.suggested_load_a = formatLoadValue(resolved.target_load_a, unitA);
				}
				if (stateB && loadB !== undefined) {
					meta.suggested_load_b = formatLoadValue(loadB, unitB);
				} else if (resolved && resolved.target_load_b !== undefined && resolved.target_load_b > 0) {
					meta.suggested_load_b = formatLoadValue(resolved.target_load_b, unitB);
				}
				if (stateA?.reps) meta.suggested_reps_a = stateA.reps;
				if (stateB?.reps) meta.suggested_reps_b = stateB.reps;
				meta.at_equipment_cap_a = atCapA;
				meta.at_equipment_cap_b = atCapB;

				const hasGraphOverride = Boolean(stateA || stateB);
				if (hasGraphOverride || !prev) {
					const dispA = typeof meta.suggested_load_a === 'string'
						? meta.suggested_load_a
						: loadA !== undefined
							? formatLoadValue(loadA, unitA)
							: 'BW';
					const dispB = typeof meta.suggested_load_b === 'string'
						? meta.suggested_load_b
						: loadB !== undefined
							? formatLoadValue(loadB, unitB)
							: 'BW';
					const outcome =
						(stateA?.consecutive_failures ?? 0) > 0 || (stateB?.consecutive_failures ?? 0) > 0
							? 'maintain'
							: 'increase';

					statesByBlockId.set(block.workflowBlockID, {
						id: prev?.id ?? -block.workflowBlockID,
						user_id: prev?.user_id ?? 0,
						workflow_id: routine.id,
						workflow_block_id: block.workflowBlockID,
						block_key: prev?.block_key ?? nodeId,
						node_type_slug: block.node_type_slug,
						state_type: 'linear',
						exercise_name: block.title,
						outcome,
						current_load: prev?.current_load ?? `${dispA} / ${dispB}`,
						suggested_load: `${dispA} / ${dispB}`,
						current_week: prev?.current_week ?? (graphState?.week_count ?? 1),
						suggested_week: prev?.suggested_week ?? (graphState?.week_count ?? 1),
						suggested_intensity_offset: prev?.suggested_intensity_offset ?? '0',
						avg_actual_rpe: prev?.avg_actual_rpe ?? '',
						avg_actual_rir: prev?.avg_actual_rir ?? '',
						last_session_id: prev?.last_session_id ?? 0,
						last_log_count: prev?.last_log_count ?? 0,
						summary: atCapA || atCapB ? 'Graph Engine • Cap atingido' : 'Atualizado pelo Graph Engine v2',
						metadata: meta,
						created_at: prev?.created_at ?? nowIso,
						updated_at: nowIso
					});
				}
			}

			return { ...block, data };
		}

		if (
			block.node_type_slug === 'exercise' ||
			block.node_type_slug === 'linear_progression' ||
			block.node_type_slug === 'wave'
		) {
			const exName = (typeof data.exercise_name === 'string' ? data.exercise_name : resolved?.exercise_name) ?? '';
			const exState = findExerciseState(exStates, exName);
			const unit = block.loadUnit || (typeof data.load_unit === 'string' ? data.load_unit : undefined) || resolved?.load_unit || 'kg';

			const nextLoad =
				exState?.load !== undefined && exState.load > 0
					? exState.load
					: resolved?.target_load !== undefined && resolved.target_load > 0
						? resolved.target_load
						: block.load;
			const nextSets =
				exState?.sets && exState.sets > 0
					? exState.sets
					: resolved?.sets && resolved.sets > 0
						? resolved.sets
						: block.sets;
			const nextReps = exState?.reps || resolved?.target_reps || block.reps;
			const atCap = Boolean(exState?.at_equipment_cap || resolved?.at_equipment_cap);

			if (nextLoad !== undefined) data.target_load = nextLoad;
			if (nextSets !== undefined) data.sets = nextSets;
			if (nextReps) data.reps = nextReps;
			if (atCap) data.at_equipment_cap = true;
			if (resolved?.warmup_sets) data.warmup_sets = resolved.warmup_sets;

			if (block.workflowBlockID && (exState || (resolved && resolved.target_load !== undefined && resolved.target_load > 0))) {
				const prev = statesByBlockId.get(block.workflowBlockID);
				const meta: Record<string, unknown> = { ...(prev?.metadata ?? {}), graph_source: true };
				if (nextSets !== undefined) meta.sets_planned = nextSets;
				if (nextReps) meta.reps_planned = nextReps;
				if (exState?.stage) meta.stage = exState.stage;
				meta.at_equipment_cap = atCap;

				const formattedLoad = nextLoad !== undefined ? formatLoadValue(nextLoad, unit) : (prev?.suggested_load ?? '');
				const outcome = (exState?.consecutive_failures ?? 0) > 0 ? 'maintain' : 'increase';

				if (exState || !prev) {
					statesByBlockId.set(block.workflowBlockID, {
						id: prev?.id ?? -block.workflowBlockID,
						user_id: prev?.user_id ?? 0,
						workflow_id: routine.id,
						workflow_block_id: block.workflowBlockID,
						block_key: prev?.block_key ?? nodeId,
						node_type_slug: block.node_type_slug,
						state_type: block.node_type_slug === 'wave' ? 'wave' : 'linear',
						exercise_name: exName || block.title,
						outcome,
						current_load: prev?.current_load ?? formattedLoad,
						suggested_load: formattedLoad,
						current_week: prev?.current_week ?? (graphState?.week_count ?? 1),
						suggested_week: prev?.suggested_week ?? (graphState?.week_count ?? 1),
						suggested_intensity_offset: prev?.suggested_intensity_offset ?? '0',
						avg_actual_rpe: prev?.avg_actual_rpe ?? '',
						avg_actual_rir: prev?.avg_actual_rir ?? '',
						last_session_id: prev?.last_session_id ?? 0,
						last_log_count: prev?.last_log_count ?? 0,
						summary: exState?.stage
							? `Estágio ${exState.stage} • ${nextSets ?? ''}x${nextReps ?? ''}`
							: atCap
								? 'Graph Engine • Cap atingido'
								: 'Atualizado pelo Graph Engine v2',
						metadata: meta,
						created_at: prev?.created_at ?? nowIso,
						updated_at: nowIso
					});
				}
			}

			return {
				...block,
				load: nextLoad,
				sets: nextSets,
				reps: nextReps,
				loadUnit: unit,
				data
			};
		}

		return block;
	});

	return {
		routine: {
			...routine,
			blocks: hydratedBlocks
		},
		progressionStates: [...statesByBlockId.values(), ...otherStates],
		graphState
	};
}
