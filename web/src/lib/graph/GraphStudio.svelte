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
	let panX = $state(0);
	let panY = $state(0);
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

	function getCategoryColor(type: string): { bg: string; border: string; badge: string; text: string } {
		const meta = NODE_CATALOG.find((m) => m.type === type);
		const cat = meta?.category || 'structural';
		switch (cat) {
			case 'structural':
				return { bg: 'bg-slate-900', border: 'border-blue-500/50', badge: 'bg-blue-900/60 text-blue-300', text: 'text-blue-400' };
			case 'flow':
				return { bg: 'bg-slate-900', border: 'border-amber-500/50', badge: 'bg-amber-900/60 text-amber-300', text: 'text-amber-400' };
			case 'progression':
				return { bg: 'bg-slate-900', border: 'border-emerald-500/50', badge: 'bg-emerald-900/60 text-emerald-300', text: 'text-emerald-400' };
			default:
				return { bg: 'bg-slate-900', border: 'border-slate-700', badge: 'bg-slate-800 text-slate-300', text: 'text-slate-400' };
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

		// Check if edge already exists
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
				x: Math.round((-panX + 300) / zoom / 20) * 20,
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
				saveMessage = 'Graph workflow saved successfully!';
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

<div class="flex flex-col h-[calc(100vh-80px)] bg-slate-950 text-slate-100 select-none">
	<!-- Studio Header Bar -->
	<header class="flex items-center justify-between px-6 py-3 bg-slate-900 border-b border-slate-800 z-10">
		<div class="flex items-center space-x-4">
			<span class="font-bold text-lg tracking-tight bg-gradient-to-r from-blue-400 via-indigo-300 to-purple-400 bg-clip-text text-transparent">
				{graph.name}
			</span>
			<span class="text-xs px-2 py-0.5 rounded-full bg-indigo-950 text-indigo-300 border border-indigo-700/50">
				Graph v2 Engine
			</span>
			{#if saveMessage}
				<span class="text-xs font-medium px-3 py-1 rounded bg-blue-900/50 text-blue-200 border border-blue-600/50 animate-fade-in">
					{saveMessage}
				</span>
			{/if}
		</div>

		<div class="flex items-center space-x-3">
			<div class="inline-flex rounded-lg bg-slate-800 p-0.5 border border-slate-700">
				<button
					class="px-3 py-1.5 text-xs font-medium rounded-md transition-colors {activeTab === 'studio' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'}"
					onclick={() => (activeTab = 'studio')}
				>
					Visual Canvas
				</button>
				<button
					class="px-3 py-1.5 text-xs font-medium rounded-md transition-colors {activeTab === 'simulator' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'}"
					onclick={() => {
						activeTab = 'simulator';
						runSimResolveDay();
					}}
				>
					Simulator & Autoreg
				</button>
			</div>

			<button
				class="px-4 py-1.5 text-xs font-semibold rounded-md bg-blue-600 hover:bg-blue-500 text-white transition-all shadow disabled:opacity-50"
				onclick={saveGraph}
				disabled={isSaving}
			>
				{isSaving ? 'Saving...' : 'Save Graph'}
			</button>
		</div>
	</header>

	{#if activeTab === 'studio'}
		<div class="flex flex-1 overflow-hidden relative">
			<!-- Left Node Palette -->
			<aside class="w-64 bg-slate-900/90 backdrop-blur border-r border-slate-800 flex flex-col z-10 overflow-y-auto">
				<div class="p-4 border-b border-slate-800">
					<h3 class="text-xs font-bold text-slate-400 uppercase tracking-wider">Node Palette</h3>
					<p class="text-[11px] text-slate-500 mt-1">Click to add node to canvas</p>
				</div>

				<div class="p-3 space-y-4">
					<div>
						<h4 class="text-[10px] font-bold text-blue-400 uppercase tracking-wider px-2 mb-2">Structure</h4>
						<div class="space-y-1">
							{#each NODE_CATALOG.filter((n) => n.category === 'structural') as item}
								<button
									class="w-full text-left px-2.5 py-2 rounded-lg bg-slate-800/60 hover:bg-slate-800 border border-slate-700/50 hover:border-blue-500/50 transition-all group"
									onclick={() => addNodeFromPalette(item)}
								>
									<div class="text-xs font-medium text-slate-200 group-hover:text-blue-300">{item.label}</div>
									<div class="text-[10px] text-slate-400 truncate">{item.description}</div>
								</button>
							{/each}
						</div>
					</div>

					<div>
						<h4 class="text-[10px] font-bold text-amber-400 uppercase tracking-wider px-2 mb-2">Flow Control</h4>
						<div class="space-y-1">
							{#each NODE_CATALOG.filter((n) => n.category === 'flow') as item}
								<button
									class="w-full text-left px-2.5 py-2 rounded-lg bg-slate-800/60 hover:bg-slate-800 border border-slate-700/50 hover:border-amber-500/50 transition-all group"
									onclick={() => addNodeFromPalette(item)}
								>
									<div class="text-xs font-medium text-slate-200 group-hover:text-amber-300">{item.label}</div>
									<div class="text-[10px] text-slate-400 truncate">{item.description}</div>
								</button>
							{/each}
						</div>
					</div>

					<div>
						<h4 class="text-[10px] font-bold text-emerald-400 uppercase tracking-wider px-2 mb-2">Progression</h4>
						<div class="space-y-1">
							{#each NODE_CATALOG.filter((n) => n.category === 'progression') as item}
								<button
									class="w-full text-left px-2.5 py-2 rounded-lg bg-slate-800/60 hover:bg-slate-800 border border-slate-700/50 hover:border-emerald-500/50 transition-all group"
									onclick={() => addNodeFromPalette(item)}
								>
									<div class="text-xs font-medium text-slate-200 group-hover:text-emerald-300">{item.label}</div>
									<div class="text-[10px] text-slate-400 truncate">{item.description}</div>
								</button>
							{/each}
						</div>
					</div>
				</div>
			</aside>

			<!-- Canvas Workspace -->
			<!-- svelte-ignore a11y_no_static_element_interactions -->
			<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
			<main
				class="flex-1 h-full bg-[#0b0f19] relative overflow-hidden cursor-grab active:cursor-grabbing"
				onmousedown={handleCanvasMouseDown}
				onmousemove={handleCanvasMouseMove}
				onmouseup={handleCanvasMouseUp}
			>
				<!-- Grid background -->
				<svg class="absolute inset-0 w-full h-full pointer-events-none opacity-20">
					<defs>
						<pattern id="grid" width="30" height="30" patternUnits="userSpaceOnUse">
							<circle cx="15" cy="15" r="1" fill="#475569" />
						</pattern>
					</defs>
					<rect width="100%" height="100%" fill="url(#grid)" />
				</svg>

				<!-- Zoom & Pan Container -->
				<div
					class="absolute inset-0 origin-top-left transition-transform duration-75"
					style="transform: translate({panX}px, {panY}px) scale({zoom});"
				>
					<!-- Edges Layer -->
					<svg class="absolute inset-0 w-[5000px] h-[5000px] pointer-events-none overflow-visible">
						{#each graph.edges as edge (edge.id)}
							{@const srcNode = graph.nodes.find((n) => n.id === edge.source)}
							{@const tgtNode = graph.nodes.find((n) => n.id === edge.target)}
							{#if srcNode && tgtNode}
								{@const x1 = srcNode.position.x + 200}
								{@const y1 = srcNode.position.y + 40}
								{@const x2 = tgtNode.position.x}
								{@const y2 = tgtNode.position.y + 40}
								{@const dx = Math.max(40, (x2 - x1) / 2)}
								{@const isFailedBranch = edge.sourceHandle === 'failed' || edge.sourceHandle === 'false'}
								{@const strokeColor = isFailedBranch ? '#ef4444' : '#6366f1'}

								<g class="pointer-events-auto cursor-pointer group" onclick={(e) => deleteEdge(edge.id, e)}>
									<path
										d="M {x1} {y1} C {x1 + dx} {y1}, {x2 - dx} {y2}, {x2} {y2}"
										fill="none"
										stroke={strokeColor}
										stroke-width="2.5"
										stroke-linecap="round"
										class="group-hover:stroke-red-400 group-hover:stroke-[3.5] transition-all"
									/>
									<circle cx={(x1 + x2) / 2} cy={(y1 + y2) / 2} r="4" fill={strokeColor} />
								</g>
							{/if}
						{/each}

						<!-- Pending connection preview wire -->
						{#if connectingSourceNodeId}
							{@const srcNode = graph.nodes.find((n) => n.id === connectingSourceNodeId)}
							{#if srcNode}
								{@const x1 = srcNode.position.x + 200}
								{@const y1 = srcNode.position.y + 40}
								<path
									d="M {x1} {y1} C {x1 + 60} {y1}, {connectMouseX - 60} {connectMouseY}, {connectMouseX} {connectMouseY}"
									fill="none"
									stroke="#38bdf8"
									stroke-width="2"
									stroke-dasharray="4"
								/>
							{/if}
						{/if}
					</svg>

					<!-- Nodes Layer -->
					{#each graph.nodes as node (node.id)}
						{@const styleColor = getCategoryColor(node.type)}
						{@const isSelected = selectedNodeId === node.id}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="node-card absolute w-[200px] rounded-xl {styleColor.bg} border {isSelected ? 'border-indigo-400 shadow-lg shadow-indigo-500/20 ring-2 ring-indigo-500/30' : styleColor.border} p-3 cursor-move shadow-md transition-shadow"
							style="left: {node.position.x}px; top: {node.position.y}px;"
							onmousedown={(e) => startNodeDrag(e, node.id)}
						>
							<!-- Left Input Port -->
							{#if node.type !== 'start'}
								<button
									class="absolute -left-2.5 top-8 w-5 h-5 rounded-full bg-slate-800 border-2 border-indigo-400 hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair"
									title="Input handle"
									onclick={(e) => completeConnection(e, node.id)}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-indigo-400"></span>
								</button>
							{/if}

							<!-- Right Output Port -->
							{#if node.type !== 'dayEnd'}
								<button
									class="absolute -right-2.5 top-8 w-5 h-5 rounded-full bg-slate-800 border-2 border-indigo-400 hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair"
									title="Connect to next node"
									onclick={(e) => startConnection(e, node.id, 'output')}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-indigo-400"></span>
								</button>
							{/if}

							<!-- Header -->
							<div class="flex items-center justify-between mb-2">
								<span class="text-[10px] font-bold px-1.5 py-0.5 rounded uppercase tracking-wider {styleColor.badge}">
									{node.type}
								</span>
								<button
									class="text-slate-500 hover:text-red-400 text-xs px-1"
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

							<!-- Node Content Summary -->
							<div class="text-xs font-semibold text-slate-100 truncate">
								{node.data.name || node.data.exercise_name || node.data.title || node.data.variable_key || node.type}
							</div>

							<div class="text-[11px] text-slate-400 mt-1 leading-tight line-clamp-2">
								{#if node.type === 'exerciseBlock'}
									{node.data.sets || 3}x{node.data.reps || 5} @ {node.data.target_load || 0}kg
									{#if node.data.max_load}(cap {node.data.max_load}kg){/if}
								{:else if node.type === 'superset'}
									{node.data.exercise_a_name || 'Ex A'} + {node.data.exercise_b_name || 'Ex B'}
								{:else if node.type === 'ifCondition'}
									{node.data.left_operand} {node.data.operator} {node.data.right_operand}
								{:else if node.type === 'adjustWeight'}
									{node.data.exercise_name || 'Exercise'}: {node.data.delta > 0 ? '+' : ''}{node.data.delta}kg
								{:else if node.type === 'adjustTM'}
									{node.data.lift_name}: {node.data.delta > 0 ? '+' : ''}{node.data.delta}kg TM
								{:else if node.type === 'waveLoad'}
									{node.data.percentage}% of {node.data.base_variable}
								{:else if node.type === 'changeStage'}
									To {node.data.new_stage} ({node.data.sets}x{node.data.reps})
								{:else}
									{node.data.subtitle || node.data.description || ''}
								{/if}
							</div>
						</div>
					{/each}
				</div>

				<!-- Canvas Control Floating Widget -->
				<div class="absolute bottom-4 left-4 bg-slate-900/90 border border-slate-800 rounded-lg p-1.5 flex items-center space-x-2 text-xs">
					<button class="px-2 py-1 bg-slate-800 hover:bg-slate-700 rounded" onclick={() => (zoom = Math.max(0.4, zoom - 0.1))}>-</button>
					<span class="w-12 text-center text-slate-300 font-mono">{Math.round(zoom * 100)}%</span>
					<button class="px-2 py-1 bg-slate-800 hover:bg-slate-700 rounded" onclick={() => (zoom = Math.min(2.0, zoom + 0.1))}>+</button>
					<button class="px-2 py-1 bg-slate-800 hover:bg-slate-700 rounded text-slate-400" onclick={() => { panX = 0; panY = 0; zoom = 1; }}>Reset</button>
				</div>
			</main>

			<!-- Right Node Properties Drawer -->
			{#if selectedNode}
				<aside class="w-80 bg-slate-900/95 backdrop-blur border-l border-slate-800 p-5 overflow-y-auto z-10 flex flex-col">
					<div class="flex items-center justify-between pb-3 border-b border-slate-800 mb-4">
						<h3 class="text-sm font-bold text-slate-200">Node Properties</h3>
						<button class="text-slate-400 hover:text-slate-200 text-sm" onclick={() => (selectedNodeId = null)}>✕</button>
					</div>

					<div class="space-y-4 text-xs">
						<div>
							<span class="text-slate-400 block mb-1">Node Type</span>
							<input type="text" disabled value={selectedNode.type} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-slate-300 font-mono" />
						</div>

						<!-- Dynamic Form based on Node Type -->
						{#if selectedNode.type === 'dayBlock'}
							<div>
								<span class="text-slate-400 block mb-1">Day ID</span>
								<input type="text" bind:value={selectedNode.data.day_id} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Title</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Subtitle</span>
								<input type="text" bind:value={selectedNode.data.subtitle} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>

						{:else if selectedNode.type === 'exerciseBlock'}
							<div>
								<span class="text-slate-400 block mb-1">Exercise Name</span>
								<input type="text" bind:value={selectedNode.data.exercise_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-slate-400 block mb-1">Sets</span>
									<input type="number" bind:value={selectedNode.data.sets} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">Reps</span>
									<input type="text" bind:value={selectedNode.data.reps} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-slate-400 block mb-1">Target Load (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.target_load} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">Plate Cap (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.max_load} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" placeholder="72" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-slate-400 block mb-1">Min Reps (Window)</span>
									<input type="number" bind:value={selectedNode.data.min_reps} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">Max Reps (Window)</span>
									<input type="number" bind:value={selectedNode.data.max_reps} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
							</div>

						{:else if selectedNode.type === 'superset'}
							<div>
								<span class="text-slate-400 block mb-1">Exercise A</span>
								<input type="text" bind:value={selectedNode.data.exercise_a_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Exercise B</span>
								<input type="text" bind:value={selectedNode.data.exercise_b_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-slate-400 block mb-1">Reps A</span>
									<input type="text" bind:value={selectedNode.data.reps_a} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">Reps B</span>
									<input type="text" bind:value={selectedNode.data.reps_b} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
							</div>

						{:else if selectedNode.type === 'ifCondition'}
							<div>
								<span class="text-slate-400 block mb-1">Left Operand</span>
								<input type="text" bind:value={selectedNode.data.left_operand} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" placeholder="signal.rpe" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Operator</span>
								<select bind:value={selectedNode.data.operator} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white">
									<option value="==">==</option>
									<option value="!=">!=</option>
									<option value="<">&lt;</option>
									<option value="<=">&lt;=</option>
									<option value=">">&gt;</option>
									<option value=">=">&gt;=</option>
								</select>
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Right Operand (Float precision)</span>
								<input type="number" step="0.1" bind:value={selectedNode.data.right_operand} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>

						{:else if selectedNode.type === 'adjustWeight'}
							<div>
								<span class="text-slate-400 block mb-1">Exercise Name</span>
								<input type="text" bind:value={selectedNode.data.exercise_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Delta Weight (+/- kg)</span>
								<input type="number" step="0.5" bind:value={selectedNode.data.delta} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Plate Cap (kg)</span>
								<input type="number" step="0.5" bind:value={selectedNode.data.equipment_cap} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" placeholder="72" />
							</div>

						{:else if selectedNode.type === 'adjustTM'}
							<div>
								<span class="text-slate-400 block mb-1">Lift Name</span>
								<input type="text" bind:value={selectedNode.data.lift_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">Delta TM (+/- kg)</span>
								<input type="number" step="0.5" bind:value={selectedNode.data.delta} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>

						{:else if selectedNode.type === 'changeStage'}
							<div>
								<span class="text-slate-400 block mb-1">Exercise Name</span>
								<input type="text" bind:value={selectedNode.data.exercise_name} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div>
								<span class="text-slate-400 block mb-1">New Stage ID</span>
								<input type="text" bind:value={selectedNode.data.new_stage} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-slate-400 block mb-1">Sets</span>
									<input type="number" bind:value={selectedNode.data.sets} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">Reps</span>
									<input type="text" bind:value={selectedNode.data.reps} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1.5 text-white" />
								</div>
							</div>
						{/if}

						<div class="pt-4 border-t border-slate-800">
							<button
								class="w-full py-2 text-xs font-semibold rounded bg-red-950/60 hover:bg-red-900/80 text-red-300 border border-red-800/50 transition-colors"
								onclick={deleteSelectedNode}
							>
								Delete Node
							</button>
						</div>
					</div>
				</aside>
			{/if}
		</div>

	{:else}
		<!-- Simulator & Dry Run Panel -->
		<div class="flex-1 p-8 bg-slate-950 overflow-y-auto">
			<div class="max-w-4xl mx-auto space-y-6">
				<div class="bg-slate-900 border border-slate-800 rounded-xl p-6 shadow-xl">
					<h3 class="text-lg font-bold text-slate-100 mb-1">Workout & Autoregulation Simulator</h3>
					<p class="text-xs text-slate-400 mb-6">
						Test how your graph resolves daily workouts and executes conditional progression rules before hitting the gym.
					</p>

					<!-- Day Picker & Fetch -->
					<div class="flex items-center space-x-3 mb-6">
						<input
							type="text"
							bind:value={simDayId}
							class="bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-xs text-white"
							placeholder="day_1"
						/>
						<button
							class="px-4 py-1.5 text-xs font-semibold bg-indigo-600 hover:bg-indigo-500 rounded text-white"
							onclick={runSimResolveDay}
							disabled={simIsLoading}
						>
							Resolve Day
						</button>
					</div>

					<!-- Resolved Day Prescription -->
					{#if simResolvedDay}
						<div class="bg-slate-950 rounded-lg p-4 border border-slate-800 mb-6">
							<div class="text-xs font-bold text-indigo-400 uppercase tracking-wider mb-2">
								Resolved: {simResolvedDay.day_name} ({simResolvedDay.day_id})
							</div>
							<div class="space-y-2">
								{#each simResolvedDay.items as item}
									<div class="flex items-center justify-between p-2 rounded bg-slate-900 text-xs">
										<span class="font-medium text-slate-200">
											{#if item.type === 'superset'}
												{item.exercise_a_name} + {item.exercise_b_name}
											{:else}
												{item.exercise_name}
											{/if}
										</span>
										<span class="text-slate-400">
											{#if item.type === 'superset'}
												{item.sets} sets (A: {item.reps_a} @ {item.target_load_a}kg, B: {item.reps_b} @ {item.target_load_b}kg)
											{:else}
												{item.sets} x {item.target_reps} @ {item.target_load}kg
												{#if item.at_equipment_cap}<span class="text-amber-400 ml-1">(At Plate Cap)</span>{/if}
											{/if}
										</span>
									</div>
								{/each}
							</div>
						</div>

						<!-- Signal Inputs -->
						<div class="bg-slate-950 rounded-lg p-4 border border-slate-800 space-y-4">
							<div class="text-xs font-bold text-emerald-400 uppercase tracking-wider">
								Simulate Completed Workout Performance
							</div>
							<div class="grid grid-cols-3 gap-4 text-xs">
								<label class="flex items-center space-x-2">
									<input type="checkbox" bind:checked={simFailed} class="rounded bg-slate-800 border-slate-700 text-red-500" />
									<span class="text-slate-300">Failed Required Reps</span>
								</label>
								<div>
									<span class="text-slate-400 block mb-1">Logged RPE (Rate of Exertion)</span>
									<input type="number" step="0.5" min="6" max="10" bind:value={simRPE} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1 text-white" />
								</div>
								<div>
									<span class="text-slate-400 block mb-1">AMRAP Set Reps</span>
									<input type="number" min="0" bind:value={simAMRAP} class="w-full bg-slate-800 border border-slate-700 rounded px-2.5 py-1 text-white" />
								</div>
							</div>
							<button
								class="px-4 py-2 text-xs font-semibold bg-emerald-600 hover:bg-emerald-500 text-white rounded shadow"
								onclick={runSimEvaluate}
								disabled={simIsLoading}
							>
								Evaluate Progression Graph
							</button>
						</div>
					{/if}

					<!-- Evaluation Result & Audit Trail -->
					{#if simEvalResult}
						<div class="mt-6 bg-slate-950 rounded-lg p-4 border border-slate-800">
							<div class="text-xs font-bold text-blue-400 uppercase tracking-wider mb-2">
								Engine Transitions & Rationale
							</div>
							<div class="space-y-1.5">
								{#each simEvalResult.transitions as tr}
									<div class="text-xs p-2 rounded bg-slate-900 border border-slate-800 text-slate-300 flex items-center justify-between">
										<span class="font-mono text-indigo-300 text-[11px]">{tr.action}</span>
										<span class="text-slate-200">{tr.rationale}</span>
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
