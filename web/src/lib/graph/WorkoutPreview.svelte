<script lang="ts">
	import { onMount } from 'svelte';
	import type {
		GraphPreviewResponse,
		GraphSimulateResponse,
		GraphState,
		ResolvedWorkoutDay,
		ResolvedWorkoutItem,
		WorkflowGraph,
		WorkoutSessionLog
	} from './types';

	interface Props {
		workflowId: number;
		graph: WorkflowGraph;
		onOpenDemo?: (name: string, slug?: string) => void;
	}

	let { workflowId, graph, onOpenDemo }: Props = $props();

	type SimItemInput = {
		key: string;
		node_id: string;
		exercise_name: string;
		prescribed_sets: number;
		sets_completed: number;
		actual_load: number;
		target_load: number;
		load_unit: string;
		failed: boolean;
		rpe: number;
		amrap_reps: number;
	};

	type DiffRow = {
		label: string;
		beforeLoad: number;
		afterLoad: number;
		unit: string;
		beforeScheme: string;
		afterScheme: string;
		atCap: boolean;
		changed: boolean;
	};

	let isLoading = $state(false);
	let isSimulating = $state(false);
	let errorMessage = $state<string | null>(null);

	let activeState = $state<GraphState | null>(null);
	let resolvedDays = $state<ResolvedWorkoutDay[]>([]);
	let simStepCount = $state(0);

	let selectedDayFilter = $state<string>('all');
	let simDayId = $state<string>('');
	let simInputs = $state<SimItemInput[]>([]);
	let simResponse = $state<GraphSimulateResponse | null>(null);

	const visibleDays = $derived(
		selectedDayFilter === 'all'
			? resolvedDays
			: resolvedDays.filter((d) => d.day_id === selectedDayFilter)
	);

	const totalExercisesCount = $derived(
		resolvedDays.reduce(
			(sum, d) => sum + d.items.filter((it) => it.type !== 'rest').length,
			0
		)
	);

	const totalWorkingSetsCount = $derived(
		resolvedDays.reduce(
			(sum, d) =>
				sum +
				d.items.reduce((s, it) => {
					if (it.type === 'exercise' || it.type === 'superset') return s + (it.sets || 3);
					if (it.type === 'exercise_timed') return s + 1;
					return s;
				}, 0),
			0
		)
	);

	const totalEstimatedMinutes = $derived(
		resolvedDays.reduce((sum, d) => sum + (d.estimated_minutes || 0), 0)
	);

	const currentNextDayName = $derived.by(() => {
		const curId = activeState?.current_day_id;
		const match = resolvedDays.find((d) => d.day_id === curId);
		return match?.day_name || curId || 'Day 1';
	});

	const selectedSimDay = $derived(
		resolvedDays.find((d) => d.day_id === simDayId) || resolvedDays[0] || null
	);

	function buildSimInputsForDay(day: ResolvedWorkoutDay | null): SimItemInput[] {
		if (!day) return [];
		const inputs: SimItemInput[] = [];
		for (const it of day.items) {
			if (it.type === 'exercise') {
				const sets = it.sets || 3;
				const load = it.target_load ?? 0;
				inputs.push({
					key: `${it.node_id}`,
					node_id: it.node_id,
					exercise_name: it.exercise_name || 'Exercise',
					prescribed_sets: sets,
					sets_completed: sets,
					actual_load: load,
					target_load: load,
					load_unit: it.load_unit || 'kg',
					failed: false,
					rpe: it.target_rpe ?? 8.0,
					amrap_reps: it.max_reps ?? 8
				});
			} else if (it.type === 'superset') {
				const sets = it.sets || 3;
				const loadA = it.target_load_a ?? 0;
				const loadB = it.target_load_b ?? 0;
				if (it.exercise_a_name) {
					inputs.push({
						key: `${it.node_id}__a`,
						node_id: it.node_id,
						exercise_name: it.exercise_a_name,
						prescribed_sets: sets,
						sets_completed: sets,
						actual_load: loadA,
						target_load: loadA,
						load_unit: it.load_unit_a || 'kg',
						failed: false,
						rpe: 8.0,
						amrap_reps: it.max_reps_a ?? 8
					});
				}
				if (it.exercise_b_name) {
					inputs.push({
						key: `${it.node_id}__b`,
						node_id: it.node_id,
						exercise_name: it.exercise_b_name,
						prescribed_sets: sets,
						sets_completed: sets,
						actual_load: loadB,
						target_load: loadB,
						load_unit: it.load_unit_b || 'kg',
						failed: false,
						rpe: 8.0,
						amrap_reps: it.max_reps_b ?? 8
					});
				}
			}
		}
		return inputs;
	}

	function syncSimDayAndInputs(preserveSelection = true) {
		if (resolvedDays.length === 0) {
			simDayId = '';
			simInputs = [];
			return;
		}
		const hasCurrent = preserveSelection && resolvedDays.some((d) => d.day_id === simDayId);
		if (!hasCurrent) {
			const stateDay = activeState?.current_day_id;
			const matchState = resolvedDays.find((d) => d.day_id === stateDay);
			simDayId = matchState ? matchState.day_id : resolvedDays[0].day_id;
		}
		const dayObj = resolvedDays.find((d) => d.day_id === simDayId) || resolvedDays[0];
		simInputs = buildSimInputsForDay(dayObj);
	}

	export async function loadPreview(customState?: GraphState | null) {
		isLoading = true;
		errorMessage = null;
		simResponse = null;

		try {
			const snapshotGraph = $state.snapshot(graph);
			const payload: Record<string, unknown> = { graph: snapshotGraph };
			if (customState) {
				payload.state = $state.snapshot(customState);
			}

			const res = await fetch(`/api/workflows/${workflowId}/graph/preview`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});

			const data = await res.json().catch(() => null);
			if (!res.ok) {
				errorMessage = data?.message || 'Unable to generate workout preview.';
				return;
			}

			const parsed = data as GraphPreviewResponse;
			activeState = parsed.state;
			resolvedDays = parsed.days || [];
			if (selectedDayFilter !== 'all' && !resolvedDays.some((d) => d.day_id === selectedDayFilter)) {
				selectedDayFilter = 'all';
			}
			syncSimDayAndInputs(false);
		} catch (e: any) {
			errorMessage = e?.message || 'Network error while generating preview.';
		} finally {
			isLoading = false;
		}
	}

	async function runDryRunSimulation() {
		if (!selectedSimDay) return;
		isSimulating = true;
		errorMessage = null;

		try {
			const logs: WorkoutSessionLog[] = simInputs.map((inp) => ({
				exercise_node_id: inp.node_id,
				exercise_name: inp.exercise_name,
				sets_completed: inp.sets_completed,
				sets_prescribed: inp.prescribed_sets,
				actual_load: inp.actual_load,
				target_load: inp.target_load,
				failed: inp.failed,
				rpe: inp.rpe,
				amrap_reps: inp.amrap_reps
			}));

			const res = await fetch(`/api/workflows/${workflowId}/graph/simulate`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					graph: $state.snapshot(graph),
					state: activeState ? $state.snapshot(activeState) : undefined,
					day_id: selectedSimDay.day_id,
					logs
				})
			});

			const data = await res.json().catch(() => null);
			if (!res.ok) {
				errorMessage = data?.message || 'Failed to simulate progression.';
				return;
			}

			simResponse = data as GraphSimulateResponse;
		} catch (e: any) {
			errorMessage = e?.message || 'Network error while simulating session.';
		} finally {
			isSimulating = false;
		}
	}

	function applySimulationAndStep() {
		if (!simResponse) return;
		activeState = simResponse.evaluation.next_state;
		resolvedDays = simResponse.next_days || [];
		simStepCount += 1;
		simResponse = null;
		syncSimDayAndInputs(false);
	}

	function resetSimulationToLive() {
		simStepCount = 0;
		simResponse = null;
		void loadPreview(null);
	}

	function applyPreset(preset: 'pass' | 'fail' | 'high_rpe' | 'amrap_pr') {
		simInputs = simInputs.map((item) => {
			if (preset === 'pass') {
				return {
					...item,
					failed: false,
					sets_completed: item.prescribed_sets,
					rpe: 8.0,
					amrap_reps: Math.max(item.amrap_reps, 8)
				};
			}
			if (preset === 'fail') {
				return {
					...item,
					failed: true,
					sets_completed: Math.max(1, item.prescribed_sets - 1),
					rpe: 10.0,
					amrap_reps: 2
				};
			}
			if (preset === 'high_rpe') {
				return {
					...item,
					failed: false,
					sets_completed: item.prescribed_sets,
					rpe: 9.5,
					amrap_reps: 5
				};
			}
			return {
				...item,
				failed: false,
				sets_completed: item.prescribed_sets,
				rpe: 8.5,
				amrap_reps: 15
			};
		});
	}

	const diffRows = $derived.by<DiffRow[]>(() => {
		if (!simResponse || !selectedSimDay) return [];
		const afterDay = simResponse.next_days.find((d) => d.day_id === selectedSimDay.day_id);
		if (!afterDay) return [];

		const rows: DiffRow[] = [];
		const afterByNode = new Map<string, ResolvedWorkoutItem>();
		for (const it of afterDay.items) {
			afterByNode.set(it.node_id, it);
		}

		for (const before of selectedSimDay.items) {
			const after = afterByNode.get(before.node_id);
			if (!after) continue;

			if (before.type === 'exercise') {
				const bLoad = before.target_load ?? 0;
				const aLoad = after.target_load ?? 0;
				const bScheme = `${before.sets ?? 3}×${before.target_reps ?? '5'}`;
				const aScheme = `${after.sets ?? 3}×${after.target_reps ?? '5'}`;
				rows.push({
					label: before.exercise_name || 'Exercise',
					beforeLoad: bLoad,
					afterLoad: aLoad,
					unit: before.load_unit || 'kg',
					beforeScheme: bScheme,
					afterScheme: aScheme,
					atCap: Boolean(after.at_equipment_cap),
					changed: bLoad !== aLoad || bScheme !== aScheme || Boolean(after.at_equipment_cap) !== Boolean(before.at_equipment_cap)
				});
			} else if (before.type === 'superset') {
				const bLoadA = before.target_load_a ?? 0;
				const aLoadA = after.target_load_a ?? 0;
				const bSchA = `${before.sets ?? 3}×${before.reps_a ?? '5-8'}`;
				const aSchA = `${after.sets ?? 3}×${after.reps_a ?? '5-8'}`;
				rows.push({
					label: `${before.exercise_a_name || 'Exercise A'} (Superset A)`,
					beforeLoad: bLoadA,
					afterLoad: aLoadA,
					unit: before.load_unit_a || 'kg',
					beforeScheme: bSchA,
					afterScheme: aSchA,
					atCap: Boolean(after.at_equipment_cap_a),
					changed: bLoadA !== aLoadA || bSchA !== aSchA
				});

				const bLoadB = before.target_load_b ?? 0;
				const aLoadB = after.target_load_b ?? 0;
				const bSchB = `${before.sets ?? 3}×${before.reps_b ?? '5-8'}`;
				const aSchB = `${after.sets ?? 3}×${after.reps_b ?? '5-8'}`;
				rows.push({
					label: `${before.exercise_b_name || 'Exercise B'} (Superset B)`,
					beforeLoad: bLoadB,
					afterLoad: aLoadB,
					unit: before.load_unit_b || 'kg',
					beforeScheme: bSchB,
					afterScheme: aSchB,
					atCap: Boolean(after.at_equipment_cap_b),
					changed: bLoadB !== aLoadB || bSchB !== aSchB
				});
			}
		}

		return rows;
	});

	function formatLoad(load: number | undefined, unit: string | undefined): string {
		if (load === undefined || load === null || load === 0) return 'BW';
		return `${load} ${unit || 'kg'}`;
	}

	onMount(() => {
		void loadPreview(null);
	});
</script>

<div class="flex-1 overflow-y-auto bg-background p-4 sm:p-6">
	<div class="mx-auto max-w-6xl space-y-6">
		<!-- Top Overview Header -->
		<section class="rounded-3xl border border-outline-variant/20 bg-surface-container-low p-5 sm:p-6 shadow-md">
			<div class="flex flex-wrap items-start justify-between gap-4">
				<div class="space-y-1.5">
					<div class="flex flex-wrap items-center gap-2">
						<span class="inline-flex items-center gap-1 rounded-full border border-primary/30 bg-primary/10 px-2.5 py-0.5 text-[10px] font-bold uppercase tracking-wider text-primary">
							<span class="material-symbols-outlined text-xs">visibility</span>
							Live Preview
						</span>
						<span class="inline-flex items-center gap-1 rounded-full border border-tertiary/30 bg-tertiary/10 px-2.5 py-0.5 text-[10px] font-bold uppercase tracking-wider text-tertiary">
							Dry-Run • No DB Changes
						</span>
						{#if simStepCount > 0}
							<span class="inline-flex items-center gap-1 rounded-full border border-secondary/30 bg-secondary/15 px-2.5 py-0.5 text-[10px] font-bold uppercase tracking-wider text-secondary">
								Simulated +{simStepCount} {simStepCount === 1 ? 'session' : 'sessions'}
							</span>
						{/if}
					</div>
					<h2 class="font-headline text-xl sm:text-2xl font-bold text-on-surface tracking-tight">
						{graph.name || 'Workout Routine Preview'}
					</h2>
					{#if graph.description}
						<p class="text-xs text-on-surface-variant max-w-3xl leading-relaxed">{graph.description}</p>
					{/if}
				</div>

				<div class="flex flex-wrap items-center gap-2">
					{#if simStepCount > 0}
						<button
							type="button"
							class="inline-flex items-center gap-1.5 rounded-xl border border-warning/30 bg-warning/10 px-3.5 py-2 text-xs font-bold text-warning hover:bg-warning/20 transition-colors cursor-pointer"
							onclick={resetSimulationToLive}
						>
							<span class="material-symbols-outlined text-sm">restart_alt</span>
							<span>Reset to Live State</span>
						</button>
					{/if}
					<button
						type="button"
						class="inline-flex items-center gap-1.5 rounded-xl bg-surface-container-high border border-outline-variant/25 px-3.5 py-2 text-xs font-bold text-on-surface hover:bg-surface-container-highest transition-colors cursor-pointer disabled:opacity-50"
						onclick={() => loadPreview(simStepCount > 0 ? activeState : null)}
						disabled={isLoading}
					>
						<span class="material-symbols-outlined text-sm {isLoading ? 'animate-spin' : ''}">refresh</span>
						<span>{isLoading ? 'Resolving...' : 'Refresh Preview'}</span>
					</button>
				</div>
			</div>

			<!-- Quick Metrics Strip -->
			<div class="mt-5 grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5">
					<p class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Days in Split</p>
					<p class="mt-1 font-headline text-xl font-bold text-on-surface">{resolvedDays.length}</p>
				</div>
				<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5">
					<p class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Movements</p>
					<p class="mt-1 font-headline text-xl font-bold text-on-surface">{totalExercisesCount}</p>
				</div>
				<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5">
					<p class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Total Sets</p>
					<p class="mt-1 font-headline text-xl font-bold text-primary">
						{totalWorkingSetsCount}
						{#if totalEstimatedMinutes > 0}
							<span class="text-xs font-normal text-on-surface-variant">• ~{totalEstimatedMinutes}m/wk</span>
						{/if}
					</p>
				</div>
				<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5">
					<p class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Up Next in Cycle</p>
					<p class="mt-1 font-headline text-sm sm:text-base font-bold text-secondary truncate" title={currentNextDayName}>
						{currentNextDayName}
					</p>
				</div>
			</div>

			<!-- Day Filter Tabs -->
			{#if resolvedDays.length > 0}
				<div class="mt-5 flex flex-wrap items-center gap-2 pt-4 border-t border-outline-variant/20">
					<button
						type="button"
						class="rounded-full px-3.5 py-1.5 text-xs font-bold transition-all cursor-pointer {selectedDayFilter === 'all' ? 'bg-primary text-on-primary shadow-sm' : 'bg-surface-container text-on-surface-variant hover:bg-surface-container-high hover:text-on-surface'}"
						onclick={() => (selectedDayFilter = 'all')}
					>
						All Days ({resolvedDays.length})
					</button>
					{#each resolvedDays as day}
						{@const isUpNext = activeState?.current_day_id === day.day_id}
						<button
							type="button"
							class="inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold transition-all cursor-pointer {selectedDayFilter === day.day_id ? 'bg-primary text-on-primary shadow-sm' : 'bg-surface-container text-on-surface-variant hover:bg-surface-container-high hover:text-on-surface'}"
							onclick={() => {
								selectedDayFilter = day.day_id;
								simDayId = day.day_id;
								simInputs = buildSimInputsForDay(day);
								simResponse = null;
							}}
						>
							<span>{day.day_name || day.day_id}</span>
							{#if isUpNext}
								<span class="h-1.5 w-1.5 rounded-full {selectedDayFilter === day.day_id ? 'bg-on-primary' : 'bg-secondary'}"></span>
							{/if}
						</button>
					{/each}
				</div>
			{/if}
		</section>

		{#if errorMessage}
			<div class="rounded-2xl border border-error/30 bg-error/10 p-4 text-xs sm:text-sm text-error flex items-center gap-2.5">
				<span class="material-symbols-outlined text-lg shrink-0">error</span>
				<span>{errorMessage}</span>
			</div>
		{/if}

		<!-- Main Split Layout: Left = Final Workout Sheet, Right = Dry-Run Progression Simulator -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
			<!-- Workout Sheet (7 cols) -->
			<div class="lg:col-span-7 space-y-5">
				{#if isLoading && resolvedDays.length === 0}
					<div class="rounded-3xl border border-outline-variant/20 bg-surface-container-low p-10 text-center text-sm text-on-surface-variant">
						Resolving workout prescriptions...
					</div>
				{:else if visibleDays.length === 0}
					<div class="rounded-3xl border border-dashed border-outline-variant/30 bg-surface-container-low p-10 text-center">
						<span class="material-symbols-outlined text-4xl text-on-surface-variant">calendar_today</span>
						<p class="mt-2 font-headline text-base font-bold text-on-surface">No workout days found</p>
						<p class="mt-1 text-xs text-on-surface-variant">Add a Workout Day node on the Canvas to preview the athlete sheet.</p>
					</div>
				{:else}
					{#each visibleDays as day}
						{@const isUpNext = activeState?.current_day_id === day.day_id}
						{@const exerciseItems = day.items.filter((i) => i.type !== 'rest')}
						{@const daySets = day.items.reduce((s, i) => s + (i.type === 'exercise' || i.type === 'superset' ? (i.sets || 3) : 0), 0)}
						<article class="rounded-3xl border {isUpNext ? 'border-secondary/40' : 'border-outline-variant/20'} bg-surface-container-low p-5 shadow-md space-y-4">
							<div class="flex flex-wrap items-start justify-between gap-3 pb-3 border-b border-outline-variant/20">
								<div class="min-w-0 flex-1">
									<div class="flex flex-wrap items-center gap-2">
										<span class="text-[10px] font-bold uppercase tracking-wider text-tertiary font-mono">{day.day_id}</span>
										{#if isUpNext}
											<span class="rounded-full bg-secondary/15 border border-secondary/30 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-secondary">
												Next Up
											</span>
										{/if}
									</div>
									<h3 class="mt-1 font-headline text-lg font-bold text-on-surface">{day.day_name || day.day_id}</h3>
									{#if day.subtitle}
										<p class="mt-0.5 text-xs text-on-surface-variant leading-relaxed">{day.subtitle}</p>
									{/if}
								</div>
								<div class="flex items-center gap-2 shrink-0 text-[11px] font-semibold text-on-surface-variant">
									<span class="rounded-lg bg-surface-container px-2.5 py-1 border border-outline-variant/20">
										{exerciseItems.length} {exerciseItems.length === 1 ? 'item' : 'items'}
									</span>
									<span class="rounded-lg bg-surface-container px-2.5 py-1 border border-outline-variant/20">
										{daySets} sets
									</span>
									{#if day.estimated_minutes}
										<span class="rounded-lg bg-surface-container px-2.5 py-1 border border-outline-variant/20">
											~{day.estimated_minutes}m
										</span>
									{/if}
								</div>
							</div>

							{#if day.items.length === 0}
								<div class="rounded-2xl border border-dashed border-outline-variant/25 bg-surface-container/50 p-5 text-center text-xs text-on-surface-variant">
									No connected blocks in this day yet. Connect edges from the Day port on the Canvas.
								</div>
							{:else}
								<div class="space-y-2.5">
									{#each day.items as item, idx}
										{#if item.type === 'rest'}
											<div class="flex items-center gap-2 px-3 py-1 text-[11px] text-on-surface-variant">
												<div class="h-px flex-1 bg-outline-variant/20"></div>
												<span class="inline-flex items-center gap-1 rounded-full bg-surface-container px-2.5 py-0.5 border border-outline-variant/20 font-mono text-[10px]">
													<span class="material-symbols-outlined text-xs text-secondary">timer_pause</span>
													Rest {item.rest_seconds || 90}s
												</span>
												<div class="h-px flex-1 bg-outline-variant/20"></div>
											</div>
										{:else if item.type === 'exercise_timed'}
											<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5 space-y-2">
												<div class="flex items-start justify-between gap-3">
													<div class="flex items-start gap-2.5 min-w-0">
														<span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-tertiary/15 text-tertiary text-xs font-bold">
															<span class="material-symbols-outlined text-sm">timer</span>
														</span>
														<div class="min-w-0">
															<div class="font-headline text-sm font-bold text-on-surface">{item.exercise_name || 'Timed Effort'}</div>
															<div class="mt-0.5 text-xs font-mono text-tertiary font-semibold">{item.duration || 30}s hold / interval</div>
														</div>
													</div>
													{#if onOpenDemo && item.exercise_name}
														<button
															type="button"
															class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-primary/30 bg-primary/10 px-2 py-1 text-[10px] font-bold text-primary hover:bg-primary/20 cursor-pointer"
															onclick={() => onOpenDemo?.(item.exercise_name || '', item.exercise_slug)}
														>
															<span class="material-symbols-outlined text-xs">accessibility_new</span>
															<span>Demo</span>
														</button>
													{/if}
												</div>
												{#if item.notes}
													<p class="text-[11px] text-on-surface-variant leading-relaxed border-t border-outline-variant/15 pt-2">{item.notes}</p>
												{/if}
											</div>
										{:else if item.type === 'superset'}
											<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5 space-y-2.5">
												<div class="flex items-center justify-between gap-2">
													<div class="flex items-center gap-2">
														<span class="inline-flex items-center gap-1 rounded-md bg-primary/15 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider text-primary">
															<span class="material-symbols-outlined text-xs">sync_alt</span>
															Superset
														</span>
														<span class="text-xs font-mono font-bold text-on-surface">{item.sets || 3} sets</span>
														{#if item.rest_seconds}
															<span class="text-[11px] text-on-surface-variant">• {item.rest_seconds}s rest</span>
														{/if}
													</div>
												</div>

												<div class="space-y-1.5">
													<div class="flex items-center justify-between gap-2 rounded-xl bg-surface-container-high/70 border border-outline-variant/15 px-3 py-2">
														<div class="min-w-0 flex-1">
															<div class="flex items-center gap-1.5">
																<span class="text-xs font-bold text-primary">A.</span>
																<span class="text-xs sm:text-sm font-bold text-on-surface truncate">{item.exercise_a_name || 'Exercise A'}</span>
																{#if onOpenDemo && item.exercise_a_name}
																	<button
																		type="button"
																		class="inline-flex items-center rounded bg-primary/10 px-1.5 py-0.5 text-[9px] font-bold text-primary hover:bg-primary/20 cursor-pointer"
																		onclick={() => onOpenDemo?.(item.exercise_a_name || '', item.exercise_a_slug)}
																	>
																		Demo
																	</button>
																{/if}
															</div>
														</div>
														<div class="flex items-center gap-2 shrink-0 text-xs font-mono">
															{#if item.at_equipment_cap_a}
																<span class="rounded bg-warning/15 border border-warning/30 px-1.5 py-0.5 text-[10px] font-bold text-warning">CAP</span>
															{/if}
															<span class="text-on-surface-variant">{item.reps_a || '8-12'}r</span>
															<span class="font-bold text-primary">{formatLoad(item.target_load_a, item.load_unit_a)}</span>
														</div>
													</div>

													<div class="flex items-center justify-between gap-2 rounded-xl bg-surface-container-high/70 border border-outline-variant/15 px-3 py-2">
														<div class="min-w-0 flex-1">
															<div class="flex items-center gap-1.5">
																<span class="text-xs font-bold text-secondary">B.</span>
																<span class="text-xs sm:text-sm font-bold text-on-surface truncate">{item.exercise_b_name || 'Exercise B'}</span>
																{#if onOpenDemo && item.exercise_b_name}
																	<button
																		type="button"
																		class="inline-flex items-center rounded bg-secondary/10 px-1.5 py-0.5 text-[9px] font-bold text-secondary hover:bg-secondary/20 cursor-pointer"
																		onclick={() => onOpenDemo?.(item.exercise_b_name || '', item.exercise_b_slug)}
																	>
																		Demo
																	</button>
																{/if}
															</div>
														</div>
														<div class="flex items-center gap-2 shrink-0 text-xs font-mono">
															{#if item.at_equipment_cap_b}
																<span class="rounded bg-warning/15 border border-warning/30 px-1.5 py-0.5 text-[10px] font-bold text-warning">CAP</span>
															{/if}
															<span class="text-on-surface-variant">{item.reps_b || '8-12'}r</span>
															<span class="font-bold text-secondary">{formatLoad(item.target_load_b, item.load_unit_b)}</span>
														</div>
													</div>
												</div>

												{#if item.notes}
													<p class="text-[11px] text-on-surface-variant leading-relaxed border-t border-outline-variant/15 pt-2">{item.notes}</p>
												{/if}
											</div>
										{:else}
											<!-- Standard Strength Exercise -->
											<div class="rounded-2xl border border-outline-variant/20 bg-surface-container p-3.5 space-y-2">
												<div class="flex items-start justify-between gap-3">
													<div class="flex items-start gap-2.5 min-w-0">
														<span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-surface-container-highest text-on-surface-variant text-[11px] font-bold">
															{day.items.slice(0, idx + 1).filter((i) => i.type !== 'rest').length}
														</span>
														<div class="min-w-0">
															<div class="flex flex-wrap items-center gap-2">
																<span class="font-headline text-sm font-bold text-on-surface">{item.exercise_name || 'Exercise'}</span>
																{#if item.at_equipment_cap}
																	<span class="rounded bg-warning/15 border border-warning/30 px-1.5 py-0.5 text-[10px] font-bold text-warning">
																		CAP {item.equipment_cap}{item.load_unit || 'kg'}
																	</span>
																{/if}
															</div>
															<div class="mt-1 flex flex-wrap items-center gap-2 text-xs">
																<span class="font-mono font-semibold text-on-surface">{item.sets || 3} × {item.target_reps || '5'}</span>
																<span class="font-mono font-bold text-primary">
																	@ {formatLoad(item.target_load, item.load_unit)}
																</span>
																{#if item.rest_seconds}
																	<span class="text-on-surface-variant">• {item.rest_seconds}s rest</span>
																{/if}
															</div>
														</div>
													</div>

													{#if onOpenDemo && item.exercise_name}
														<button
															type="button"
															class="inline-flex shrink-0 items-center gap-1 rounded-lg border border-primary/30 bg-primary/10 px-2 py-1 text-[10px] font-bold text-primary hover:bg-primary/20 cursor-pointer"
															onclick={() => onOpenDemo?.(item.exercise_name || '', item.exercise_slug)}
														>
															<span class="material-symbols-outlined text-xs">accessibility_new</span>
															<span>Demo</span>
														</button>
													{/if}
												</div>

												{#if item.warmup_sets && item.warmup_sets.length > 0}
													<div class="flex flex-wrap items-center gap-1.5 pt-1">
														<span class="text-[10px] font-bold uppercase tracking-wider text-warning">Warmup:</span>
														{#each item.warmup_sets as w}
															<span class="rounded bg-warning/10 border border-warning/25 px-1.5 py-0.5 font-mono text-[10px] text-warning">
																{w.reps}r @ {w.load}{item.load_unit || 'kg'} ({w.percentage}%)
															</span>
														{/each}
													</div>
												{/if}

												{#if item.notes}
													<p class="text-[11px] text-on-surface-variant leading-relaxed border-t border-outline-variant/15 pt-2">{item.notes}</p>
												{/if}
											</div>
										{/if}
									{/each}
								</div>
							{/if}
						</article>
					{/each}
				{/if}
			</div>

			<!-- Dry-Run Progression Simulator (5 cols) -->
			<aside class="lg:col-span-5 space-y-4 lg:sticky lg:top-4">
				<div class="rounded-3xl border border-outline-variant/25 bg-surface-container-low p-5 shadow-md space-y-4">
					<div class="flex items-start justify-between gap-2 pb-3 border-b border-outline-variant/20">
						<div>
							<h3 class="font-headline text-base font-bold text-on-surface flex items-center gap-1.5">
								<span class="material-symbols-outlined text-tertiary text-lg">science</span>
								<span>Progression Simulator</span>
							</h3>
							<p class="text-[11px] text-on-surface-variant mt-0.5">
								Test how loads, reps, and stages evolve after completing a session (dry-run).
							</p>
						</div>
					</div>

					{#if resolvedDays.length > 0}
						<div class="space-y-3">
							<div>
								<label for="sim-day-select" class="block text-[10px] font-bold uppercase tracking-wider text-on-surface-variant mb-1">
									Day to Simulate
								</label>
								<select
									id="sim-day-select"
									value={simDayId}
									onchange={(e) => {
										simDayId = (e.currentTarget as HTMLSelectElement).value;
										simInputs = buildSimInputsForDay(selectedSimDay);
										simResponse = null;
									}}
									class="w-full rounded-xl border border-outline-variant/30 bg-surface-container px-3 py-2 text-xs font-semibold text-on-surface focus:border-primary"
								>
									{#each resolvedDays as d}
										<option value={d.day_id}>{d.day_name || d.day_id}</option>
									{/each}
								</select>
							</div>

							<!-- Quick Scenario Presets -->
							<div class="space-y-1.5">
								<span class="block text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Quick Scenarios</span>
								<div class="grid grid-cols-2 gap-1.5 text-[11px]">
									<button
										type="button"
										class="rounded-xl border border-success/30 bg-success/10 px-2.5 py-1.5 font-bold text-success hover:bg-success/20 transition-colors cursor-pointer"
										onclick={() => applyPreset('pass')}
									>
										All Passed
									</button>
									<button
										type="button"
										class="rounded-xl border border-error/30 bg-error/10 px-2.5 py-1.5 font-bold text-error hover:bg-error/20 transition-colors cursor-pointer"
										onclick={() => applyPreset('fail')}
									>
										All Failed
									</button>
									<button
										type="button"
										class="rounded-xl border border-warning/30 bg-warning/10 px-2.5 py-1.5 font-bold text-warning hover:bg-warning/20 transition-colors cursor-pointer"
										onclick={() => applyPreset('high_rpe')}
									>
										High RPE (9.5)
									</button>
									<button
										type="button"
										class="rounded-xl border border-secondary/30 bg-secondary/10 px-2.5 py-1.5 font-bold text-secondary hover:bg-secondary/20 transition-colors cursor-pointer"
										onclick={() => applyPreset('amrap_pr')}
									>
										AMRAP PR (15r)
									</button>
								</div>
							</div>

							<!-- Per-Exercise Simulation Inputs -->
							{#if simInputs.length === 0}
								<div class="rounded-xl border border-dashed border-outline-variant/25 p-4 text-center text-xs text-on-surface-variant">
									No strength exercises in this day to simulate.
								</div>
							{:else}
								<div class="space-y-2 max-h-72 overflow-y-auto pr-1">
									{#each simInputs as item (item.key)}
										<div class="rounded-xl border border-outline-variant/20 bg-surface-container p-2.5 space-y-2 text-xs">
											<div class="flex items-center justify-between gap-2">
												<span class="font-bold text-on-surface truncate">{item.exercise_name}</span>
												<button
													type="button"
													class="shrink-0 rounded-lg px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider border cursor-pointer {item.failed ? 'border-error/40 bg-error/15 text-error' : 'border-success/40 bg-success/15 text-success'}"
													onclick={() => {
														item.failed = !item.failed;
														item.sets_completed = item.failed ? Math.max(1, item.prescribed_sets - 1) : item.prescribed_sets;
													}}
												>
													{item.failed ? 'Failed' : 'Passed'}
												</button>
											</div>
											<div class="grid grid-cols-3 gap-1.5 text-[10px]">
												<label class="block">
													<span class="text-on-surface-variant block mb-0.5">Load ({item.load_unit})</span>
													<input
														type="number"
														step="0.5"
														bind:value={item.actual_load}
														class="w-full rounded-lg border border-outline-variant/30 bg-surface-container-high px-2 py-1 text-xs font-mono text-on-surface"
													/>
												</label>
												<label class="block">
													<span class="text-on-surface-variant block mb-0.5">RPE</span>
													<input
														type="number"
														min="5"
														max="10"
														step="0.5"
														bind:value={item.rpe}
														class="w-full rounded-lg border border-outline-variant/30 bg-surface-container-high px-2 py-1 text-xs font-mono text-on-surface"
													/>
												</label>
												<label class="block">
													<span class="text-on-surface-variant block mb-0.5">AMRAP</span>
													<input
														type="number"
														min="0"
														max="50"
														bind:value={item.amrap_reps}
														class="w-full rounded-lg border border-outline-variant/30 bg-surface-container-high px-2 py-1 text-xs font-mono text-on-surface"
													/>
												</label>
											</div>
										</div>
									{/each}
								</div>

								<button
									type="button"
									class="btn-primary-gradient w-full rounded-xl py-2.5 px-4 font-headline text-xs font-bold shadow-md hover:brightness-110 active:scale-[0.98] transition-all flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
									onclick={runDryRunSimulation}
									disabled={isSimulating}
								>
									<span class="material-symbols-outlined text-base">play_arrow</span>
									<span>{isSimulating ? 'Simulating...' : 'Simulate Next Session'}</span>
								</button>
							{/if}
						</div>
					{/if}
				</div>

				<!-- Simulation Results: Before -> After Diff -->
				{#if simResponse}
					<div class="rounded-3xl border border-tertiary/35 bg-surface-container-low p-5 shadow-md space-y-4">
						<div class="flex items-center justify-between gap-2 pb-2 border-b border-outline-variant/20">
							<h4 class="font-headline text-sm font-bold text-tertiary flex items-center gap-1.5">
								<span class="material-symbols-outlined text-base">trending_up</span>
								<span>Projected Next Session</span>
							</h4>
							<span class="text-[10px] font-mono font-bold text-secondary">
								Next Day: {simResponse.evaluation.next_state.current_day_id}
							</span>
						</div>

						<!-- Milestones -->
						{#if simResponse.evaluation.milestones && simResponse.evaluation.milestones.length > 0}
							<div class="rounded-2xl border border-warning/30 bg-warning/10 p-3 space-y-1">
								<p class="text-[10px] font-bold uppercase tracking-wider text-warning">Milestones</p>
								{#each simResponse.evaluation.milestones as m}
									<div class="text-xs font-semibold text-on-surface flex items-center gap-1.5">
										<span class="material-symbols-outlined text-sm text-warning">emoji_events</span>
										<span>{m}</span>
									</div>
								{/each}
							</div>
						{/if}

						<!-- Before -> After Diff Rows -->
						{#if diffRows.length > 0}
							<div class="space-y-2">
								{#each diffRows as row}
									{@const delta = row.afterLoad - row.beforeLoad}
									<div class="rounded-xl border {row.changed ? 'border-tertiary/30 bg-surface-container' : 'border-outline-variant/15 bg-surface-container/60'} p-2.5 text-xs">
										<div class="flex items-center justify-between gap-2">
											<span class="font-bold text-on-surface truncate">{row.label}</span>
											{#if row.atCap}
												<span class="rounded bg-warning/15 border border-warning/30 px-1.5 py-0.5 text-[9px] font-bold text-warning">CAP</span>
											{/if}
										</div>
										<div class="mt-1 flex items-center justify-between gap-2 font-mono text-[11px]">
											<span class="text-on-surface-variant">
												{formatLoad(row.beforeLoad, row.unit)} ({row.beforeScheme})
											</span>
											<span class="text-on-surface-variant">→</span>
											<span class="font-bold {delta > 0 ? 'text-success' : delta < 0 ? 'text-error' : 'text-on-surface'}">
												{formatLoad(row.afterLoad, row.unit)} ({row.afterScheme})
												{#if delta > 0}
													<span class="ml-1 text-[10px]">(+{delta})</span>
												{:else if delta < 0}
													<span class="ml-1 text-[10px]">({delta})</span>
												{/if}
											</span>
										</div>
									</div>
								{/each}
							</div>
						{/if}

						<!-- Rules / Transitions Rationale -->
						{#if simResponse.evaluation.transitions.filter((t) => t.action !== 'skipUnlogged').length > 0}
							<div class="space-y-1.5">
								<p class="text-[10px] font-bold uppercase tracking-wider text-on-surface-variant">Applied Graph Rules</p>
								<div class="space-y-1 max-h-40 overflow-y-auto">
									{#each simResponse.evaluation.transitions.filter((t) => t.action !== 'skipUnlogged') as tr}
										<div class="rounded-lg bg-surface-container px-2.5 py-1.5 text-[11px] text-on-surface-variant flex items-start justify-between gap-2">
											<span>{tr.rationale}</span>
											<span class="shrink-0 rounded bg-secondary/15 px-1.5 py-0.5 font-mono text-[9px] font-bold text-secondary">{tr.action}</span>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						<!-- Step Forward Button -->
						<button
							type="button"
							class="w-full rounded-xl border border-tertiary/40 bg-tertiary/15 py-2 px-3 text-xs font-bold text-tertiary hover:bg-tertiary/25 transition-colors flex items-center justify-center gap-1.5 cursor-pointer"
							onclick={applySimulationAndStep}
						>
							<span class="material-symbols-outlined text-sm">fast_forward</span>
							<span>Step Into Next Session (Keep Simulating)</span>
						</button>

						<details class="text-[11px] text-on-surface-variant">
							<summary class="cursor-pointer font-semibold hover:text-on-surface">Raw Evaluation JSON</summary>
							<pre class="mt-2 rounded-xl bg-surface-container-highest p-3 font-mono text-[10px] overflow-x-auto text-on-surface">{JSON.stringify(simResponse.evaluation, null, 2)}</pre>
						</details>
					</div>
				{/if}
			</aside>
		</div>
	</div>
</div>
