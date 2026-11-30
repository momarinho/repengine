<script lang="ts">
	import {
		type WorkflowGraph,
		type GraphNode,
		type GraphEdge,
		type ResolvedWorkoutDay,
		type EvaluationResult,
		NODE_CATALOG
	} from './types';

	interface Props {
		workflowId: number;
		initialGraph: WorkflowGraph;
		onSaveSuccess?: () => void;
	}

	let { workflowId, initialGraph, onSaveSuccess }: Props = $props();

	// Reactive graph state
	let graph = $state<WorkflowGraph>(structuredClone(initialGraph));
	let selectedNodeId = $state<string | null>(null);
	let activeTab = $state<'studio' | 'simulator'>('studio');
	let isSaving = $state(false);
	let saveMessage = $state<string | null>(null);

	// Canvas Pan & Zoom
	let panX = $state(40);
	let panY = $state(40);
	let zoom = $state(1);
	let isPanning = $state(false);
	let startPanMouseX = 0;
	let startPanMouseY = 0;

	// Dragging nodes
	let draggingNodeId = $state<string | null>(null);
	let dragStartMouseX = 0;
	let dragStartMouseY = 0;
	let dragNodeStartX = 0;
	let dragNodeStartY = 0;

	// Edge connection in progress
	let connectingSourceNodeId = $state<string | null>(null);
	let connectingSourceHandle = $state<string | null>(null);
	let connectMouseX = $state(0);
	let connectMouseY = $state(0);

	// Simulator state
	let simDayId = $state('day_1');
	let simResolvedDay = $state<ResolvedWorkoutDay | null>(null);
	let simIsLoading = $state(false);
	let simFailed = $state(false);
	let simRPE = $state(8.0);
	let simAMRAP = $state(5);
	let simEvalResult = $state<EvaluationResult | null>(null);

	const selectedNode = $derived(graph.nodes.find((n) => n.id === selectedNodeId) || null);

	function getNodeVisual(type: string): {
		stripe: string;
		icon: string;
		badgeBg: string;
		badgeText: string;
	} {
		switch (type) {
			case 'start':
				return { stripe: 'bg-primary', icon: 'play_arrow', badgeBg: 'bg-primary/10', badgeText: 'text-primary' };
			case 'dayBlock':
				return { stripe: 'bg-secondary', icon: 'calendar_today', badgeBg: 'bg-secondary/15', badgeText: 'text-secondary' };
			case 'exerciseBlock':
			case 'exercise':
				return { stripe: 'bg-primary', icon: 'fitness_center', badgeBg: 'bg-primary/10', badgeText: 'text-primary' };
			case 'superset':
				return { stripe: 'bg-primary-container', icon: 'sync_alt', badgeBg: 'bg-primary-container/20', badgeText: 'text-primary' };
			case 'dayEnd':
				return { stripe: 'bg-outline', icon: 'flag', badgeBg: 'bg-surface-container-highest', badgeText: 'text-on-surface-variant' };
			case 'ifCondition':
			case 'switchCase':
				return { stripe: 'bg-amber-400', icon: 'call_split', badgeBg: 'bg-amber-500/15', badgeText: 'text-amber-300' };
			case 'ifFailed':
				return { stripe: 'bg-error', icon: 'warning', badgeBg: 'bg-error/15', badgeText: 'text-error' };
			case 'waveLoad':
				return { stripe: 'bg-tertiary', icon: 'ssid_chart', badgeBg: 'bg-tertiary/15', badgeText: 'text-tertiary' };
			case 'adjustWeight':
			case 'adjustTM':
				return { stripe: 'bg-emerald-400', icon: 'trending_up', badgeBg: 'bg-emerald-500/15', badgeText: 'text-emerald-300' };
			case 'changeStage':
				return { stripe: 'bg-secondary', icon: 'layers', badgeBg: 'bg-secondary/15', badgeText: 'text-secondary' };
			case 'warmupSets':
				return { stripe: 'bg-amber-500', icon: 'local_fire_department', badgeBg: 'bg-amber-500/15', badgeText: 'text-amber-300' };
			case 'deload':
				return { stripe: 'bg-tertiary', icon: 'battery_low', badgeBg: 'bg-tertiary/15', badgeText: 'text-tertiary' };
			case 'testMax':
				return { stripe: 'bg-error', icon: 'speed', badgeBg: 'bg-error/15', badgeText: 'text-error' };
			default:
				return { stripe: 'bg-outline', icon: 'widgets', badgeBg: 'bg-surface-container-highest', badgeText: 'text-on-surface-variant' };
		}
	}

	function handleCanvasMouseDown(e: MouseEvent) {
		if ((e.target as HTMLElement).closest('.node-card')) return;
		isPanning = true;
		startPanMouseX = e.clientX - panX;
		startPanMouseY = e.clientY - panY;
	}

	function handleCanvasMouseMove(e: MouseEvent) {
		if (isPanning) {
			panX = e.clientX - startPanMouseX;
			panY = e.clientY - startPanMouseY;
		} else if (draggingNodeId) {
			const dx = (e.clientX - dragStartMouseX) / zoom;
			const dy = (e.clientY - dragStartMouseY) / zoom;
			const node = graph.nodes.find((n) => n.id === draggingNodeId);
			if (node) {
				node.position.x = Math.round((dragNodeStartX + dx) / 10) * 10;
				node.position.y = Math.round((dragNodeStartY + dy) / 10) * 10;
			}
		} else if (connectingSourceNodeId) {
			connectMouseX = (e.clientX - panX) / zoom;
			connectMouseY = (e.clientY - panY) / zoom;
		}
	}

	function handleCanvasMouseUp() {
		isPanning = false;
		draggingNodeId = null;
		connectingSourceNodeId = null;
		connectingSourceHandle = null;
	}

	function startNodeDrag(e: MouseEvent, nodeId: string) {
		e.stopPropagation();
		selectedNodeId = nodeId;
		draggingNodeId = nodeId;
		dragStartMouseX = e.clientX;
		dragStartMouseY = e.clientY;
		const node = graph.nodes.find((n) => n.id === nodeId);
		if (node) {
			dragNodeStartX = node.position.x;
			dragNodeStartY = node.position.y;
		}
	}

	function startConnection(e: MouseEvent, nodeId: string, handleName: string = 'output') {
		e.stopPropagation();
		connectingSourceNodeId = nodeId;
		connectingSourceHandle = handleName;
		connectMouseX = (e.clientX - panX) / zoom;
		connectMouseY = (e.clientY - panY) / zoom;
	}

	function completeConnection(e: MouseEvent, targetNodeId: string) {
		e.stopPropagation();
		if (!connectingSourceNodeId || connectingSourceNodeId === targetNodeId) return;

		const exists = graph.edges.some(
			(edge) =>
				edge.source === connectingSourceNodeId &&
				edge.target === targetNodeId &&
				edge.sourceHandle === (connectingSourceHandle || 'output')
		);

		if (!exists) {
			graph.edges.push({
				id: `edge_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
				source: connectingSourceNodeId,
				target: targetNodeId,
				sourceHandle: connectingSourceHandle || 'output',
				targetHandle: 'input'
			});
		}

		connectingSourceNodeId = null;
		connectingSourceHandle = null;
	}

	function deleteEdge(edgeId: string, e: MouseEvent) {
		e.stopPropagation();
		graph.edges = graph.edges.filter((ed) => ed.id !== edgeId);
	}

	function addNodeFromPalette(meta: (typeof NODE_CATALOG)[0]) {
		const newId = `node_${meta.type}_${Date.now()}`;
		const newNode: GraphNode = {
			id: newId,
			type: meta.type,
			position: {
				x: Math.round((-panX + 320) / zoom / 20) * 20,
				y: Math.round((-panY + 200) / zoom / 20) * 20
			},
			data: structuredClone(meta.defaultData)
		};
		graph.nodes.push(newNode);
		selectedNodeId = newId;
	}

	function deleteSelectedNode() {
		if (!selectedNodeId) return;
		const id = selectedNodeId;
		graph.nodes = graph.nodes.filter((n) => n.id !== id);
		graph.edges = graph.edges.filter((e) => e.source !== id && e.target !== id);
		selectedNodeId = null;
	}

	async function saveGraph() {
		isSaving = true;
		saveMessage = null;
		try {
			const res = await fetch(`/api/workflows/${workflowId}/graph`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(graph)
			});
			if (res.ok) {
				saveMessage = 'Graph and linear blocks synchronized!';
				onSaveSuccess?.();
				setTimeout(() => (saveMessage = null), 4000);
			} else {
				const err = await res.json().catch(() => ({}));
				saveMessage = err.message || 'Failed to save graph.';
			}
		} catch (e: any) {
			saveMessage = e?.message || 'Network error.';
		} finally {
			isSaving = false;
		}
	}

	// Simulator actions
	async function runSimResolveDay() {
		simIsLoading = true;
		simEvalResult = null;
		try {
			const res = await fetch(`/api/workflows/${workflowId}/graph/resolve-day?day_id=${simDayId}`);
			if (res.ok) {
				simResolvedDay = await res.json();
			} else {
				const err = await res.json();
				alert(err.message || 'Error resolving workout day');
			}
		} finally {
			simIsLoading = false;
		}
	}

	async function runSimEvaluate() {
		if (!simResolvedDay) return;
		simIsLoading = true;
		try {
			const logs = simResolvedDay.items
				.filter((it) => it.type === 'exercise' || it.type === 'superset')
				.map((it) => ({
					exercise_name: it.exercise_name || it.exercise_a_name || 'Exercise',
					exercise_node_id: it.node_id,
					actual_load: it.target_load || it.target_load_a || 60,
					sets_completed: simFailed ? Math.max(1, (it.sets || 3) - 1) : (it.sets || 3),
					failed: simFailed,
					rpe: simRPE,
					amrap_reps: simAMRAP
				}));

			const res = await fetch(`/api/workflows/${workflowId}/graph/evaluate-session`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ logs })
			});

			if (res.ok) {
				simEvalResult = await res.json();
			} else {
				const err = await res.json();
				alert(err.message || 'Failed to evaluate workout session');
			}
		} finally {
			simIsLoading = false;
		}
	}
</script>

<div class="flex flex-col h-[calc(100vh-70px)] bg-surface text-on-surface select-none font-body">
	<!-- Studio Sub-Header Bar styled with RepEngine Theme -->
	<header class="flex items-center justify-between px-6 py-3 bg-surface-container-low border-b border-outline-variant/20 z-10">
		<div class="flex items-center space-x-3">
			<a
				href="/workflows/{workflowId}/edit"
				class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-outline-variant/20 bg-surface-container text-xs font-semibold text-on-surface hover:bg-surface-container-high transition-colors"
				title="Back to Block Editor"
			>
				<span class="material-symbols-outlined text-base">arrow_back</span>
				<span class="hidden sm:inline">Block View</span>
			</a>

			<div class="h-5 w-px bg-outline-variant/30"></div>

			<h2 class="font-headline font-bold text-base text-on-surface tracking-tight">
				{graph.name}
			</h2>

			<span class="text-[11px] font-bold px-2 py-0.5 rounded-full bg-primary/10 text-primary border border-primary/20">
				Graph Studio
			</span>

			{#if saveMessage}
				<span class="text-xs font-semibold px-3 py-1 rounded-xl bg-tertiary/15 text-tertiary border border-tertiary/30 animate-fade-in flex items-center gap-1.5">
					<span class="material-symbols-outlined text-sm">check_circle</span>
					{saveMessage}
				</span>
			{/if}
		</div>

		<div class="flex items-center space-x-3">
			<div class="inline-flex rounded-xl bg-surface-container p-1 border border-outline-variant/20">
				<button
					class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-colors flex items-center gap-1.5 {activeTab === 'studio' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
					onclick={() => (activeTab = 'studio')}
				>
					<span class="material-symbols-outlined text-base">hub</span>
					Canvas
				</button>
				<button
					class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-colors flex items-center gap-1.5 {activeTab === 'simulator' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
					onclick={() => {
						activeTab = 'simulator';
						runSimResolveDay();
					}}
				>
					<span class="material-symbols-outlined text-base">play_circle</span>
					Simulator
				</button>
			</div>

			<button
				class="btn-primary-gradient inline-flex h-9 items-center gap-1.5 rounded-xl px-4 text-xs font-bold text-on-primary-fixed shadow-md hover:brightness-110 active:scale-95 transition-all disabled:opacity-50"
				onclick={saveGraph}
				disabled={isSaving}
			>
				<span class="material-symbols-outlined text-base">save</span>
				{isSaving ? 'Syncing...' : 'Save & Sync'}
			</button>
		</div>
	</header>

	{#if activeTab === 'studio'}
		<div class="flex flex-1 overflow-hidden relative">
			<!-- Left Node Palette with RepEngine Material 3 styling -->
			<aside class="w-72 bg-surface-container-low border-r border-outline-variant/20 flex flex-col z-10 overflow-y-auto">
				<div class="p-4 border-b border-outline-variant/20">
					<h3 class="font-headline text-xs font-bold text-on-surface-variant uppercase tracking-wider">Node Palette</h3>
					<p class="text-[11px] text-on-surface-variant/70 mt-0.5">Click to add node to canvas</p>
				</div>

				<div class="p-3 space-y-4">
					<div>
						<h4 class="text-[10px] font-bold text-primary uppercase tracking-wider px-2 mb-2 flex items-center gap-1">
							<span class="material-symbols-outlined text-sm">view_agenda</span>
							Structure
						</h4>
						<div class="space-y-1.5">
							{#each NODE_CATALOG.filter((n) => n.category === 'structural') as item}
								{@const visual = getNodeVisual(item.type)}
								<button
									class="w-full text-left px-3 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/20 hover:border-primary/40 transition-all flex items-start gap-2.5 group"
									onclick={() => addNodeFromPalette(item)}
								>
									<span class="material-symbols-outlined text-base text-primary mt-0.5 group-hover:scale-110 transition-transform">
										{visual.icon}
									</span>
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold text-on-surface group-hover:text-primary transition-colors">{item.label}</div>
										<div class="text-[10px] text-on-surface-variant truncate">{item.description}</div>
									</div>
								</button>
							{/each}
						</div>
					</div>

					<div>
						<h4 class="text-[10px] font-bold text-amber-300 uppercase tracking-wider px-2 mb-2 flex items-center gap-1">
							<span class="material-symbols-outlined text-sm">alt_route</span>
							Flow Control
						</h4>
						<div class="space-y-1.5">
							{#each NODE_CATALOG.filter((n) => n.category === 'flow') as item}
								{@const visual = getNodeVisual(item.type)}
								<button
									class="w-full text-left px-3 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/20 hover:border-amber-400/40 transition-all flex items-start gap-2.5 group"
									onclick={() => addNodeFromPalette(item)}
								>
									<span class="material-symbols-outlined text-base text-amber-300 mt-0.5 group-hover:scale-110 transition-transform">
										{visual.icon}
									</span>
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold text-on-surface group-hover:text-amber-300 transition-colors">{item.label}</div>
										<div class="text-[10px] text-on-surface-variant truncate">{item.description}</div>
									</div>
								</button>
							{/each}
						</div>
					</div>

					<div>
						<h4 class="text-[10px] font-bold text-tertiary uppercase tracking-wider px-2 mb-2 flex items-center gap-1">
							<span class="material-symbols-outlined text-sm">trending_up</span>
							Progression & Autoreg
						</h4>
						<div class="space-y-1.5">
							{#each NODE_CATALOG.filter((n) => n.category === 'progression') as item}
								{@const visual = getNodeVisual(item.type)}
								<button
									class="w-full text-left px-3 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/20 hover:border-tertiary/40 transition-all flex items-start gap-2.5 group"
									onclick={() => addNodeFromPalette(item)}
								>
									<span class="material-symbols-outlined text-base text-tertiary mt-0.5 group-hover:scale-110 transition-transform">
										{visual.icon}
									</span>
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold text-on-surface group-hover:text-tertiary transition-colors">{item.label}</div>
										<div class="text-[10px] text-on-surface-variant truncate">{item.description}</div>
									</div>
								</button>
							{/each}
						</div>
					</div>
				</div>
			</aside>

			<!-- Canvas Workspace with RepEngine Surface Pattern -->
			<!-- svelte-ignore a11y_no_static_element_interactions -->
			<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
			<main
				class="flex-1 h-full bg-background relative overflow-hidden cursor-grab active:cursor-grabbing"
				onmousedown={handleCanvasMouseDown}
				onmousemove={handleCanvasMouseMove}
				onmouseup={handleCanvasMouseUp}
			>
				<!-- Subtle dotted grid -->
				<svg class="absolute inset-0 w-full h-full pointer-events-none opacity-25">
					<defs>
						<pattern id="rep-grid" width="28" height="28" patternUnits="userSpaceOnUse">
							<circle cx="14" cy="14" r="1.2" fill="#554246" />
						</pattern>
					</defs>
					<rect width="100%" height="100%" fill="url(#rep-grid)" />
				</svg>

				<!-- Zoom & Pan Layer -->
				<div
					class="absolute inset-0 origin-top-left transition-transform duration-75"
					style="transform: translate({panX}px, {panY}px) scale({zoom});"
				>
					<!-- Edges Layer -->
					<svg class="absolute inset-0 w-[6000px] h-[6000px] pointer-events-none overflow-visible">
						<defs>
							<linearGradient id="edge-gradient" x1="0%" y1="0%" x2="100%" y2="0%">
								<stop offset="0%" stop-color="#ffb1c3" />
								<stop offset="100%" stop-color="#d8bafb" />
							</linearGradient>
						</defs>

						{#each graph.edges as edge (edge.id)}
							{@const srcNode = graph.nodes.find((n) => n.id === edge.source)}
							{@const tgtNode = graph.nodes.find((n) => n.id === edge.target)}
							{#if srcNode && tgtNode}
								{@const x1 = srcNode.position.x + 250}
								{@const y1 = srcNode.position.y + 45}
								{@const x2 = tgtNode.position.x}
								{@const y2 = tgtNode.position.y + 45}
								{@const dx = Math.max(50, Math.abs(x2 - x1) / 2)}
								{@const isFailedBranch = edge.sourceHandle === 'failed' || edge.sourceHandle === 'false'}
								{@const strokeColor = isFailedBranch ? '#ffb4ab' : 'url(#edge-gradient)'}

								<!-- svelte-ignore a11y_click_events_have_key_events -->
								<g class="pointer-events-auto cursor-pointer group" onclick={(e) => deleteEdge(edge.id, e)}>
									<path
										d="M {x1} {y1} C {x1 + dx} {y1}, {x2 - dx} {y2}, {x2} {y2}"
										fill="none"
										stroke={strokeColor}
										stroke-width="2.5"
										stroke-linecap="round"
										class="group-hover:stroke-error group-hover:stroke-[3.5] transition-all opacity-85 hover:opacity-100"
									/>
									<circle cx={(x1 + x2) / 2} cy={(y1 + y2) / 2} r="4.5" fill="#14121e" stroke={isFailedBranch ? '#ffb4ab' : '#d8bafb'} stroke-width="2" />
								</g>
							{/if}
						{/each}

						<!-- Pending connection preview wire -->
						{#if connectingSourceNodeId}
							{@const srcNode = graph.nodes.find((n) => n.id === connectingSourceNodeId)}
							{#if srcNode}
								{@const x1 = srcNode.position.x + 250}
								{@const y1 = srcNode.position.y + 45}
								<path
									d="M {x1} {y1} C {x1 + 60} {y1}, {connectMouseX - 60} {connectMouseY}, {connectMouseX} {connectMouseY}"
									fill="none"
									stroke="#ffb1c3"
									stroke-width="2.5"
									stroke-dasharray="5"
								/>
							{/if}
						{/if}
					</svg>

					<!-- Polished Node Cards (Matching RepEngine block design) -->
					{#each graph.nodes as node (node.id)}
						{@const visual = getNodeVisual(node.type)}
						{@const isSelected = selectedNodeId === node.id}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="node-card absolute w-[250px] rounded-2xl bg-surface-container border {isSelected ? 'border-primary shadow-xl ring-2 ring-primary/40 ring-offset-2 ring-offset-background' : 'border-outline-variant/30 shadow-lg hover:border-outline-variant/60'} cursor-move transition-all"
							style="left: {node.position.x}px; top: {node.position.y}px;"
							onmousedown={(e) => startNodeDrag(e, node.id)}
						>
							<!-- Top Accent Color Stripe -->
							<div class="h-2 rounded-t-2xl w-full {visual.stripe}"></div>

							<!-- Input Port (Left) -->
							{#if node.type !== 'start'}
								<button
									class="absolute -left-2.5 top-9 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-secondary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
									title="Input port"
									onclick={(e) => completeConnection(e, node.id)}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-secondary"></span>
								</button>
							{/if}

							<!-- Output Port (Right) -->
							{#if node.type !== 'dayEnd'}
								{#if node.type === 'ifFailed'}
									<!-- Dual Ports for ifFailed -->
									<button
										class="absolute -right-2.5 top-7 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-emerald-400 hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
										title="Success branch"
										onclick={(e) => startConnection(e, node.id, 'success')}
									>
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
									</button>
									<button
										class="absolute -right-2.5 top-14 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-error hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
										title="Failed branch"
										onclick={(e) => startConnection(e, node.id, 'failed')}
									>
										<span class="w-1.5 h-1.5 rounded-full bg-error"></span>
									</button>
								{:else if node.type === 'ifCondition'}
									<!-- Dual Ports for ifCondition -->
									<button
										class="absolute -right-2.5 top-7 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-emerald-400 hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
										title="True branch"
										onclick={(e) => startConnection(e, node.id, 'true')}
									>
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
									</button>
									<button
										class="absolute -right-2.5 top-14 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-error hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
										title="False branch"
										onclick={(e) => startConnection(e, node.id, 'false')}
									>
										<span class="w-1.5 h-1.5 rounded-full bg-error"></span>
									</button>
								{:else}
									<button
										class="absolute -right-2.5 top-9 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-primary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md"
										title="Output port"
										onclick={(e) => startConnection(e, node.id, 'output')}
									>
										<span class="w-1.5 h-1.5 rounded-full bg-primary"></span>
									</button>
								{/if}
							{/if}

							<!-- Card Content Body -->
							<div class="p-3.5 space-y-2">
								<div class="flex items-center justify-between gap-2">
									<div class="flex items-center gap-2 min-w-0">
										<div class="p-1.5 rounded-xl bg-surface-container-high flex items-center justify-center">
											<span class="material-symbols-outlined text-base {visual.badgeText}">{visual.icon}</span>
										</div>
										<span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-md {visual.badgeBg} {visual.badgeText}">
											{node.type}
										</span>
									</div>
									<button
										class="text-on-surface-variant hover:text-error text-xs p-1"
										title="Delete node"
										onclick={(e) => {
											e.stopPropagation();
											selectedNodeId = node.id;
											deleteSelectedNode();
										}}
									>
										✕
									</button>
								</div>

								<!-- Title / Name -->
								<div class="font-headline font-bold text-sm text-on-surface leading-snug break-words">
									{node.data.name || node.data.exercise_name || node.data.title || node.data.variable_key || node.type}
								</div>

								<!-- Pills for Exercise & Superset -->
								{#if node.type === 'exerciseBlock' || node.type === 'exercise'}
									<div class="flex flex-wrap gap-1.5 text-xs pt-1">
										<span class="rounded bg-surface-container-high px-2 py-0.5 font-semibold text-on-surface">
											{node.data.sets || 3} sets
										</span>
										<span class="rounded bg-surface-container-high px-2 py-0.5 font-semibold text-on-surface">
											{node.data.reps || 5} reps
										</span>
										{#if node.data.target_load !== undefined}
											<span class="rounded bg-primary/10 text-primary border border-primary/20 px-2 py-0.5 font-bold">
												{node.data.target_load} {node.data.load_unit || 'kg'}
											</span>
										{/if}
										{#if node.data.max_load}
											<span class="rounded bg-amber-500/10 text-amber-300 border border-amber-500/20 px-1.5 py-0.5 font-bold text-[10px]">
												Cap: {node.data.max_load}kg
											</span>
										{/if}
									</div>
								{:else if node.type === 'superset'}
									<div class="space-y-1 text-xs pt-1">
										<div class="text-[11px] text-on-surface font-medium truncate">A: {node.data.exercise_a_name || 'Ex A'} ({node.data.reps_a} reps)</div>
										<div class="text-[11px] text-on-surface font-medium truncate">B: {node.data.exercise_b_name || 'Ex B'} ({node.data.reps_b} reps)</div>
									</div>
								{:else if node.type === 'ifCondition'}
									<div class="rounded-lg bg-surface-container-high p-1.5 font-mono text-[11px] text-amber-300 border border-amber-500/20">
										{node.data.left_operand} {node.data.operator} {node.data.right_operand}
									</div>
								{:else if node.type === 'adjustWeight'}
									<div class="text-xs text-emerald-300 font-semibold">
										{node.data.exercise_name || 'Exercise'}: {node.data.delta > 0 ? '+' : ''}{node.data.delta} kg
									</div>
								{:else if node.type === 'waveLoad'}
									<div class="text-xs text-tertiary font-semibold">
										{node.data.percentage}% of {node.data.base_variable}
									</div>
								{:else if node.type === 'dayBlock'}
									{#if node.data.subtitle}
										<div class="text-[11px] text-on-surface-variant truncate">{node.data.subtitle}</div>
									{/if}
								{/if}
							</div>
						</div>
					{/each}
				</div>

				<!-- Floating Navigation & Zoom Bar -->
				<div class="absolute bottom-4 left-4 bg-surface-container-low/90 backdrop-blur border border-outline-variant/20 rounded-xl p-1.5 flex items-center space-x-2 text-xs shadow-xl">
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface" onclick={() => (zoom = Math.max(0.4, zoom - 0.1))}>-</button>
					<span class="w-12 text-center text-on-surface font-mono">{Math.round(zoom * 100)}%</span>
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface" onclick={() => (zoom = Math.min(2.0, zoom + 0.1))}>+</button>
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface-variant text-[11px]" onclick={() => { panX = 40; panY = 40; zoom = 1; }}>Reset</button>
				</div>
			</main>

			<!-- Right Node Properties Drawer with RepEngine Forms -->
			{#if selectedNode}
				<aside class="w-80 bg-surface-container-low border-l border-outline-variant/20 p-5 overflow-y-auto z-10 flex flex-col">
					<div class="flex items-center justify-between pb-3 border-b border-outline-variant/20 mb-4">
						<div class="flex items-center gap-2">
							<span class="material-symbols-outlined text-primary text-lg">tune</span>
							<h3 class="font-headline font-bold text-sm text-on-surface">Properties</h3>
						</div>
						<button class="text-on-surface-variant hover:text-on-surface text-base" onclick={() => (selectedNodeId = null)}>✕</button>
					</div>

					<div class="space-y-4 text-xs">
						<div>
							<span class="text-on-surface-variant block mb-1 font-medium">Node Type</span>
							<input type="text" disabled value={selectedNode.type} class="w-full bg-surface-container border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface-variant font-mono" />
						</div>

						{#if selectedNode.type === 'dayBlock'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Day ID</span>
								<input type="text" bind:value={selectedNode.data.day_id} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Title</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Subtitle</span>
								<input type="text" bind:value={selectedNode.data.subtitle} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>

						{:else if selectedNode.type === 'exerciseBlock' || selectedNode.type === 'exercise'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name</span>
								<input type="text" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Sets</span>
									<input type="number" bind:value={selectedNode.data.sets} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Reps</span>
									<input type="text" bind:value={selectedNode.data.reps} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Target Load (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.target_load} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-primary font-bold focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Plate Cap (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.max_load} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-amber-300 font-bold focus:border-primary" placeholder="72" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Min Reps</span>
									<input type="number" bind:value={selectedNode.data.min_reps} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Max Reps</span>
									<input type="number" bind:value={selectedNode.data.max_reps} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
							</div>

						{:else if selectedNode.type === 'superset'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise A</span>
								<input type="text" bind:value={selectedNode.data.exercise_a_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise B</span>
								<input type="text" bind:value={selectedNode.data.exercise_b_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>

						{:else if selectedNode.type === 'ifCondition'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Left Operand</span>
								<input type="text" bind:value={selectedNode.data.left_operand} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="signal.rpe" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Operator</span>
								<select bind:value={selectedNode.data.operator} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono">
									<option value="==">==</option>
									<option value="!=">!=</option>
									<option value="<">&lt;</option>
									<option value="<=">&lt;=</option>
									<option value=">">&gt;</option>
									<option value=">=">&gt;=</option>
								</select>
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Right Operand (Float precision)</span>
								<input type="number" step="0.1" bind:value={selectedNode.data.right_operand} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-amber-300 font-bold focus:border-primary" />
							</div>

						{:else if selectedNode.type === 'adjustWeight'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name</span>
								<input type="text" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Delta Load (+/- kg)</span>
								<input type="number" step="0.5" bind:value={selectedNode.data.delta} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-emerald-300 font-bold focus:border-primary" />
							</div>
						{/if}

						<div class="pt-4 border-t border-outline-variant/20">
							<button
								class="w-full py-2 text-xs font-semibold rounded-xl bg-error/10 hover:bg-error/20 text-error border border-error/30 transition-colors flex items-center justify-center gap-1.5"
								onclick={deleteSelectedNode}
							>
								<span class="material-symbols-outlined text-sm">delete</span>
								Delete Node
							</button>
						</div>
					</div>
				</aside>
			{/if}
		</div>

	{:else}
		<!-- Simulator Panel with RepEngine Material 3 Tokens -->
		<div class="flex-1 p-8 bg-surface overflow-y-auto">
			<div class="max-w-4xl mx-auto space-y-6">
				<div class="bg-surface-container-low border border-outline-variant/20 rounded-2xl p-6 shadow-2xl">
					<div class="flex items-center gap-2 mb-1">
						<span class="material-symbols-outlined text-primary text-xl">play_circle</span>
						<h3 class="font-headline font-bold text-lg text-on-surface">Workout & Progression Simulator</h3>
					</div>
					<p class="text-xs text-on-surface-variant mb-6">
						Resolve prescribed workout days and simulate real workout performance to test conditional branch rules.
					</p>

					<!-- Day Picker & Fetch -->
					<div class="flex items-center space-x-3 mb-6">
						<input
							type="text"
							bind:value={simDayId}
							class="bg-surface-container-high border border-outline-variant/30 rounded-xl px-3.5 py-2 text-xs text-on-surface focus:border-primary font-mono"
							placeholder="day_1"
						/>
						<button
							class="btn-primary-gradient px-4 py-2 text-xs font-bold text-on-primary-fixed rounded-xl shadow-md hover:brightness-110 active:scale-95 transition-all"
							onclick={runSimResolveDay}
							disabled={simIsLoading}
						>
							Resolve Day
						</button>
					</div>

					<!-- Resolved Day Prescription -->
					{#if simResolvedDay}
						<div class="bg-surface-container rounded-xl p-4 border border-outline-variant/20 mb-6">
							<div class="text-xs font-bold text-secondary uppercase tracking-wider mb-2 flex items-center gap-1.5">
								<span class="material-symbols-outlined text-sm">event</span>
								{simResolvedDay.day_name} ({simResolvedDay.day_id})
							</div>
							<div class="space-y-2">
								{#each simResolvedDay.items as item}
									<div class="flex items-center justify-between p-3 rounded-xl bg-surface-container-high border border-outline-variant/20 text-xs">
										<span class="font-bold text-on-surface">
											{#if item.type === 'superset'}
												{item.exercise_a_name} + {item.exercise_b_name}
											{:else}
												{item.exercise_name}
											{/if}
										</span>
										<div class="flex items-center gap-2">
											{#if item.type === 'superset'}
												<span class="rounded bg-surface-container px-2 py-0.5 text-on-surface font-semibold">
													{item.sets} sets (A: {item.reps_a} @ {item.target_load_a}kg, B: {item.reps_b} @ {item.target_load_b}kg)
												</span>
											{:else}
												<span class="rounded bg-surface-container px-2 py-0.5 text-on-surface font-semibold">{item.sets} x {item.target_reps}</span>
												<span class="rounded bg-primary/10 text-primary border border-primary/20 px-2 py-0.5 font-bold">{item.target_load}kg</span>
												{#if item.at_equipment_cap}
													<span class="rounded bg-amber-500/10 text-amber-300 border border-amber-500/20 px-2 py-0.5 font-bold text-[10px]">At Plate Cap</span>
												{/if}
											{/if}
										</div>
									</div>
								{/each}
							</div>
						</div>

						<!-- Signal Inputs -->
						<div class="bg-surface-container rounded-xl p-5 border border-outline-variant/20 space-y-4">
							<div class="text-xs font-bold text-tertiary uppercase tracking-wider flex items-center gap-1.5">
								<span class="material-symbols-outlined text-sm">tune</span>
								Simulate Completed Workout Performance
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-xs">
								<label class="flex items-center space-x-2.5 p-3 rounded-xl bg-surface-container-high border border-outline-variant/20 cursor-pointer">
									<input type="checkbox" bind:checked={simFailed} class="rounded bg-surface-container border-outline-variant text-primary focus:ring-primary" />
									<span class="font-semibold text-on-surface">Failed Target Reps</span>
								</label>
								<div class="p-3 rounded-xl bg-surface-container-high border border-outline-variant/20">
									<span class="text-on-surface-variant block mb-1 font-medium">Logged RPE (Exertion)</span>
									<input type="number" step="0.5" min="6" max="10" bind:value={simRPE} class="w-full bg-surface-container border border-outline-variant/30 rounded-lg px-2.5 py-1 text-on-surface font-bold focus:border-primary" />
								</div>
								<div class="p-3 rounded-xl bg-surface-container-high border border-outline-variant/20">
									<span class="text-on-surface-variant block mb-1 font-medium">AMRAP Set Reps</span>
									<input type="number" min="0" bind:value={simAMRAP} class="w-full bg-surface-container border border-outline-variant/30 rounded-lg px-2.5 py-1 text-on-surface font-bold focus:border-primary" />
								</div>
							</div>
							<button
								class="btn-primary-gradient px-4 py-2.5 text-xs font-bold text-on-primary-fixed rounded-xl shadow-md hover:brightness-110 active:scale-95 transition-all flex items-center gap-1.5"
								onclick={runSimEvaluate}
								disabled={simIsLoading}
							>
								<span class="material-symbols-outlined text-base">bolt</span>
								Evaluate Progression Graph
							</button>
						</div>
					{/if}

					<!-- Evaluation Result & Audit Trail -->
					{#if simEvalResult}
						<div class="mt-6 bg-surface-container rounded-xl p-5 border border-outline-variant/20 space-y-3">
							<div class="text-xs font-bold text-primary uppercase tracking-wider flex items-center gap-1.5">
								<span class="material-symbols-outlined text-sm">history_edu</span>
								Progression Transitions & Rationale
							</div>
							<div class="space-y-2">
								{#each simEvalResult.transitions as tr}
									<div class="text-xs p-3 rounded-xl bg-surface-container-high border border-outline-variant/20 flex items-center justify-between gap-3">
										<span class="font-mono text-secondary text-[11px] font-bold px-2 py-0.5 rounded bg-secondary/10 border border-secondary/20">{tr.action}</span>
										<span class="text-on-surface font-medium flex-1">{tr.rationale}</span>
									</div>
								{/each}
							</div>
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>
