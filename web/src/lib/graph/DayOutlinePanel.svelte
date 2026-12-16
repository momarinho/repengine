<script lang="ts">
	import { getDayStepUnits } from './dayOrder';
	import type { WorkflowGraph } from './types';

	interface Props {
		graph: WorkflowGraph;
		selectedNodeId: string | null;
		onSelectNode: (nodeId: string) => void;
		onFocusNode: (nodeId: string) => void;
		onAddExerciseToDay: (dayId: string) => void;
		onMoveNode: (nodeId: string, direction: 'up' | 'down') => void;
		onDuplicateNode?: (nodeId: string) => void;
		onInsertAfter?: (dayId: string, afterNodeId: string) => void;
		onMutateGraph: () => void;
	}

	let {
		graph,
		selectedNodeId,
		onSelectNode,
		onFocusNode,
		onAddExerciseToDay,
		onMoveNode,
		onDuplicateNode,
		onInsertAfter,
		onMutateGraph
	}: Props = $props();

	function handleItemKeyDown(e: KeyboardEvent, dayId: string, nodeId: string) {
		if ((e.ctrlKey || e.metaKey) && e.key === 'Enter' && onInsertAfter) {
			e.preventDefault();
			onInsertAfter(dayId, nodeId);
		}
	}

	const sortedDays = $derived.by(() => {
		return graph.nodes
			.filter((n) => n.type === 'dayBlock')
			.sort((a, b) => {
				const oa = Number(a.data?.day_order);
				const ob = Number(b.data?.day_order);
				if (Number.isFinite(oa) && Number.isFinite(ob) && oa !== ob) return oa - ob;
				return a.position.x - b.position.x;
			});
	});
</script>

<div class="p-3 space-y-4">
	{#if sortedDays.length === 0}
		<div class="p-4 rounded-xl bg-surface-container border border-outline-variant/20 text-center text-xs text-on-surface-variant">
			No workout days in this routine yet. Add a Workout Day from the Palette tab.
		</div>
	{:else}
		{#each sortedDays as day (day.id)}
			{@const units = getDayStepUnits(graph, day.id)}
			<div class="rounded-2xl bg-surface-container border border-outline-variant/25 overflow-hidden">
				<div class="px-3 py-2 bg-surface-container-high/70 border-b border-outline-variant/20 flex items-center justify-between gap-2">
					<button
						type="button"
						class="min-w-0 flex-1 text-left flex items-center gap-1.5 group"
						onclick={() => onFocusNode(day.id)}
						title="Focus day on canvas"
					>
						<span class="material-symbols-outlined text-sm text-secondary shrink-0">calendar_today</span>
						<span class="text-xs font-bold text-on-surface group-hover:text-secondary truncate">
							{day.data?.name || day.data?.label || day.data?.day_id || 'Workout Day'}
						</span>
					</button>
					<button
						type="button"
						class="w-6 h-6 rounded-lg bg-surface-container hover:bg-secondary/20 text-on-surface-variant hover:text-secondary flex items-center justify-center transition-colors shrink-0"
						title="Add exercise to this day"
						onclick={() => onAddExerciseToDay(day.id)}
					>
						<span class="material-symbols-outlined text-sm">add</span>
					</button>
				</div>

				<div class="p-1.5 space-y-1.5">
					{#if units.length === 0}
						<div class="px-2 py-3 text-center text-[11px] text-on-surface-variant">
							No blocks yet
						</div>
					{:else}
						{#each units as unit, idx (unit.headId)}
							{@const node = unit.node}
							{@const isSelected = selectedNodeId === node.id}
							{@const ruleCount = unit.unitNodeIds.size - 1}
							<!-- svelte-ignore a11y_no_static_element_interactions -->
							<div
								class="rounded-xl p-2 border transition-colors {isSelected ? 'bg-primary/10 border-primary/45' : 'bg-surface-container-low/70 border-outline-variant/20 hover:border-outline-variant/45'}"
								onkeydown={(e) => handleItemKeyDown(e, day.id, node.id)}
							>
								<div class="flex items-center justify-between gap-1.5 mb-1.5">
									<button
										type="button"
										class="min-w-0 flex-1 text-left flex items-center gap-1.5"
										onclick={() => {
											onSelectNode(node.id);
											onFocusNode(node.id);
										}}
									>
										<span class="text-[10px] font-mono text-on-surface-variant shrink-0">{idx + 1}.</span>
										<span class="text-xs font-bold text-on-surface truncate">
											{#if node.type === 'rest'}
												Rest
											{:else if node.type === 'superset'}
												{node.data?.name || `${node.data?.exercise_a_name || 'A'} + ${node.data?.exercise_b_name || 'B'}`}
											{:else}
												{node.data?.exercise_name || node.data?.name || 'Unnamed exercise'}
											{/if}
										</span>
										{#if ruleCount > 0}
											<span
												class="text-[9px] font-bold px-1.5 py-0.5 rounded bg-tertiary/15 text-tertiary shrink-0"
												title={`${ruleCount} progression node(s) attached`}
											>
												+{ruleCount}
											</span>
										{/if}
									</button>

									<div class="flex items-center gap-0.5 shrink-0">
										{#if onDuplicateNode}
											<button
												type="button"
												class="p-0.5 rounded text-on-surface-variant hover:text-primary"
												title="Duplicate in day"
												onclick={() => onDuplicateNode(node.id)}
											>
												<span class="material-symbols-outlined text-sm">content_copy</span>
											</button>
										{/if}
										<button
											type="button"
											class="p-0.5 rounded text-on-surface-variant hover:text-on-surface disabled:opacity-25"
											disabled={idx === 0}
											title="Move up"
											onclick={() => onMoveNode(node.id, 'up')}
										>
											<span class="material-symbols-outlined text-sm">arrow_upward</span>
										</button>
										<button
											type="button"
											class="p-0.5 rounded text-on-surface-variant hover:text-on-surface disabled:opacity-25"
											disabled={idx === units.length - 1}
											title="Move down"
											onclick={() => onMoveNode(node.id, 'down')}
										>
											<span class="material-symbols-outlined text-sm">arrow_downward</span>
										</button>
									</div>
								</div>

								{#if node.type === 'rest'}
									<div class="grid grid-cols-2 gap-1.5 text-[11px]">
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-2 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[10px]">Sec</span>
											<input
												type="number"
												value={node.data.duration_seconds ?? node.data.duration ?? node.data.rest_seconds ?? 90}
												oninput={(e) => {
													const sec = Number((e.currentTarget as HTMLInputElement).value) || 0;
													node.data.duration_seconds = sec;
													node.data.duration = sec;
													node.data.rest_seconds = sec;
													onMutateGraph();
												}}
												class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
											/>
										</label>
									</div>
								{:else if node.type === 'exercise_timed'}
									<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-2 py-1 border border-outline-variant/20 text-[11px]">
										<span class="text-on-surface-variant text-[10px]">Duration (s)</span>
										<input
											type="number"
											bind:value={node.data.duration}
											oninput={onMutateGraph}
											class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
										/>
									</label>
								{:else if node.type === 'superset'}
									<div class="grid grid-cols-2 gap-1.5 text-[11px]">
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-2 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[10px]">Sets</span>
											<input
												type="number"
												bind:value={node.data.sets}
												oninput={onMutateGraph}
												class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
											/>
										</label>
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-2 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[10px]">Rest</span>
											<input
												type="number"
												bind:value={node.data.rest_seconds}
												oninput={onMutateGraph}
												class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
											/>
										</label>
									</div>
								{:else}
									<div class="grid grid-cols-3 gap-1 text-[11px]">
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-1.5 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[9px]">S</span>
											<input
												type="number"
												bind:value={node.data.sets}
												oninput={onMutateGraph}
												title="Sets"
												class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
											/>
										</label>
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-1.5 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[9px]">R</span>
											<input
												type="text"
												bind:value={node.data.reps}
												oninput={onMutateGraph}
												title="Reps"
												class="w-full bg-transparent text-on-surface font-semibold focus:outline-none"
											/>
										</label>
										<label class="flex items-center gap-1 bg-surface-container-high rounded-lg px-1.5 py-1 border border-outline-variant/20">
											<span class="text-on-surface-variant text-[9px]">kg</span>
											<input
												type="number"
												step="0.5"
												bind:value={node.data.target_load}
												oninput={onMutateGraph}
												title="Target load (kg)"
												class="w-full bg-transparent text-primary font-bold focus:outline-none"
											/>
										</label>
									</div>
								{/if}
							</div>
						{/each}
					{/if}
				</div>
			</div>
		{/each}
	{/if}
</div>
