<script lang="ts">
	import { onMount } from 'svelte';
	import {
		type WorkflowGraph,
		type GraphNode,
		type GraphEdge,
		NODE_CATALOG
	} from './types';
	import { autoLayoutGraph, clonePlain, getEstimatedNodeHeight } from './autoLayout';
	import { EXERCISE_CATALOG } from './exercises';
	import ExerciseDemoModal from '$lib/components/ExerciseDemoModal.svelte';
	import WorkoutPreview from './WorkoutPreview.svelte';
	import ExerciseCombobox from './ExerciseCombobox.svelte';
	import DayOutlinePanel from './DayOutlinePanel.svelte';
	import {
		serializeSelectionToClipboard,
		parseClipboardPayload,
		instantiateClipboardPayload,
		type GraphClipboardPayload
	} from './clipboard';
	import {
		applyProgressionPresetToGraph,
		type ProgressionPresetKind,
		type ProgressionPresetConfig
	} from './progressionPresets';
	import {
		createHistoryStack,
		pushHistory,
		undoHistory,
		redoHistory,
		canUndo,
		canRedo,
		type HistoryStack
	} from './history';
	import { lintWorkflowGraph, type GraphLintIssue } from './lint';
	import {
		canMoveNodeWithinDay,
		duplicateNodeWithinDay,
		insertExerciseAfterInDay,
		moveNodeWithinDay
	} from './dayOrder';
	import GraphMinimap from './GraphMinimap.svelte';
	import {
		BUILTIN_SNIPPETS,
		CUSTOM_SNIPPETS_STORAGE_KEY,
		deleteCustomSnippet,
		insertSnippetIntoGraph,
		loadCustomSnippets,
		saveSelectionAsSnippet,
		type GraphSnippet
	} from './subgraphSnippets';

	interface Props {
		workflowId: number;
		initialGraph: WorkflowGraph;
		onSaveSuccess?: () => void;
	}

	let { workflowId, initialGraph, onSaveSuccess }: Props = $props();

	// Reactive graph state (use clonePlain so Svelte 5 Proxies never cause DataCloneError)
	let graph = $state<WorkflowGraph>(clonePlain(initialGraph));
	let measuredHeights = $state<Record<string, number>>({});
	let selectedNodeIds = $state<Set<string>>(new Set());
	let demoModalState = $state<{ open: boolean; name: string; slug: string }>({
		open: false,
		name: '',
		slug: ''
	});

	function openExerciseDemo(name: string, slug?: string) {
		demoModalState = {
			open: true,
			name,
			slug: slug || ''
		};
	}
	const nodeById = $derived(new Map(graph.nodes.map((n) => [n.id, n])));
	const dayBlockNodes = $derived(graph.nodes.filter((n) => n.type === 'dayBlock'));
	const standardNodes = $derived(graph.nodes.filter((n) => n.type !== 'dayBlock'));
	const selectedNodeId = $derived(selectedNodeIds.size === 1 ? Array.from(selectedNodeIds)[0] : null);
	const selectedNode = $derived(selectedNodeId ? nodeById.get(selectedNodeId) || null : null);
	const exerciseNameSuggestions = $derived.by(() => {
		const seen = new Set<string>();
		for (const n of standardNodes) {
			for (const k of ['exercise_name', 'exercise_a_name', 'exercise_b_name']) {
				const v = typeof n.data?.[k] === 'string' ? n.data[k].trim() : '';
				if (v) seen.add(v);
			}
		}
		for (const item of EXERCISE_CATALOG) {
			seen.add(item.name);
		}
		return Array.from(seen);
	});

	let activeTab = $state<'studio' | 'preview'>('studio');
	let leftSidebarTab = $state<'palette' | 'outline' | 'snippets'>('palette');
	let showMinimap = $state(true);
	let customSnippets = $state<GraphSnippet[]>([]);
	let savingSnippet = $state(false);
	let snippetNameInput = $state('');
	let snippetDescInput = $state('');
	let isSaving = $state(false);
	let saveMessage = $state<string | null>(null);

	// Undo / Redo & Dirty State
	let historyStack = $state<HistoryStack>(createHistoryStack(40));
	let editRevision = $state(0);
	let savedRevision = $state(0);
	const isDirty = $derived(editRevision !== savedRevision);
	const canUndoGraph = $derived(canUndo(historyStack));
	const canRedoGraph = $derived(canRedo(historyStack));
	let inspectorFocusSnapshot: WorkflowGraph | null = null;
	let inspectorFocusSnapshotJson: string | null = null;

	function recordHistory(label: string) {
		historyStack = pushHistory(historyStack, $state.snapshot(graph) as WorkflowGraph, label);
		editRevision += 1;
	}

	function performUndo() {
		const res = undoHistory(historyStack, $state.snapshot(graph) as WorkflowGraph);
		if (!res) return;
		historyStack = res.stack;
		graph = clonePlain(res.graph);
		editRevision += 1;
		selectedNodeIds = new Set();
		quickAddTarget = null;
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast(`Undid: ${res.label}`);
	}

	function performRedo() {
		const res = redoHistory(historyStack, $state.snapshot(graph) as WorkflowGraph);
		if (!res) return;
		historyStack = res.stack;
		graph = clonePlain(res.graph);
		editRevision += 1;
		selectedNodeIds = new Set();
		quickAddTarget = null;
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast(`Redid: ${res.label}`);
	}

	// Day Collapse, Reorder & Context Menu state
	let collapsedDayIds = $state<Set<string>>(new Set());

	function toggleDayCollapse(dayId: string) {
		const next = new Set(collapsedDayIds);
		if (next.has(dayId)) {
			next.delete(dayId);
		} else {
			next.add(dayId);
		}
		collapsedDayIds = next;
	}

	const collapsedChildIds = $derived.by(() => {
		const set = new Set<string>();
		if (collapsedDayIds.size === 0) return set;
		const collapsedDayKeys = new Set<string>();
		for (const d of dayBlockNodes) {
			if (collapsedDayIds.has(d.id)) {
				collapsedDayKeys.add(d.id);
				if (d.data?.day_id) collapsedDayKeys.add(String(d.data.day_id));
			}
		}
		for (const n of standardNodes) {
			if (n.parentId && collapsedDayKeys.has(n.parentId)) {
				set.add(n.id);
			}
		}
		return set;
	});

	const dayJumperItems = $derived.by(() => {
		const list: Array<{ id: string; label: string; isStart?: boolean }> = [];
		const startNode = graph.nodes.find((n) => n.type === 'start');
		if (startNode) list.push({ id: startNode.id, label: 'Start', isStart: true });
		const sortedDays = [...dayBlockNodes].sort((a, b) => {
			const oa = Number(a.data?.day_order);
			const ob = Number(b.data?.day_order);
			if (Number.isFinite(oa) && Number.isFinite(ob) && oa !== ob) return oa - ob;
			return a.position.x - b.position.x;
		});
		for (const d of sortedDays) {
			list.push({
				id: d.id,
				label: String(d.data?.name || d.data?.label || d.data?.day_id || 'Day')
			});
		}
		return list;
	});

	const selectedMoveStatus = $derived.by(() => {
		if (!selectedNodeId) return { canMoveUp: false, canMoveDown: false, dayId: null };
		return canMoveNodeWithinDay($state.snapshot(graph) as WorkflowGraph, selectedNodeId);
	});

	function reorderNodeInDay(nodeId: string, direction: 'up' | 'down') {
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const { graph: nextGraph, moved } = moveNodeWithinDay(snapshot, nodeId, direction);
		if (!moved) return;
		recordHistory(`Move node ${direction}`);
		graph = clonePlain(nextGraph);
		selectedNodeIds = new Set([nodeId]);
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast(`Moved ${direction}`);
	}

	function handleInsertExerciseAfter(dayId: string, afterNodeId: string) {
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const { graph: nextGraph, newNodeId } = insertExerciseAfterInDay(snapshot, dayId, afterNodeId);
		if (!newNodeId) return;
		recordHistory('Insert exercise in day');
		graph = clonePlain(nextGraph);
		selectedNodeIds = new Set([newNodeId]);
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast('Added exercise');
	}

	function handleDuplicateInDay(nodeId: string) {
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const { graph: nextGraph, newNodeId } = duplicateNodeWithinDay(snapshot, nodeId);
		if (!newNodeId) return;
		recordHistory('Duplicate exercise in day');
		graph = clonePlain(nextGraph);
		selectedNodeIds = new Set([newNodeId]);
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast('Duplicated in day');
	}

	function persistCustomSnippets(list: GraphSnippet[]) {
		customSnippets = list;
		try {
			localStorage.setItem(CUSTOM_SNIPPETS_STORAGE_KEY, JSON.stringify(list));
		} catch {
			// ignore storage quota errors
		}
	}

	function handleSaveSelectionAsSnippet() {
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const { snippets, created } = saveSelectionAsSnippet(
			snippetNameInput,
			snippetDescInput,
			snapshot,
			selectedNodeIds,
			$state.snapshot(customSnippets) as GraphSnippet[]
		);
		if (!created) {
			showToast('Enter a name and select at least 1 non-start node');
			return;
		}
		persistCustomSnippets(snippets);
		savingSnippet = false;
		snippetNameInput = '';
		snippetDescInput = '';
		showToast(`Saved snippet "${created.name}"`);
	}

	function handleInsertSnippet(snippet: GraphSnippet) {
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		let targetParentId: string | undefined;
		let connectFromNodeId: string | undefined;
		if (selectedNode) {
			if (selectedNode.type === 'dayBlock') {
				targetParentId = selectedNode.id;
			} else if (selectedNode.parentId) {
				targetParentId = selectedNode.parentId;
				if (selectedNode.type !== 'dayEnd') {
					connectFromNodeId = selectedNode.id;
				}
			}
		}
		const anchor = {
			x: Math.round((-panX + 260) / zoom / 20) * 20,
			y: Math.round((-panY + 180) / zoom / 20) * 20
		};
		const { graph: nextGraph, newIds } = insertSnippetIntoGraph(snippet, snapshot, {
			anchor,
			targetParentId,
			connectFromNodeId
		});
		if (newIds.size === 0) return;
		recordHistory(`Insert snippet: ${snippet.name}`);
		graph = clonePlain(nextGraph);
		selectedNodeIds = newIds;
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast(`Inserted "${snippet.name}"`);
	}

	type ContextMenuState =
		| { kind: 'node'; nodeId: string; x: number; y: number }
		| { kind: 'canvas'; graphX: number; graphY: number; x: number; y: number };
	let contextMenu = $state<ContextMenuState | null>(null);

	function openNodeContextMenu(e: MouseEvent, nodeId: string) {
		e.preventDefault();
		e.stopPropagation();
		if (!canvasElement) return;
		const rect = canvasElement.getBoundingClientRect();
		if (!selectedNodeIds.has(nodeId)) {
			selectedNodeIds = new Set([nodeId]);
		}
		quickAddTarget = null;
		contextMenu = {
			kind: 'node',
			nodeId,
			x: e.clientX - rect.left,
			y: e.clientY - rect.top
		};
	}

	function openCanvasContextMenu(e: MouseEvent) {
		e.preventDefault();
		if (!canvasElement) return;
		const rect = canvasElement.getBoundingClientRect();
		quickAddTarget = null;
		contextMenu = {
			kind: 'canvas',
			graphX: (e.clientX - rect.left - panX) / zoom,
			graphY: (e.clientY - rect.top - panY) / zoom,
			x: e.clientX - rect.left,
			y: e.clientY - rect.top
		};
	}

	// Graph Lint (real-time structural & training validation)
	let showLintPopover = $state(false);
	const lintIssues = $derived.by(() => lintWorkflowGraph($state.snapshot(graph) as WorkflowGraph));
	const lintErrorCount = $derived(lintIssues.filter((i) => i.severity === 'error').length);
	const lintWarningCount = $derived(lintIssues.filter((i) => i.severity === 'warning').length);
	const lintIssuesByNodeId = $derived.by(() => {
		const map = new Map<string, GraphLintIssue[]>();
		for (const issue of lintIssues) {
			if (!issue.nodeId) continue;
			const list = map.get(issue.nodeId) ?? [];
			list.push(issue);
			map.set(issue.nodeId, list);
		}
		return map;
	});

	// Canvas Pan & Zoom
	let panX = $state(60);
	let panY = $state(60);
	let zoom = $state(0.9);
	let isPanning = $state(false);
	let startPanMouseX = 0;
	let startPanMouseY = 0;

	// Canvas DOM Element
	let canvasElement = $state<HTMLElement | null>(null);

	// Marquee / Box Selection
	let isBoxSelecting = $state(false);
	let boxStartGraphX = $state(0);
	let boxStartGraphY = $state(0);
	let boxCurrentGraphX = $state(0);
	let boxCurrentGraphY = $state(0);
	let boxSelectionInitialSet = new Set<string>();

	// Keyboard hand tool state (Spacebar pan)
	let isSpacePressed = $state(false);

	// Clipboard for JSON Copy / Cut / Paste / Duplicate
	let clipboardPayload = $state<GraphClipboardPayload | null>(null);
	let studioToast = $state<string | null>(null);
	let toastTimer: ReturnType<typeof setTimeout> | null = null;

	function showToast(message: string) {
		studioToast = message;
		if (toastTimer) clearTimeout(toastTimer);
		toastTimer = setTimeout(() => {
			studioToast = null;
		}, 3000);
	}

	// Node / Selection JSON Modal state
	let jsonModalOpen = $state(false);
	let jsonModalMode = $state<'selection' | 'paste'>('selection');
	let jsonModalText = $state('');
	let jsonModalError = $state<string | null>(null);

	// 1-Click Progression Presets Inspector state
	let presetExpanded = $state(false);
	let presetKind = $state<ProgressionPresetKind>('double');
	let presetIncrement = $state(2);
	let presetMaxLoad = $state<number>(0);
	let presetMinReps = $state(8);
	let presetMaxReps = $state(12);
	let presetFailSequence = $state('3x5+ -> 5x3+ -> 6x2+');
	let presetAmrapThreshold = $state(10);
	let presetReplaceDownstream = $state(true);

	$effect(() => {
		const node = selectedNodeId ? nodeById.get(selectedNodeId) : null;
		if (!node) return;
		presetExpanded = false;
		const repsStr = String(node.data?.reps ?? node.data?.reps_a ?? '');
		const match = repsStr.match(/(\d+)\s*[-–]\s*(\d+)/);
		if (match) {
			presetMinReps = Number(match[1]) || 8;
			presetMaxReps = Number(match[2]) || 12;
		} else {
			const single = parseInt(repsStr, 10);
			presetMinReps = Number.isFinite(single) && single > 0 ? single : 5;
			presetMaxReps = presetMinReps;
		}
		presetIncrement = Number(node.data?.increment) || Number(node.data?.progression?.increment) || 2;
		presetMaxLoad = Number(node.data?.max_load) || Number(node.data?.equipment_cap) || 0;
	});

	// Quick-Add (+) Popover & Edge Hover state
	type QuickAddTarget =
		| { mode: 'port'; sourceNodeId: string; sourceHandle: string; graphX: number; graphY: number }
		| { mode: 'edge'; edgeId: string; graphX: number; graphY: number }
		| { mode: 'canvas'; graphX: number; graphY: number };

	let quickAddTarget = $state<QuickAddTarget | null>(null);
	let quickAddSearch = $state('');
	let quickAddCategory = $state<'all' | 'structural' | 'flow' | 'progression'>('all');
	let quickAddIndex = $state(0);
	let quickAddInputEl = $state<HTMLInputElement | null>(null);
	let quickAddListEl = $state<HTMLDivElement | null>(null);
	let quickAddDragOffset = $state({ x: 0, y: 0 });
	let isDraggingQuickAdd = false;
	let quickAddDragStartX = 0;
	let quickAddDragStartY = 0;
	let quickAddDragOriginX = 0;
	let quickAddDragOriginY = 0;

	let hoveredEdgeId = $state<string | null>(null);
	let hoverClearTimer: ReturnType<typeof setTimeout> | null = null;

	function setHoveredEdge(edgeId: string) {
		if (hoverClearTimer) {
			clearTimeout(hoverClearTimer);
			hoverClearTimer = null;
		}
		hoveredEdgeId = edgeId;
	}

	function scheduleClearHoveredEdge(edgeId: string) {
		if (hoverClearTimer) clearTimeout(hoverClearTimer);
		hoverClearTimer = setTimeout(() => {
			if (hoveredEdgeId === edgeId) hoveredEdgeId = null;
		}, 120);
	}

	// Shortcuts Modal state
	let showShortcutsModal = $state(false);

	// Dragging nodes (supports moving multiple selected nodes or parent dayBlock with children)
	let draggingNodeId = $state<string | null>(null);
	let dragStartMouseX = 0;
	let dragStartMouseY = 0;
	let dragStartNodePositions = new Map<string, { x: number; y: number }>();
	let dragSnapshotBeforeMove: WorkflowGraph | null = null;

	// Edge connection in progress
	let connectingSourceNodeId = $state<string | null>(null);
	let connectingSourceHandle = $state<string | null>(null);
	let connectMouseX = $state(0);
	let connectMouseY = $state(0);
	let connectOriginClientX = 0;
	let connectOriginClientY = 0;

	function getNodeWidth(node: GraphNode): number {
		switch (node.type) {
			case 'dayBlock':
				return Number(node.data?.width) || 380;
			case 'start':
				return 200;
			default:
				return 320;
		}
	}

	function getNodeHeight(node: GraphNode): number {
		if (node.type === 'dayBlock') {
			return Number(node.data?.height) || 500;
		}
		const measured = measuredHeights[node.id];
		if (measured !== undefined && measured > 20) {
			return measured;
		}
		return getEstimatedNodeHeight(node);
	}

	function measureCanvasHeightsMap(): Map<string, number> {
		const map = new Map<string, number>();
		if (!canvasElement) return map;
		for (const el of canvasElement.querySelectorAll<HTMLElement>('[data-node-id]')) {
			const id = el.dataset.nodeId;
			if (id && el.offsetHeight > 0) {
				map.set(id, el.offsetHeight);
			}
		}
		for (const el of canvasElement.querySelectorAll<HTMLElement>('[data-day-header]')) {
			const id = el.dataset.dayHeader;
			if (id && el.offsetHeight > 0) {
				map.set(`${id}__header`, el.offsetHeight);
			}
		}
		return map;
	}

	function refreshMeasuredHeights() {
		const map = measureCanvasHeightsMap();
		if (map.size === 0) return;
		let changed = false;
		const next: Record<string, number> = { ...measuredHeights };
		for (const [k, v] of map.entries()) {
			if (next[k] !== v) {
				next[k] = v;
				changed = true;
			}
		}
		if (changed) {
			measuredHeights = next;
		}
	}

	function getNodeVisual(type: string): {
		stripe: string;
		icon: string;
		badgeBg: string;
		badgeText: string;
	} {
		switch (type) {
			case 'start':
				return { stripe: 'bg-primary', icon: 'play_arrow', badgeBg: 'bg-primary/15', badgeText: 'text-primary' };
			case 'dayBlock':
				return { stripe: 'bg-secondary', icon: 'calendar_today', badgeBg: 'bg-secondary/15', badgeText: 'text-secondary' };
			case 'exerciseBlock':
			case 'exercise':
				return { stripe: 'bg-primary', icon: 'fitness_center', badgeBg: 'bg-primary/10', badgeText: 'text-primary' };
			case 'superset':
				return { stripe: 'bg-primary-container', icon: 'sync_alt', badgeBg: 'bg-primary-container/20', badgeText: 'text-primary' };
			case 'dayEnd':
				return { stripe: 'bg-success', icon: 'flag', badgeBg: 'bg-success/15', badgeText: 'text-success' };
			case 'ifCondition':
			case 'switchCase':
				return { stripe: 'bg-warning', icon: 'call_split', badgeBg: 'bg-warning/15', badgeText: 'text-warning' };
			case 'ifFailed':
				return { stripe: 'bg-error', icon: 'warning', badgeBg: 'bg-error/15', badgeText: 'text-error' };
			case 'waveLoad':
				return { stripe: 'bg-tertiary', icon: 'ssid_chart', badgeBg: 'bg-tertiary/15', badgeText: 'text-tertiary' };
			case 'adjustWeight':
			case 'adjustTM':
				return { stripe: 'bg-success', icon: 'trending_up', badgeBg: 'bg-success/15', badgeText: 'text-success' };
			case 'changeStage':
				return { stripe: 'bg-secondary', icon: 'layers', badgeBg: 'bg-secondary/15', badgeText: 'text-secondary' };
			case 'warmupSets':
				return { stripe: 'bg-warning', icon: 'local_fire_department', badgeBg: 'bg-warning/15', badgeText: 'text-warning' };
			case 'deload':
				return { stripe: 'bg-tertiary', icon: 'battery_low', badgeBg: 'bg-tertiary/15', badgeText: 'text-tertiary' };
			case 'testMax':
				return { stripe: 'bg-error', icon: 'speed', badgeBg: 'bg-error/15', badgeText: 'text-error' };
			default:
				return { stripe: 'bg-outline', icon: 'widgets', badgeBg: 'bg-surface-container-highest', badgeText: 'text-on-surface-variant' };
		}
	}

	function getEdgeBranchLabel(handle?: string): string | undefined {
		const h = (handle || '').toLowerCase();
		if (h === 'true') return 'TRUE';
		if (h === 'false') return 'FALSE';
		if (h === 'success') return 'PASS';
		if (h === 'failed') return 'FAIL';
		return undefined;
	}

	function getSourcePortPosition(
		srcNode: GraphNode,
		handleName?: string | null
	): { x: number; y: number; side: 'bottom' | 'right' } {
		const w = getNodeWidth(srcNode);
		const h = getNodeHeight(srcNode);
		const handle = (handleName || 'output').toLowerCase();

		if (srcNode.type === 'dayBlock') {
			const headerH = measuredHeights[`${srcNode.id}__header`] ?? 112;
			return { x: srcNode.position.x + w / 2, y: srcNode.position.y + headerH, side: 'bottom' };
		}
		if (srcNode.type === 'ifFailed') {
			if (handle === 'failed' || handle === 'false' || handle === 'right') {
				return { x: srcNode.position.x + w, y: srcNode.position.y + h / 2, side: 'right' };
			}
			return { x: srcNode.position.x + w / 2, y: srcNode.position.y + h, side: 'bottom' };
		}
		if (srcNode.type === 'ifCondition') {
			return {
				x: srcNode.position.x + w,
				y: srcNode.position.y + (handle === 'true' || handle === 'success' ? 24 : 48),
				side: 'right'
			};
		}
		if (handle === 'failed' || handle === 'false' || handle === 'right') {
			return { x: srcNode.position.x + w, y: srcNode.position.y + h / 2, side: 'right' };
		}
		return { x: srcNode.position.x + w / 2, y: srcNode.position.y + h, side: 'bottom' };
	}

	function cubicMid(
		x1: number,
		y1: number,
		cx1: number,
		cy1: number,
		cx2: number,
		cy2: number,
		x2: number,
		y2: number
	): { midX: number; midY: number } {
		return {
			midX: 0.125 * x1 + 0.375 * cx1 + 0.375 * cx2 + 0.125 * x2,
			midY: 0.125 * y1 + 0.375 * cy1 + 0.375 * cy2 + 0.125 * y2
		};
	}

	function computeEdgeGeometry(
		srcNode: GraphNode,
		tgtNode: GraphNode,
		edge: GraphEdge
	): { d: string; midX: number; midY: number; label?: string; labelX?: number; labelY?: number } {
		const srcW = getNodeWidth(srcNode);
		const srcH = getNodeHeight(srcNode);
		const tgtW = getNodeWidth(tgtNode);
		const tgtH = getNodeHeight(tgtNode);

		const srcCenterX = srcNode.position.x + srcW / 2;
		const tgtCenterX = tgtNode.position.x + tgtW / 2;
		const branchLabel = getEdgeBranchLabel(edge.sourceHandle);
		const srcPort = getSourcePortPosition(srcNode, edge.sourceHandle);

		// 1. Edge originating from dayBlock container header to its first child
		if (srcNode.type === 'dayBlock') {
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;
			if (Math.abs(x1 - x2) < 8) {
				return { d: `M ${x1} ${y1} L ${x2} ${y2}`, midX: (x1 + x2) / 2, midY: (y1 + y2) / 2 };
			}
			const dy = Math.max(20, Math.abs(y2 - y1) / 2);
			return {
				d: `M ${x1} ${y1} C ${x1} ${y1 + dy}, ${x2} ${y2 - dy}, ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2
			};
		}

		// 2. Edge targeting dayBlock (e.g. from start or previous dayEnd)
		if (tgtNode.type === 'dayBlock') {
			// Upward cross-day edge (e.g. Day 1 dayEnd -> Day 2 header):
			// Route cleanly up through the vertical gutter between Day containers
			if (srcNode.position.y > tgtNode.position.y && tgtNode.position.x > srcNode.position.x) {
				const srcDay = srcNode.parentId ? nodeById.get(srcNode.parentId) || null : null;
				const srcDayRight = srcDay
					? srcDay.position.x + getNodeWidth(srcDay)
					: srcNode.position.x + srcW;
				const gutterX = Math.max(srcNode.position.x + srcW + 24, (srcDayRight + tgtNode.position.x) / 2);

				const x1 = srcNode.position.x + srcW;
				const y1 = srcNode.position.y + srcH / 2;
				const x2 = tgtNode.position.x;
				const y2 = tgtNode.position.y + 48;
				const r = 18;
				return {
					d: `M ${x1} ${y1} L ${gutterX - r} ${y1} Q ${gutterX} ${y1} ${gutterX} ${y1 - r} L ${gutterX} ${y2 + r} Q ${gutterX} ${y2} ${gutterX + r} ${y2} L ${x2} ${y2}`,
					midX: gutterX,
					midY: (y1 + y2) / 2
				};
			}

			// Downward flow (e.g. Start -> Day 1)
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;
			if (Math.abs(x1 - x2) < 8 && y2 > y1) {
				return { d: `M ${x1} ${y1} L ${x2} ${y2}`, midX: (x1 + x2) / 2, midY: (y1 + y2) / 2 };
			}
			const dy = Math.max(30, Math.abs(y2 - y1) / 2);
			return {
				d: `M ${x1} ${y1} C ${x1} ${y1 + dy}, ${x2} ${y2 - dy}, ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2
			};
		}

		// 3. Side branch to the right
		if (tgtCenterX > srcCenterX + 40) {
			const x1 = srcPort.x;
			const y1 = srcPort.y;

			// If target sits below our exit port, curve smoothly into its top input port
			if (tgtNode.position.y >= y1 + 12) {
				const x2 = tgtCenterX;
				const y2 = tgtNode.position.y;

				// Check if another node (e.g. a sibling on Track 1 row 1) sits horizontally across y1
				const hasBlockingSideNode = standardNodes.some(
					(n) =>
						n.id !== srcNode.id &&
						n.id !== tgtNode.id &&
						n.position.x < x2 + 20 &&
						n.position.x + getNodeWidth(n) > x1 &&
						n.position.y - 10 <= y1 &&
						n.position.y + getNodeHeight(n) + 10 >= y1
				);

				if (hasBlockingSideNode) {
					// Drop down inside the 50px vertical corridor between columns until clearing the blocker
					const corridorX = srcNode.position.x + srcW + 25;
					const approachY = Math.max(y1 + 24, y2 - 18);
					return {
						d: `M ${x1} ${y1} L ${corridorX - 10} ${y1} Q ${corridorX} ${y1} ${corridorX} ${y1 + 10} L ${corridorX} ${approachY - 10} Q ${corridorX} ${approachY} ${corridorX + 12} ${approachY} C ${x2 - 30} ${approachY}, ${x2} ${y2 - 24}, ${x2} ${y2}`,
						midX: corridorX,
						midY: (y1 + approachY) / 2,
						label: branchLabel,
						labelX: corridorX,
						labelY: (y1 + approachY) / 2
					};
				}

				const ctrlX = Math.max(x1 + 40, x2);
				const mid = cubicMid(x1, y1, ctrlX, y1, x2, y2 - 36, x2, y2);
				return {
					d: `M ${x1} ${y1} C ${ctrlX} ${y1}, ${x2} ${y2 - 36}, ${x2} ${y2}`,
					...mid,
					label: branchLabel,
					labelX: x1 + (x2 - x1) * 0.45,
					labelY: y1
				};
			}

			// If target is on the same horizontal row, enter its left middle edge
			const x2 = tgtNode.position.x;
			const y2 = tgtNode.position.y + tgtH / 2;
			const dx = Math.max(24, Math.abs(x2 - x1) / 2);
			return {
				d: `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2,
				label: branchLabel,
				labelX: (x1 + x2) / 2,
				labelY: (y1 + y2) / 2
			};
		}

		// 3b. Right-edge handle targeting a node directly below (e.g. ifCondition false -> Track 0 child)
		if (srcPort.side === 'right' && tgtNode.position.y >= srcNode.position.y + srcH - 12) {
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;
			const outX = x1 + 28;
			const curveMidY = y1 + (y2 - y1) * 0.45;
			const mid = cubicMid(x1, y1, outX, y1, outX, curveMidY, x2, y2 - 26);
			return {
				d: `M ${x1} ${y1} C ${outX} ${y1}, ${outX} ${curveMidY}, ${x2} ${y2 - 26} L ${x2} ${y2}`,
				...mid,
				label: branchLabel,
				labelX: outX,
				labelY: (y1 + curveMidY) / 2
			};
		}

		// 4. Converging branch back to the left (e.g. Track 1 -> Track 0 merge)
		if (tgtCenterX < srcCenterX - 40) {
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;

			// Check if another node occupies Track 1 vertically between srcNode and tgtNode
			const hasBlockingSibling = standardNodes.some(
				(n) =>
					n.id !== srcNode.id &&
					n.id !== tgtNode.id &&
					Math.abs(n.position.x - srcNode.position.x) < srcW * 0.6 &&
					n.position.y >= y1 - 10 &&
					n.position.y < y2
			);

			if (hasBlockingSibling) {
				// Route cleanly along the vertical gutter between Track 0 and Track 1 so wire is never occluded
				const gutterX = srcNode.position.x - 24;
				const dropY = y1 + 16;
				const arriveY = Math.max(dropY + 20, y2 - 20);
				return {
					d: `M ${x1} ${y1} L ${x1} ${dropY} Q ${x1} ${dropY + 12} ${gutterX + 12} ${dropY + 12} L ${gutterX + 12} ${dropY + 12} Q ${gutterX} ${dropY + 12} ${gutterX} ${dropY + 24} L ${gutterX} ${arriveY - 12} Q ${gutterX} ${arriveY} ${gutterX - 12} ${arriveY} C ${x2 + 40} ${arriveY}, ${x2} ${y2 - 20}, ${x2} ${y2}`,
					midX: gutterX,
					midY: (dropY + arriveY) / 2
				};
			}

			const dy = Math.max(30, Math.abs(y2 - y1) / 2);
			return {
				d: `M ${x1} ${y1} C ${x1} ${y1 + dy}, ${x2} ${y2 - dy}, ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2
			};
		}

		// 5. Vertical flow within the same column: Target is below source and aligned
		const isSameColumn = Math.abs(srcCenterX - tgtCenterX) < 15;
		if (isSameColumn && tgtNode.position.y > srcNode.position.y) {
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;
			return {
				d: `M ${x1} ${y1} L ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2,
				label: branchLabel,
				labelX: x1,
				labelY: (y1 + y2) / 2
			};
		}

		// 6. General downstream curve
		if (tgtNode.position.y >= srcNode.position.y + srcH) {
			const x1 = srcPort.x;
			const y1 = srcPort.y;
			const x2 = tgtCenterX;
			const y2 = tgtNode.position.y;
			const dy = Math.max(30, Math.abs(y2 - y1) / 2);
			return {
				d: `M ${x1} ${y1} C ${x1} ${y1 + dy}, ${x2} ${y2 - dy}, ${x2} ${y2}`,
				midX: (x1 + x2) / 2,
				midY: (y1 + y2) / 2,
				label: branchLabel,
				labelX: (x1 + x2) / 2,
				labelY: (y1 + y2) / 2
			};
		}

		// 7. Upward / loopback fallback
		const x1 = srcNode.position.x + srcW;
		const y1 = srcNode.position.y + srcH / 2;
		const x2 = tgtNode.position.x;
		const y2 = tgtNode.position.y + tgtH / 2;
		const dx = Math.max(50, Math.abs(x2 - x1) / 2);
		return {
			d: `M ${x1} ${y1} C ${x1 + dx} ${y1}, ${x2 - dx} ${y2}, ${x2} ${y2}`,
			midX: (x1 + x2) / 2,
			midY: (y1 + y2) / 2
		};
	}

	const renderedEdges = $derived.by(() => {
		const map = nodeById;
		const dayKeyToDay = new Map<string, GraphNode>();
		for (const d of dayBlockNodes) {
			dayKeyToDay.set(d.id, d);
			if (d.data?.day_id) dayKeyToDay.set(String(d.data.day_id), d);
		}
		const items: Array<{
			id: string;
			d: string;
			midX: number;
			midY: number;
			strokeColor: string;
			markerId: string;
			isFailedBranch: boolean;
			label?: string;
			labelX?: number;
			labelY?: number;
		}> = [];
		for (const edge of graph.edges) {
			let srcNode = map.get(edge.source);
			let tgtNode = map.get(edge.target);
			if (!srcNode || !tgtNode) continue;

			const srcCollapsed = collapsedChildIds.has(srcNode.id);
			const tgtCollapsed = collapsedChildIds.has(tgtNode.id);
			if (srcCollapsed && tgtCollapsed) continue;
			if (srcNode.type === 'dayBlock' && collapsedDayIds.has(srcNode.id) && tgtCollapsed) continue;
			if (srcCollapsed) {
				const parentDay = srcNode.parentId ? dayKeyToDay.get(srcNode.parentId) : undefined;
				if (!parentDay) continue;
				srcNode = parentDay;
			}
			if (tgtCollapsed) {
				const parentDay = tgtNode.parentId ? dayKeyToDay.get(tgtNode.parentId) : undefined;
				if (!parentDay || parentDay.id === srcNode.id) continue;
				tgtNode = parentDay;
			}

			const geom = computeEdgeGeometry(srcNode, tgtNode, edge);
			const handle = (edge.sourceHandle || '').toLowerCase();
			const isFailedBranch = handle === 'failed' || handle === 'false';
			const isSuccessBranch = handle === 'success' || handle === 'true';
			items.push({
				id: edge.id,
				d: geom.d,
				midX: geom.midX,
				midY: geom.midY,
				isFailedBranch,
				strokeColor: isFailedBranch ? 'var(--color-error)' : isSuccessBranch ? 'var(--color-success)' : 'var(--color-secondary)',
				markerId: isFailedBranch
					? 'url(#edge-arrow-failed)'
					: isSuccessBranch
						? 'url(#edge-arrow-success)'
						: 'url(#edge-arrow)',
				label: geom.label,
				labelX: geom.labelX,
				labelY: geom.labelY
			});
		}
		return items;
	});

	function fitView(padding = 60) {
		if (graph.nodes.length === 0) return;

		let minX = Infinity;
		let minY = Infinity;
		let maxX = -Infinity;
		let maxY = -Infinity;

		for (const n of graph.nodes) {
			const w = getNodeWidth(n);
			const h = getNodeHeight(n);
			minX = Math.min(minX, n.position.x);
			minY = Math.min(minY, n.position.y);
			maxX = Math.max(maxX, n.position.x + w);
			maxY = Math.max(maxY, n.position.y + h);
		}

		const canvasWidth = canvasElement ? canvasElement.clientWidth : 1200;
		const canvasHeight = canvasElement ? canvasElement.clientHeight : 800;

		const graphWidth = maxX - minX;
		const graphHeight = maxY - minY;

		const scaleX = (canvasWidth - padding * 2) / Math.max(graphWidth, 100);
		const scaleY = (canvasHeight - padding * 2) / Math.max(graphHeight, 100);
		const targetZoom = Math.max(0.35, Math.min(1.0, Math.min(scaleX, scaleY)));

		zoom = Math.round(targetZoom * 100) / 100;
		panX = Math.round((canvasWidth - graphWidth * zoom) / 2 - minX * zoom);

		// Keep top of tall multi-day workflows visible instead of pushing headers off-screen
		const scaledHeight = graphHeight * zoom;
		if (scaledHeight > canvasHeight - padding * 2) {
			panY = Math.round(padding - minY * zoom);
		} else {
			panY = Math.round((canvasHeight - scaledHeight) / 2 - minY * zoom);
		}
	}

	function zoomAtCenter(targetZoom: number) {
		const newZoom = Math.max(0.25, Math.min(2.5, Math.round(targetZoom * 100) / 100));
		if (!canvasElement) {
			zoom = newZoom;
			return;
		}
		const rect = canvasElement.getBoundingClientRect();
		const cx = rect.width / 2;
		const cy = rect.height / 2;

		const graphX = (cx - panX) / zoom;
		const graphY = (cy - panY) / zoom;

		zoom = newZoom;
		panX = Math.round(cx - graphX * zoom);
		panY = Math.round(cy - graphY * zoom);
	}

	function zoomInKeyboard() {
		zoomAtCenter(zoom + 0.15);
	}

	function zoomOutKeyboard() {
		zoomAtCenter(zoom - 0.15);
	}

	function handleAutoLayout() {
		layoutFullGraph();
	}

	function focusNodeOnCanvas(nodeId: string) {
		const node = nodeById.get(nodeId);
		if (!node || !canvasElement) return;
		const w = getNodeWidth(node);
		const h = getNodeHeight(node);
		const targetZoom = node.type === 'dayBlock' ? Math.max(0.55, Math.min(0.9, zoom)) : Math.max(0.75, zoom);
		zoom = targetZoom;
		panX = Math.round(canvasElement.clientWidth / 2 - (node.position.x + w / 2) * zoom);
		panY = Math.round(
			node.type === 'dayBlock'
				? 32 - node.position.y * zoom
				: canvasElement.clientHeight / 2 - (node.position.y + h / 2) * zoom
		);
		selectedNodeIds = new Set([node.id]);
		showLintPopover = false;
	}

	function layoutFullGraph() {
		recordHistory('Auto Layout');
		const nodeHeights = measureCanvasHeightsMap();
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const newGraph = autoLayoutGraph(snapshot, { nodeHeights });

		graph = clonePlain(newGraph);
		selectedNodeIds = new Set();
		saveMessage = 'Layout organized!';
		setTimeout(() => (saveMessage = null), 3000);

		requestAnimationFrame(() => {
			refreshMeasuredHeights();
			fitView();
		});
		try {
			customSnippets = loadCustomSnippets(localStorage.getItem(CUSTOM_SNIPPETS_STORAGE_KEY));
		} catch {
			customSnippets = [];
		}
	}

	function handleWheel(e: WheelEvent) {
		contextMenu = null;
		const rawTarget = e.target as Node | null;
		const targetEl = rawTarget instanceof Element ? rawTarget : rawTarget?.parentElement ?? null;
		if (targetEl?.closest('.quick-add-popover')) {
			return;
		}
		e.preventDefault();
		if (quickAddTarget || jsonModalOpen || showShortcutsModal || demoModalState.open) {
			return;
		}
		if (!canvasElement) return;

		const rect = canvasElement.getBoundingClientRect();
		const mouseX = e.clientX - rect.left;
		const mouseY = e.clientY - rect.top;

		// Mouse wheel zoom centered on cursor if ctrlKey, metaKey, or standard vertical wheel
		const isZoom = e.ctrlKey || e.metaKey || (!isSpacePressed && Math.abs(e.deltaY) > 30);
		if (isZoom) {
			const graphX = (mouseX - panX) / zoom;
			const graphY = (mouseY - panY) / zoom;

			const zoomFactor = e.deltaY < 0 ? 1.1 : 0.9;
			const newZoom = Math.min(2.5, Math.max(0.25, Math.round(zoom * zoomFactor * 100) / 100));

			zoom = newZoom;
			panX = Math.round(mouseX - graphX * zoom);
			panY = Math.round(mouseY - graphY * zoom);
		} else {
			panX -= e.deltaX;
			panY -= e.deltaY;
		}
	}

	async function copySelectedNodes(customSelection?: Set<string>, silent = false): Promise<boolean> {
		const targetIds = customSelection ?? selectedNodeIds;
		if (targetIds.size === 0) return false;
		const snapshotGraph = $state.snapshot(graph) as WorkflowGraph;
		const { payload, json, nodeCount, edgeCount } = serializeSelectionToClipboard(snapshotGraph, targetIds);
		if (nodeCount === 0) {
			if (!silent) showToast('Start node cannot be copied');
			return false;
		}
		clipboardPayload = clonePlain(payload);
		try {
			if (navigator?.clipboard?.writeText) {
				await navigator.clipboard.writeText(json);
			}
		} catch {
			// Memory fallback clipboardPayload is already populated
		}
		if (!silent) {
			showToast(
				`Copied ${nodeCount} node${nodeCount > 1 ? 's' : ''}${edgeCount > 0 ? ` & ${edgeCount} edge${edgeCount > 1 ? 's' : ''}` : ''}`
			);
		}
		return true;
	}

	async function cutSelectedNodes() {
		if (selectedNodeIds.size === 0) return;
		const ok = await copySelectedNodes(undefined, true);
		if (!ok) return;
		const snapshotGraph = $state.snapshot(graph) as WorkflowGraph;
		const { payload } = serializeSelectionToClipboard(snapshotGraph, selectedNodeIds);
		const cutIds = new Set(payload.nodes.map((n) => n.id));
		if (cutIds.size === 0) return;
		recordHistory(`Cut ${cutIds.size} node${cutIds.size > 1 ? 's' : ''}`);
		graph.nodes = graph.nodes.filter((n) => !cutIds.has(n.id));
		graph.edges = graph.edges.filter((e) => !cutIds.has(e.source) && !cutIds.has(e.target));
		selectedNodeIds = new Set();
		showToast(`Cut ${cutIds.size} node${cutIds.size > 1 ? 's' : ''} to clipboard`);
	}

	function insertClipboardPayload(payload: GraphClipboardPayload, offset = { x: 48, y: 48 }) {
		const snapshotGraph = $state.snapshot(graph) as WorkflowGraph;
		const { nodes: newNodes, edges: newEdges, newIds } = instantiateClipboardPayload(payload, snapshotGraph, {
			offset
		});
		if (newNodes.length === 0) return;
		recordHistory(`Paste ${newNodes.length} node${newNodes.length > 1 ? 's' : ''}`);
		graph.nodes = [...graph.nodes, ...clonePlain(newNodes)];
		graph.edges = [...graph.edges, ...clonePlain(newEdges)];
		selectedNodeIds = newIds;
		requestAnimationFrame(() => refreshMeasuredHeights());
		showToast(`Pasted ${newNodes.length} node${newNodes.length > 1 ? 's' : ''}`);
	}

	async function pasteNodes() {
		let payload: GraphClipboardPayload | null = null;
		try {
			if (navigator?.clipboard?.readText) {
				const text = await navigator.clipboard.readText();
				payload = parseClipboardPayload(text);
			}
		} catch {
			// Ignore browser clipboard permission errors; fallback to memory payload
		}
		if (!payload) {
			payload = clipboardPayload ? ($state.snapshot(clipboardPayload) as GraphClipboardPayload) : null;
		}
		if (!payload) {
			showToast('Nothing valid to paste');
			return;
		}
		insertClipboardPayload(payload);
	}

	function handleWindowPaste(e: ClipboardEvent) {
		const target = e.target as HTMLElement | null;
		const isInput = target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT');
		if (isInput || jsonModalOpen) return;

		const text = e.clipboardData?.getData('text/plain');
		const parsed = text ? parseClipboardPayload(text) : null;
		if (parsed) {
			e.preventDefault();
			clipboardPayload = clonePlain(parsed);
			insertClipboardPayload(parsed);
			return;
		}
		if (clipboardPayload) {
			e.preventDefault();
			insertClipboardPayload($state.snapshot(clipboardPayload) as GraphClipboardPayload);
		}
	}

	function duplicateSelectedNodes() {
		if (selectedNodeIds.size === 0) return;
		const snapshotGraph = $state.snapshot(graph) as WorkflowGraph;
		const { payload, nodeCount } = serializeSelectionToClipboard(snapshotGraph, selectedNodeIds);
		if (nodeCount === 0) {
			showToast('Start node cannot be duplicated');
			return;
		}
		clipboardPayload = clonePlain(payload);
		insertClipboardPayload(payload, { x: 40, y: 40 });
	}

	function openJsonModal(mode: 'selection' | 'paste') {
		jsonModalMode = mode;
		jsonModalError = null;
		if (mode === 'selection' && selectedNodeIds.size > 0) {
			const snapshotGraph = $state.snapshot(graph) as WorkflowGraph;
			const { json } = serializeSelectionToClipboard(snapshotGraph, selectedNodeIds);
			jsonModalText = json;
		} else if (clipboardPayload) {
			jsonModalText = JSON.stringify($state.snapshot(clipboardPayload), null, 2);
		} else {
			jsonModalText = '';
		}
		jsonModalOpen = true;
	}

	function applyJsonModalPaste() {
		jsonModalError = null;
		const parsed = parseClipboardPayload(jsonModalText);
		if (!parsed || parsed.nodes.length === 0) {
			jsonModalError = 'Invalid node JSON. Expected a RepEngine clipboard bundle, node array, or single { type, data } node.';
			return;
		}
		clipboardPayload = clonePlain(parsed);
		insertClipboardPayload(parsed, { x: 48, y: 48 });
		jsonModalOpen = false;
	}

	function applyJsonModalUpdateSelected() {
		jsonModalError = null;
		if (!selectedNode) return;
		const parsed = parseClipboardPayload(jsonModalText);
		if (!parsed || parsed.nodes.length !== 1) {
			jsonModalError = 'In-place update expects JSON containing exactly 1 node.';
			return;
		}
		const incoming = parsed.nodes[0];
		if (selectedNode.type === 'start' && incoming.type !== 'start') {
			jsonModalError = 'Cannot change start node type.';
			return;
		}
		recordHistory('Update node from JSON');
		selectedNode.type = incoming.type;
		selectedNode.data = clonePlain(incoming.data ?? {});
		requestAnimationFrame(() => refreshMeasuredHeights());
		jsonModalOpen = false;
		showToast('Updated node from JSON');
	}

	function applyPresetToSelectedNode() {
		if (!selectedNode) return;
		recordHistory(`Apply ${presetKind.toUpperCase()} preset`);
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const config: ProgressionPresetConfig = {
			kind: presetKind,
			increment: Number(presetIncrement) || 2,
			maxLoad: Number(presetMaxLoad) > 0 ? Number(presetMaxLoad) : null,
			minReps: Number(presetMinReps) || 5,
			maxReps: Number(presetMaxReps) || Number(presetMinReps) || 12,
			failSequence: presetFailSequence.trim() || '3x5+ -> 5x3+ -> 6x2+',
			amrapThreshold: Number(presetAmrapThreshold) || 10
		};
		const { graph: nextGraph, createdNodeIds } = applyProgressionPresetToGraph(
			snapshot,
			selectedNode.id,
			config,
			{ replaceDownstream: presetReplaceDownstream }
		);
		graph = clonePlain(autoLayoutGraph(nextGraph));
		selectedNodeIds = new Set([selectedNode.id]);
		requestAnimationFrame(() => refreshMeasuredHeights());
		presetExpanded = false;
		showToast(`Applied ${presetKind.toUpperCase()} progression (+${createdNodeIds.length} nodes)`);
	}

	const quickAddItems = $derived.by(() => {
		const q = quickAddSearch.trim().toLowerCase();
		const targetMode = quickAddTarget?.mode;
		return NODE_CATALOG.filter((item) => {
			if (targetMode === 'edge' && item.type === 'dayBlock') return false;
			if (quickAddCategory !== 'all' && item.category !== quickAddCategory) return false;
			if (!q) return true;
			return (
				item.label.toLowerCase().includes(q) ||
				item.description.toLowerCase().includes(q) ||
				item.type.toLowerCase().includes(q) ||
				item.category.toLowerCase().includes(q)
			);
		});
	});

	function scrollQuickAddOptionIntoView(idx: number) {
		requestAnimationFrame(() => {
			const el = quickAddListEl?.querySelector<HTMLElement>(`[data-qa-index="${idx}"]`);
			el?.scrollIntoView({ block: 'nearest' });
		});
	}

	function startQuickAddDrag(e: MouseEvent) {
		if ((e.target as HTMLElement).closest('button, input')) return;
		e.stopPropagation();
		e.preventDefault();
		isDraggingQuickAdd = true;
		quickAddDragStartX = e.clientX;
		quickAddDragStartY = e.clientY;
		quickAddDragOriginX = quickAddDragOffset.x;
		quickAddDragOriginY = quickAddDragOffset.y;

		const onMove = (moveEvent: MouseEvent) => {
			if (!isDraggingQuickAdd) return;
			quickAddDragOffset = {
				x: quickAddDragOriginX + (moveEvent.clientX - quickAddDragStartX),
				y: quickAddDragOriginY + (moveEvent.clientY - quickAddDragStartY)
			};
		};
		const onUp = () => {
			isDraggingQuickAdd = false;
			window.removeEventListener('mousemove', onMove);
			window.removeEventListener('mouseup', onUp);
		};
		window.addEventListener('mousemove', onMove);
		window.addEventListener('mouseup', onUp);
	}

	function openQuickAdd(target: QuickAddTarget) {
		quickAddTarget = target;
		quickAddSearch = '';
		quickAddCategory = 'all';
		quickAddIndex = 0;
		quickAddDragOffset = { x: 0, y: 0 };
		requestAnimationFrame(() => quickAddInputEl?.focus());
	}

	function confirmQuickAdd(meta: (typeof NODE_CATALOG)[0]) {
		const target = quickAddTarget;
		if (!target) return;

		recordHistory(`Add ${meta.label}`);
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const newId = `node_${meta.type}_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
		const data = clonePlain(meta.defaultData);

		if (meta.type === 'dayBlock') {
			const dayCount = snapshot.nodes.filter((n) => n.type === 'dayBlock').length;
			data.day_id = `day_${dayCount + 1}`;
			data.name = `Day ${dayCount + 1}`;
			data.width = 380;
			data.height = 480;
		}

		const newNode: GraphNode = {
			id: newId,
			type: meta.type,
			position: {
				x: Math.round((target.graphX - (meta.type === 'dayBlock' ? 190 : 160)) / 10) * 10,
				y: Math.round((target.graphY + 12) / 10) * 10
			},
			data
		};

		if (target.mode === 'port') {
			const srcNode = snapshot.nodes.find((n) => n.id === target.sourceNodeId);
			if (srcNode) {
				if (srcNode.type === 'dayBlock' && meta.type !== 'dayBlock') {
					newNode.parentId = srcNode.id;
				} else if (srcNode.parentId && meta.type !== 'dayBlock') {
					newNode.parentId = srcNode.parentId;
				}
				snapshot.nodes.push(newNode);
				snapshot.edges.push({
					id: `edge_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
					source: srcNode.id,
					target: newId,
					sourceHandle: target.sourceHandle || 'output',
					targetHandle: 'input'
				});
				if (newNode.parentId) {
					graph = clonePlain(autoLayoutGraph(snapshot));
				} else {
					graph = clonePlain(snapshot);
				}
			}
		} else if (target.mode === 'edge') {
			const oldEdge = snapshot.edges.find((e) => e.id === target.edgeId);
			if (oldEdge) {
				const srcNode = snapshot.nodes.find((n) => n.id === oldEdge.source);
				const tgtNode = snapshot.nodes.find((n) => n.id === oldEdge.target);
				if (meta.type !== 'dayBlock') {
					newNode.parentId = tgtNode?.parentId ?? (srcNode?.type === 'dayBlock' ? srcNode.id : srcNode?.parentId);
				}
				const defaultOutHandle =
					newNode.type === 'ifCondition' ? 'true' : newNode.type === 'ifFailed' ? 'success' : 'output';
				snapshot.nodes.push(newNode);
				snapshot.edges = [
					...snapshot.edges.filter((e) => e.id !== oldEdge.id),
					{
						id: `edge_${Date.now()}_a`,
						source: oldEdge.source,
						target: newId,
						sourceHandle: oldEdge.sourceHandle || 'output',
						targetHandle: 'input'
					},
					{
						id: `edge_${Date.now()}_b`,
						source: newId,
						target: oldEdge.target,
						sourceHandle: defaultOutHandle,
						targetHandle: oldEdge.targetHandle || 'input'
					}
				];
				graph = clonePlain(autoLayoutGraph(snapshot));
			}
		} else {
			snapshot.nodes.push(newNode);
			graph = clonePlain(snapshot);
		}

		selectedNodeIds = new Set([newId]);
		quickAddTarget = null;
		requestAnimationFrame(() => refreshMeasuredHeights());
	}

	function deleteSelectedNodes() {
		if (selectedNodeIds.size === 0) return;
		const toDelete = new Set<string>();
		for (const id of selectedNodeIds) {
			const n = nodeById.get(id);
			if (!n || n.type === 'start') continue;
			toDelete.add(id);
			if (n.type === 'dayBlock') {
				for (const child of graph.nodes) {
					if (child.parentId === n.id || child.parentId === n.data?.day_id) {
						toDelete.add(child.id);
					}
				}
			}
		}
		if (toDelete.size === 0) return;
		recordHistory(`Delete ${toDelete.size} node${toDelete.size > 1 ? 's' : ''}`);
		graph.nodes = graph.nodes.filter((n) => !toDelete.has(n.id));
		graph.edges = graph.edges.filter((e) => !toDelete.has(e.source) && !toDelete.has(e.target));
		selectedNodeIds = new Set();
	}

	function handleKeyDown(e: KeyboardEvent) {
		const target = e.target as HTMLElement;
		const isInput = target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT');

		// Spacebar for hand tool pan
		if (e.code === 'Space' && !isInput) {
			isSpacePressed = true;
		}

		if (isInput) return;

		const isCmd = e.ctrlKey || e.metaKey;

		// Zoom shortcuts
		if (isCmd && (e.key === '=' || e.key === '+')) {
			e.preventDefault();
			zoomInKeyboard();
			return;
		}
		if (isCmd && (e.key === '-' || e.key === '_')) {
			e.preventDefault();
			zoomOutKeyboard();
			return;
		}
		if (isCmd && e.key === '0') {
			e.preventDefault();
			fitView();
			return;
		}
		if (isCmd && e.key === '1') {
			e.preventDefault();
			zoomAtCenter(1.0);
			return;
		}
		if (e.key === '+' || e.key === '=') {
			e.preventDefault();
			zoomInKeyboard();
			return;
		}
		if (e.key === '-' || e.key === '_') {
			e.preventDefault();
			zoomOutKeyboard();
			return;
		}

		// Action shortcuts
		if (isCmd && (e.key === 'z' || e.key === 'Z')) {
			e.preventDefault();
			if (e.shiftKey) {
				performRedo();
			} else {
				performUndo();
			}
			return;
		}
		if (isCmd && (e.key === 'y' || e.key === 'Y')) {
			e.preventDefault();
			performRedo();
			return;
		}
		if (isCmd && (e.key === 's' || e.key === 'S')) {
			e.preventDefault();
			saveGraph();
			return;
		}
		if (isCmd && (e.key === 'a' || e.key === 'A')) {
			e.preventDefault();
			selectedNodeIds = new Set(graph.nodes.map((n) => n.id));
			return;
		}
		if (isCmd && (e.key === 'd' || e.key === 'D')) {
			e.preventDefault();
			duplicateSelectedNodes();
			return;
		}
		if (isCmd && (e.key === 'c' || e.key === 'C')) {
			e.preventDefault();
			copySelectedNodes();
			return;
		}
		if (isCmd && (e.key === 'x' || e.key === 'X')) {
			e.preventDefault();
			cutSelectedNodes();
			return;
		}
		if ((e.key === 'Tab' || (e.key === '/' && !e.shiftKey)) && !isCmd && selectedNode && selectedNode.type !== 'dayEnd') {
			e.preventDefault();
			const defaultHandle =
				selectedNode.type === 'ifCondition' ? 'true' : selectedNode.type === 'ifFailed' ? 'success' : 'output';
			const port = getSourcePortPosition(selectedNode, defaultHandle);
			openQuickAdd({
				mode: 'port',
				sourceNodeId: selectedNode.id,
				sourceHandle: defaultHandle,
				graphX: port.x,
				graphY: port.y + 8
			});
			return;
		}
		if (e.altKey && e.key === 'ArrowUp' && selectedNodeId) {
			e.preventDefault();
			reorderNodeInDay(selectedNodeId, 'up');
			return;
		}
		if (e.altKey && e.key === 'ArrowDown' && selectedNodeId) {
			e.preventDefault();
			reorderNodeInDay(selectedNodeId, 'down');
			return;
		}
		if ((e.key === 'm' || e.key === 'M') && !isCmd && !e.altKey) {
			e.preventDefault();
			showMinimap = !showMinimap;
			return;
		}
		if (e.shiftKey && (e.key === 'L' || e.key === 'l')) {
			e.preventDefault();
			handleAutoLayout();
			return;
		}
		if (e.key === '?' || (e.shiftKey && e.key === '/')) {
			e.preventDefault();
			showShortcutsModal = !showShortcutsModal;
			return;
		}
		if (e.key === 'Delete' || e.key === 'Backspace') {
			e.preventDefault();
			deleteSelectedNodes();
			return;
		}
		if (e.key === 'Escape') {
			e.preventDefault();
			if (contextMenu) {
				contextMenu = null;
				return;
			}
			if (quickAddTarget) {
				quickAddTarget = null;
				return;
			}
			if (jsonModalOpen) {
				jsonModalOpen = false;
				return;
			}
			selectedNodeIds = new Set();
			showShortcutsModal = false;
			connectingSourceNodeId = null;
			connectingSourceHandle = null;
			return;
		}
	}

	function handleKeyUp(e: KeyboardEvent) {
		if (e.code === 'Space') {
			isSpacePressed = false;
		}
	}

	onMount(() => {
		// Detect if graph is in legacy flat single-line layout and auto-organize
		const snapshot = $state.snapshot(graph) as WorkflowGraph;
		const needsAutoLayout =
			snapshot.nodes.length > 3 &&
			(snapshot.nodes.some((n) => (n.type === 'exerciseBlock' || n.type === 'superset') && !n.parentId) ||
				snapshot.nodes
					.filter((n) => n.type !== 'start')
					.every((n, _, arr) => Math.abs(n.position.y - arr[0].position.y) < 40));

		if (needsAutoLayout) {
			graph = clonePlain(autoLayoutGraph(snapshot));
		}

		requestAnimationFrame(() => {
			refreshMeasuredHeights();
			fitView();
		});
		try {
			customSnippets = loadCustomSnippets(localStorage.getItem(CUSTOM_SNIPPETS_STORAGE_KEY));
		} catch {
			customSnippets = [];
		}
		const handleBeforeUnload = (e: BeforeUnloadEvent) => {
			if (!isDirty) return;
			e.preventDefault();
			e.returnValue = '';
		};
		window.addEventListener('keydown', handleKeyDown);
		window.addEventListener('keyup', handleKeyUp);
		window.addEventListener('paste', handleWindowPaste);
		window.addEventListener('beforeunload', handleBeforeUnload);
		return () => {
			window.removeEventListener('keydown', handleKeyDown);
			window.removeEventListener('keyup', handleKeyUp);
			window.removeEventListener('paste', handleWindowPaste);
			window.removeEventListener('beforeunload', handleBeforeUnload);
		};
	});

	function handleCanvasMouseDown(e: MouseEvent) {
		const target = e.target as HTMLElement;
		if (target.closest('.quick-add-popover') || target.closest('.studio-context-menu')) return;
		contextMenu = null;
		if (quickAddTarget) {
			quickAddTarget = null;
		}
		if (target.closest('input') || target.closest('button') || target.closest('select')) return;

		if (connectingSourceNodeId) {
			connectingSourceNodeId = null;
			connectingSourceHandle = null;
			return;
		}

		// Middle-click or spacebar drag -> Panning
		if (e.button === 1 || isSpacePressed) {
			isPanning = true;
			startPanMouseX = e.clientX - panX;
			startPanMouseY = e.clientY - panY;
			return;
		}

		// Left click on empty canvas (not on node card or day header) -> Marquee box selection
		if (!target.closest('.node-card') && !target.closest('.day-header')) {
			if (!canvasElement) return;
			const rect = canvasElement.getBoundingClientRect();
			const graphX = (e.clientX - rect.left - panX) / zoom;
			const graphY = (e.clientY - rect.top - panY) / zoom;

			isBoxSelecting = true;
			boxStartGraphX = graphX;
			boxStartGraphY = graphY;
			boxCurrentGraphX = graphX;
			boxCurrentGraphY = graphY;
			boxSelectionInitialSet = e.shiftKey ? new Set(selectedNodeIds) : new Set();

			if (!e.shiftKey) {
				selectedNodeIds = new Set();
			}
		}
	}

	let pendingMoveClientX = 0;
	let pendingMoveClientY = 0;
	let moveRafId: number | null = null;
	let lastDragDx = NaN;
	let lastDragDy = NaN;

	function flushMouseMove() {
		moveRafId = null;
		const clientX = pendingMoveClientX;
		const clientY = pendingMoveClientY;

		if (isPanning) {
			panX = clientX - startPanMouseX;
			panY = clientY - startPanMouseY;
		} else if (isBoxSelecting) {
			if (!canvasElement) return;
			const rect = canvasElement.getBoundingClientRect();
			boxCurrentGraphX = (clientX - rect.left - panX) / zoom;
			boxCurrentGraphY = (clientY - rect.top - panY) / zoom;

			const minX = Math.min(boxStartGraphX, boxCurrentGraphX);
			const maxX = Math.max(boxStartGraphX, boxCurrentGraphX);
			const minY = Math.min(boxStartGraphY, boxCurrentGraphY);
			const maxY = Math.max(boxStartGraphY, boxCurrentGraphY);

			const newSet = new Set(boxSelectionInitialSet);
			for (const node of graph.nodes) {
				const w = getNodeWidth(node);
				const h = getNodeHeight(node);
				const nodeRight = node.position.x + w;
				const nodeBottom = node.position.y + h;

				if (node.position.x < maxX && nodeRight > minX && node.position.y < maxY && nodeBottom > minY) {
					newSet.add(node.id);
				}
			}

			// Avoid reactive Set churn when hovered selection set didn't change
			let same = newSet.size === selectedNodeIds.size;
			if (same) {
				for (const id of newSet) {
					if (!selectedNodeIds.has(id)) {
						same = false;
						break;
					}
				}
			}
			if (!same) {
				selectedNodeIds = newSet;
			}
		} else if (draggingNodeId) {
			const dx = (clientX - dragStartMouseX) / zoom;
			const dy = (clientY - dragStartMouseY) / zoom;
			const roundedDx = Math.round(dx / 10) * 10;
			const roundedDy = Math.round(dy / 10) * 10;

			if (roundedDx === lastDragDx && roundedDy === lastDragDy) {
				return;
			}
			lastDragDx = roundedDx;
			lastDragDy = roundedDy;

			const map = nodeById;
			for (const [nid, startPos] of dragStartNodePositions.entries()) {
				const n = map.get(nid);
				if (n) {
					n.position.x = startPos.x + roundedDx;
					n.position.y = startPos.y + roundedDy;
				}
			}
		} else if (connectingSourceNodeId) {
			if (!canvasElement) return;
			const rect = canvasElement.getBoundingClientRect();
			connectMouseX = (clientX - rect.left - panX) / zoom;
			connectMouseY = (clientY - rect.top - panY) / zoom;
		}
	}

	function handleCanvasMouseMove(e: MouseEvent) {
		if (!isPanning && !isBoxSelecting && !draggingNodeId && !connectingSourceNodeId) return;
		pendingMoveClientX = e.clientX;
		pendingMoveClientY = e.clientY;
		if (moveRafId === null) {
			moveRafId = requestAnimationFrame(flushMouseMove);
		}
	}

	function handleCanvasMouseUp(e: MouseEvent) {
		if (moveRafId !== null) {
			cancelAnimationFrame(moveRafId);
			moveRafId = null;
		}
		lastDragDx = NaN;
		lastDragDy = NaN;
		isPanning = false;
		isBoxSelecting = false;
		if (draggingNodeId && dragSnapshotBeforeMove) {
			let moved = false;
			for (const [nid, startPos] of dragStartNodePositions.entries()) {
				const n = nodeById.get(nid);
				if (n && (n.position.x !== startPos.x || n.position.y !== startPos.y)) {
					moved = true;
					break;
				}
			}
			if (moved) {
				historyStack = pushHistory(historyStack, dragSnapshotBeforeMove, 'Move node(s)');
				editRevision += 1;
			}
			dragSnapshotBeforeMove = null;
		}
		draggingNodeId = null;

		if (connectingSourceNodeId) {
			const srcId = connectingSourceNodeId;
			const srcHandle = connectingSourceHandle || 'output';
			const movedDist = Math.hypot(e.clientX - connectOriginClientX, e.clientY - connectOriginClientY);
			connectingSourceNodeId = null;
			connectingSourceHandle = null;

			if (canvasElement) {
				const srcNode = nodeById.get(srcId);
				if (movedDist < 6 && srcNode) {
					const port = getSourcePortPosition(srcNode, srcHandle);
					openQuickAdd({
						mode: 'port',
						sourceNodeId: srcId,
						sourceHandle: srcHandle,
						graphX: port.x,
						graphY: port.y + 8
					});
				} else if (movedDist >= 12) {
					const rect = canvasElement.getBoundingClientRect();
					const graphX = (e.clientX - rect.left - panX) / zoom;
					const graphY = (e.clientY - rect.top - panY) / zoom;
					openQuickAdd({
						mode: 'port',
						sourceNodeId: srcId,
						sourceHandle: srcHandle,
						graphX,
						graphY
					});
				}
			}
		}
	}

	function startNodeDrag(e: MouseEvent, nodeId: string) {
		e.stopPropagation();
		if (connectingSourceNodeId && connectingSourceNodeId !== nodeId) {
			const targetNode = nodeById.get(nodeId);
			if (targetNode && targetNode.type !== 'start') {
				completeConnection(e, nodeId);
				return;
			}
		}
		if (isSpacePressed || e.button === 1) return;

		// Shift or Ctrl toggles selection
		if (e.shiftKey || e.ctrlKey || e.metaKey) {
			const next = new Set(selectedNodeIds);
			if (next.has(nodeId)) {
				next.delete(nodeId);
			} else {
				next.add(nodeId);
			}
			selectedNodeIds = next;
		} else {
			if (!selectedNodeIds.has(nodeId)) {
				selectedNodeIds = new Set([nodeId]);
			}
		}

		draggingNodeId = nodeId;
		dragStartMouseX = e.clientX;
		dragStartMouseY = e.clientY;
		dragSnapshotBeforeMove = $state.snapshot(graph) as WorkflowGraph;

		dragStartNodePositions.clear();
		for (const sid of selectedNodeIds) {
			const n = graph.nodes.find((item) => item.id === sid);
			if (n) {
				dragStartNodePositions.set(n.id, { x: n.position.x, y: n.position.y });
				// If dragging a dayBlock, also move its child nodes
				if (n.type === 'dayBlock') {
					for (const child of graph.nodes) {
						if (child.parentId === n.id || child.parentId === n.data?.day_id) {
							dragStartNodePositions.set(child.id, { x: child.position.x, y: child.position.y });
						}
					}
				}
			}
		}
	}

	function startConnection(e: MouseEvent, nodeId: string, handleName: string = 'output') {
		e.stopPropagation();
		e.preventDefault();
		if (!canvasElement) return;
		const rect = canvasElement.getBoundingClientRect();
		connectingSourceNodeId = nodeId;
		connectingSourceHandle = handleName;
		connectOriginClientX = e.clientX;
		connectOriginClientY = e.clientY;
		connectMouseX = (e.clientX - rect.left - panX) / zoom;
		connectMouseY = (e.clientY - rect.top - panY) / zoom;
	}

	function completeConnection(e: MouseEvent, targetNodeId: string) {
		e.stopPropagation();
		e.preventDefault();
		if (!connectingSourceNodeId || connectingSourceNodeId === targetNodeId) return;
		const targetNode = nodeById.get(targetNodeId);
		if (!targetNode || targetNode.type === 'start') return;

		const handle = connectingSourceHandle || 'output';
		const exists = graph.edges.some(
			(edge) =>
				edge.source === connectingSourceNodeId &&
				edge.target === targetNodeId &&
				(edge.sourceHandle || 'output') === handle
		);

		if (!exists) {
			recordHistory('Connect nodes');
			graph.edges = [
				...graph.edges,
				{
					id: `edge_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
					source: connectingSourceNodeId,
					target: targetNodeId,
					sourceHandle: handle,
					targetHandle: 'input'
				}
			];
		}

		connectingSourceNodeId = null;
		connectingSourceHandle = null;
	}

	function deleteEdge(edgeId: string, e: MouseEvent) {
		e.stopPropagation();
		recordHistory('Delete connection');
		graph.edges = graph.edges.filter((ed) => ed.id !== edgeId);
	}

	function addNodeFromPalette(meta: (typeof NODE_CATALOG)[0]) {
		recordHistory(`Add ${meta.label}`);
		const newId = `node_${meta.type}_${Date.now()}`;
		const data = clonePlain(meta.defaultData);

		if (meta.type === 'dayBlock') {
			const dayCount = graph.nodes.filter((n) => n.type === 'dayBlock').length;
			data.day_id = `day_${dayCount + 1}`;
			data.name = `Day ${dayCount + 1}`;
			data.width = 380;
			data.height = 480;
		}

		const newNode: GraphNode = {
			id: newId,
			type: meta.type,
			position: {
				x: Math.round((-panX + 320) / zoom / 20) * 20,
				y: Math.round((-panY + 200) / zoom / 20) * 20
			},
			data
		};
		graph.nodes.push(newNode);
		selectedNodeIds = new Set([newId]);
		requestAnimationFrame(() => refreshMeasuredHeights());
	}

	function addNodeToDay(dayId: string) {
		const day = graph.nodes.find((n) => n.id === dayId);
		if (!day) return;
		recordHistory('Add exercise to day');

		const children = graph.nodes.filter((n) => n.parentId === dayId);
		const lastChild = children[children.length - 1];

		const newId = `node_ex_${Date.now()}`;
		const childX = day.position.x + 30;
		const headerH = measuredHeights[`${dayId}__header`] ?? 112;
		const childY = lastChild ? lastChild.position.y + getNodeHeight(lastChild) + 44 : day.position.y + headerH + 40;

		const newExercise: GraphNode = {
			id: newId,
			type: 'exerciseBlock',
			parentId: dayId,
			position: { x: childX, y: childY },
			data: {
				exercise_name: '',
				sets: 3,
				reps: '8-12',
				target_load: 0,
				load_unit: 'kg',
				rest_seconds: 90
			}
		};

		graph.nodes.push(newExercise);

		if (lastChild) {
			graph.edges.push({
				id: `e_${Date.now()}`,
				source: lastChild.id,
				target: newId,
				sourceHandle: 'output',
				targetHandle: 'input'
			});
		} else {
			graph.edges.push({
				id: `e_${Date.now()}`,
				source: day.id,
				target: newId,
				sourceHandle: 'output',
				targetHandle: 'input'
			});
		}

		day.data.height = Math.max(Number(day.data.height) || 480, childY - day.position.y + 125 + 30);
		selectedNodeIds = new Set([newId]);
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
				savedRevision = editRevision;
				saveMessage = 'Routine saved successfully!';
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
</script>

<div class="flex flex-col h-[calc(100vh-70px)] bg-surface text-on-surface select-none font-body">
	<!-- Studio Sub-Header Bar styled with RepEngine Theme -->
	<header class="flex items-center justify-between px-6 py-3 bg-surface-container-low border-b border-outline-variant/20 z-30">
		<div class="flex items-center space-x-3">
			<!-- Back to Dashboard -->
			<a
				href="/dashboard"
				class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-outline-variant/20 bg-surface-container text-xs font-semibold text-on-surface hover:bg-surface-container-high transition-colors"
				title="Back to Dashboard"
			>
				<span class="material-symbols-outlined text-base">arrow_back</span>
				<span class="hidden sm:inline">Dashboard</span>
			</a>

			<div class="h-5 w-px bg-outline-variant/30"></div>

			<h2 class="font-headline font-bold text-base text-on-surface tracking-tight">
				{graph.name}
			</h2>

			<span class="text-[11px] font-bold px-2 py-0.5 rounded-full bg-primary/10 text-primary border border-primary/20">
				Graph Studio
			</span>

			{#if isDirty}
				<span
					class="text-[11px] font-bold px-2 py-0.5 rounded-full bg-warning/15 text-warning border border-warning/30 flex items-center gap-1"
					title="You have unsaved changes"
				>
					<span class="w-1.5 h-1.5 rounded-full bg-warning animate-pulse"></span>
					<span>Unsaved</span>
				</span>
			{/if}

			{#if saveMessage}
				<span class="text-xs font-semibold px-3 py-1 rounded-xl bg-tertiary/15 text-tertiary border border-tertiary/30 animate-fade-in flex items-center gap-1.5">
					<span class="material-symbols-outlined text-sm">check_circle</span>
					{saveMessage}
				</span>
			{/if}
		</div>

		<div class="flex items-center space-x-2.5">
			<!-- UNDO / REDO -->
			<div class="inline-flex items-center rounded-xl border border-outline-variant/25 bg-surface-container p-0.5">
				<button
					type="button"
					class="p-1.5 rounded-lg text-xs transition-colors flex items-center justify-center {canUndoGraph ? 'text-on-surface hover:bg-surface-container-high' : 'text-on-surface-variant/35 cursor-not-allowed'}"
					disabled={!canUndoGraph}
					onclick={performUndo}
					title={canUndoGraph ? `Undo: ${historyStack.past[historyStack.past.length - 1]?.label} (Ctrl+Z)` : 'Nothing to undo (Ctrl+Z)'}
				>
					<span class="material-symbols-outlined text-base">undo</span>
				</button>
				<button
					type="button"
					class="p-1.5 rounded-lg text-xs transition-colors flex items-center justify-center {canRedoGraph ? 'text-on-surface hover:bg-surface-container-high' : 'text-on-surface-variant/35 cursor-not-allowed'}"
					disabled={!canRedoGraph}
					onclick={performRedo}
					title={canRedoGraph ? `Redo: ${historyStack.future[0]?.label} (Ctrl+Shift+Z)` : 'Nothing to redo (Ctrl+Shift+Z)'}
				>
					<span class="material-symbols-outlined text-base">redo</span>
				</button>
			</div>

			<!-- GRAPH LINT INDICATOR -->
			<div class="relative">
				<button
					type="button"
					class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border text-xs font-bold transition-colors {lintErrorCount > 0 ? 'bg-error/15 border-error/40 text-error hover:bg-error/25' : lintWarningCount > 0 ? 'bg-warning/15 border-warning/40 text-warning hover:bg-warning/25' : 'bg-success/10 border-success/30 text-success hover:bg-success/20'}"
					onclick={() => (showLintPopover = !showLintPopover)}
					title="Inspect real-time graph validation"
				>
					<span class="material-symbols-outlined text-sm">
						{lintErrorCount > 0 ? 'error' : lintWarningCount > 0 ? 'warning' : 'verified'}
					</span>
					<span>
						{lintIssues.length === 0
							? '0 issues'
							: lintErrorCount > 0
								? `${lintErrorCount} err${lintWarningCount > 0 ? ` • ${lintWarningCount} warn` : ''}`
								: `${lintWarningCount} warn`}
					</span>
				</button>

				{#if showLintPopover}
					<div class="absolute right-0 mt-2 w-80 bg-surface-container-low border border-outline-variant/30 rounded-2xl shadow-2xl z-50 overflow-hidden animate-fade-in">
						<div class="px-3.5 py-2.5 border-b border-outline-variant/20 bg-surface-container flex items-center justify-between">
							<span class="font-headline text-xs font-bold text-on-surface">Graph Validation</span>
							<button
								type="button"
								class="text-xs text-on-surface-variant hover:text-on-surface"
								onclick={() => (showLintPopover = false)}
							>
								✕
							</button>
						</div>
						<div class="max-h-72 overflow-y-auto p-2 space-y-1.5">
							{#if lintIssues.length === 0}
								<div class="px-3 py-5 text-center text-xs text-success font-semibold flex flex-col items-center gap-1">
									<span class="material-symbols-outlined text-xl">check_circle</span>
									<span>Graph looks healthy and ready to sync.</span>
								</div>
							{:else}
								{#each lintIssues as issue (issue.id)}
									<button
										type="button"
										class="w-full text-left p-2 rounded-xl border transition-colors flex items-start gap-2 {issue.severity === 'error' ? 'bg-error/10 border-error/25 hover:bg-error/15 text-error' : 'bg-warning/10 border-warning/25 hover:bg-warning/15 text-warning'} {issue.nodeId ? 'cursor-pointer' : 'cursor-default'}"
										onclick={() => {
											if (issue.nodeId) focusNodeOnCanvas(issue.nodeId);
										}}
									>
										<span class="material-symbols-outlined text-sm mt-0.5 shrink-0">
											{issue.severity === 'error' ? 'error' : 'warning'}
										</span>
										<span class="text-[11px] leading-snug text-on-surface">{issue.message}</span>
									</button>
								{/each}
							{/if}
						</div>
					</div>
				{/if}
			</div>

			<!-- AUTO LAYOUT BUTTON -->
			<button
				class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-tertiary/30 bg-tertiary/10 text-xs font-bold text-tertiary hover:bg-tertiary/20 hover:border-tertiary/50 transition-all shadow-sm"
				onclick={handleAutoLayout}
				title="Auto Layout (Shift+L)"
			>
				<span class="material-symbols-outlined text-base">auto_fix_high</span>
				<span>Auto Layout</span>
			</button>

			<!-- SHORTCUTS MODAL BUTTON -->
			<button
				class="flex items-center gap-1 px-2.5 py-1.5 rounded-xl border border-outline-variant/25 bg-surface-container hover:bg-surface-container-high text-xs text-on-surface-variant hover:text-on-surface transition-colors"
				onclick={() => (showShortcutsModal = true)}
				title="Keyboard Shortcuts (?)"
			>
				<span class="material-symbols-outlined text-base">keyboard</span>
			</button>

			<div class="h-5 w-px bg-outline-variant/30"></div>

			<div class="inline-flex rounded-xl bg-surface-container p-1 border border-outline-variant/20">
				<button
					class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-colors flex items-center gap-1.5 {activeTab === 'studio' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
					onclick={() => (activeTab = 'studio')}
				>
					<span class="material-symbols-outlined text-base">hub</span>
					Canvas
				</button>
				<button
					class="px-3 py-1.5 text-xs font-semibold rounded-lg transition-colors flex items-center gap-1.5 {activeTab === 'preview' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
					onclick={() => (activeTab = 'preview')}
				>
					<span class="material-symbols-outlined text-base">visibility</span>
					Preview
				</button>
			</div>

			<button
				class="btn-primary-gradient inline-flex h-9 items-center gap-1.5 rounded-xl px-4 text-xs font-bold shadow-md hover:brightness-110 active:scale-95 transition-all disabled:opacity-50"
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
			<!-- Left Node Palette / Outline / Snippets Drawer -->
			<aside class="w-72 bg-surface-container-low border-r border-outline-variant/20 flex flex-col z-10 overflow-hidden">
				<div class="p-2.5 border-b border-outline-variant/20 space-y-2">
					<div class="grid grid-cols-3 rounded-xl bg-surface-container p-1 border border-outline-variant/20 text-[11px]">
						<button
							type="button"
							class="py-1.5 rounded-lg font-bold flex items-center justify-center gap-1 transition-colors {leftSidebarTab === 'palette' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
							onclick={() => (leftSidebarTab = 'palette')}
						>
							<span class="material-symbols-outlined text-sm">widgets</span>
							<span>Palette</span>
						</button>
						<button
							type="button"
							class="py-1.5 rounded-lg font-bold flex items-center justify-center gap-1 transition-colors {leftSidebarTab === 'outline' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
							onclick={() => (leftSidebarTab = 'outline')}
						>
							<span class="material-symbols-outlined text-sm">view_list</span>
							<span>Outline</span>
						</button>
						<button
							type="button"
							class="py-1.5 rounded-lg font-bold flex items-center justify-center gap-1 transition-colors {leftSidebarTab === 'snippets' ? 'bg-surface-container-highest text-on-surface shadow-sm' : 'text-on-surface-variant hover:text-on-surface'}"
							onclick={() => (leftSidebarTab = 'snippets')}
						>
							<span class="material-symbols-outlined text-sm">bookmarks</span>
							<span>Snippets</span>
						</button>
					</div>
					<p class="text-[11px] text-on-surface-variant/70 px-1">
						{leftSidebarTab === 'palette'
							? 'Click to add node to canvas'
							: leftSidebarTab === 'outline'
								? 'Edit sets/reps/load • Ctrl+Enter adds next'
								: 'Insert reusable smart blocks'}
					</p>
				</div>

				<div class="flex-1 overflow-y-auto overscroll-contain">
				{#if leftSidebarTab === 'outline'}
					<DayOutlinePanel
						{graph}
						{selectedNodeId}
						onSelectNode={(id) => (selectedNodeIds = new Set([id]))}
						onFocusNode={(id) => focusNodeOnCanvas(id)}
						onAddExerciseToDay={(dayId) => addNodeToDay(dayId)}
						onMoveNode={(id, dir) => reorderNodeInDay(id, dir)}
						onDuplicateNode={(id) => handleDuplicateInDay(id)}
						onInsertAfter={(dayId, afterId) => handleInsertExerciseAfter(dayId, afterId)}
						onMutateGraph={() => (editRevision += 1)}
					/>
				{:else if leftSidebarTab === 'snippets'}
					<div class="p-3 space-y-4">
						<div class="space-y-2">
							{#if !savingSnippet}
								<button
									type="button"
									class="w-full py-2 px-3 rounded-xl bg-primary/15 hover:bg-primary/25 border border-primary/35 text-primary text-xs font-bold flex items-center justify-center gap-1.5 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
									disabled={selectedNodeIds.size === 0 || (selectedNodeIds.size === 1 && selectedNode?.type === 'start')}
									onclick={() => {
										savingSnippet = true;
										snippetNameInput = '';
										snippetDescInput = '';
									}}
								>
									<span class="material-symbols-outlined text-sm">bookmark_add</span>
									<span>Save Selection as Snippet</span>
								</button>
							{:else}
								<div class="p-2.5 rounded-2xl bg-surface-container border border-primary/40 space-y-2">
									<input
										type="text"
										bind:value={snippetNameInput}
										placeholder="Snippet name..."
										class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2.5 py-1.5 text-xs text-on-surface focus:border-primary focus:outline-none"
									/>
									<input
										type="text"
										bind:value={snippetDescInput}
										placeholder="Short description (optional)"
										class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2.5 py-1.5 text-[11px] text-on-surface focus:border-primary focus:outline-none"
									/>
									<div class="flex items-center justify-end gap-1.5">
										<button
											type="button"
											class="px-2.5 py-1 rounded-lg text-[11px] text-on-surface-variant hover:bg-surface-container-high"
											onclick={() => (savingSnippet = false)}
										>
											Cancel
										</button>
										<button
											type="button"
											class="px-3 py-1 rounded-lg bg-primary text-on-primary text-[11px] font-bold"
											onclick={handleSaveSelectionAsSnippet}
										>
											Save
										</button>
									</div>
								</div>
							{/if}
						</div>

						{#if customSnippets.length > 0}
							<div>
								<h4 class="text-[10px] font-bold text-secondary uppercase tracking-wider px-1 mb-2">My Custom Snippets</h4>
								<div class="space-y-1.5">
									{#each customSnippets as snip (snip.id)}
										<div class="rounded-xl bg-surface-container border border-outline-variant/25 hover:border-secondary/40 p-2.5 flex items-start justify-between gap-2 transition-colors">
											<button
												type="button"
												class="min-w-0 flex-1 text-left"
												onclick={() => handleInsertSnippet(snip)}
											>
												<div class="text-xs font-bold text-on-surface truncate">{snip.name}</div>
												<div class="text-[10px] text-on-surface-variant line-clamp-2">{snip.description}</div>
											</button>
											<button
												type="button"
												class="text-on-surface-variant hover:text-error text-xs p-0.5 shrink-0"
												title="Delete snippet"
												onclick={() => persistCustomSnippets(deleteCustomSnippet(snip.id, customSnippets))}
											>
												✕
											</button>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						<div>
							<h4 class="text-[10px] font-bold text-tertiary uppercase tracking-wider px-1 mb-2">Built-in Smart Blocks</h4>
							<div class="space-y-1.5">
								{#each BUILTIN_SNIPPETS as snip (snip.id)}
									<button
										type="button"
										class="w-full text-left rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/25 hover:border-tertiary/40 p-2.5 transition-colors space-y-0.5"
										onclick={() => handleInsertSnippet(snip)}
									>
										<div class="text-xs font-bold text-on-surface flex items-center justify-between gap-2">
											<span class="truncate">{snip.name}</span>
											<span class="text-[9px] uppercase px-1.5 py-0.5 rounded bg-tertiary/15 text-tertiary shrink-0">
												{snip.payload.nodes.length} nodes
											</span>
										</div>
										<div class="text-[10px] text-on-surface-variant line-clamp-2">{snip.description}</div>
									</button>
								{/each}
							</div>
						</div>
					</div>
				{:else}
				<div class="p-3 space-y-4">
					<div>
						<h4 class="text-[10px] font-bold text-secondary uppercase tracking-wider px-2 mb-2 flex items-center gap-1">
							<span class="material-symbols-outlined text-sm">calendar_today</span>
							Structure & Days
						</h4>
						<div class="space-y-1.5">
							{#each NODE_CATALOG.filter((n) => n.category === 'structural') as item}
								{@const visual = getNodeVisual(item.type)}
								<button
									class="w-full text-left px-3 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/20 hover:border-secondary/40 transition-all flex items-start gap-2.5 group"
									onclick={() => addNodeFromPalette(item)}
								>
									<span class="material-symbols-outlined text-base text-secondary mt-0.5 group-hover:scale-110 transition-transform">
										{visual.icon}
									</span>
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold text-on-surface group-hover:text-secondary transition-colors">{item.label}</div>
										<div class="text-[10px] text-on-surface-variant truncate">{item.description}</div>
									</div>
								</button>
							{/each}
						</div>
					</div>

					<div>
						<h4 class="text-[10px] font-bold text-warning uppercase tracking-wider px-2 mb-2 flex items-center gap-1">
							<span class="material-symbols-outlined text-sm">alt_route</span>
							Flow Control
						</h4>
						<div class="space-y-1.5">
							{#each NODE_CATALOG.filter((n) => n.category === 'flow') as item}
								{@const visual = getNodeVisual(item.type)}
								<button
									class="w-full text-left px-3 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/20 hover:border-warning/40 transition-all flex items-start gap-2.5 group"
									onclick={() => addNodeFromPalette(item)}
								>
									<span class="material-symbols-outlined text-base text-warning mt-0.5 group-hover:scale-110 transition-transform">
										{visual.icon}
									</span>
									<div class="min-w-0 flex-1">
										<div class="text-xs font-bold text-on-surface group-hover:text-warning transition-colors">{item.label}</div>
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
				{/if}
				</div>
			</aside>

			<!-- Canvas Workspace + Floating Overlays Wrapper -->
			<div class="relative flex-1 h-full overflow-hidden">
				<!-- Canvas Interaction Surface -->
				<!-- svelte-ignore a11y_no_static_element_interactions -->
				<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
				<main
					bind:this={canvasElement}
					class="w-full h-full bg-background relative overflow-hidden {isSpacePressed ? 'cursor-grab active:cursor-grabbing' : isPanning ? 'cursor-grabbing' : 'cursor-default'}"
					onmousedown={handleCanvasMouseDown}
					onmousemove={handleCanvasMouseMove}
					onmouseup={handleCanvasMouseUp}
					onwheel={handleWheel}
					oncontextmenu={openCanvasContextMenu}
				>
					<!-- Subtle dotted grid matching Prototype -->
					<svg class="absolute inset-0 w-full h-full pointer-events-none opacity-25">
						<defs>
							<pattern id="rep-grid" width="28" height="28" patternUnits="userSpaceOnUse">
								<circle cx="14" cy="14" r="1.2" fill="var(--color-outline-variant)" />
							</pattern>
						</defs>
						<rect width="100%" height="100%" fill="url(#rep-grid)" />
					</svg>

					<!-- Zoom & Pan Layer -->
				<div
					class="absolute inset-0 origin-top-left"
					style="transform: translate3d({panX}px, {panY}px, 0) scale({zoom}); will-change: transform;"
				>
					<!-- 1. Day Containers Layer (Background Swimlanes) -->
					{#each dayBlockNodes as day (day.id)}
						{@const isSelected = selectedNodeIds.has(day.id)}
						{@const isCollapsed = collapsedDayIds.has(day.id)}
						{@const w = getNodeWidth(day)}
						{@const h = isCollapsed ? 168 : getNodeHeight(day)}
						{@const rawDayOrder = day.data?.day_order || day.data?.day_id?.replace(/\D/g, '') || ''}
						{@const dayChildren = standardNodes.filter((n) => n.parentId === day.id || (day.data?.day_id && n.parentId === day.data.day_id))}
						{@const dayExerciseCount = dayChildren.filter((n) => ['exerciseBlock', 'exercise', 'exercise_timed', 'superset'].includes(n.type)).length}
						{@const dayIssues = lintIssuesByNodeId.get(day.id) ?? []}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="day-container absolute rounded-3xl border-2 border-dashed transition-[border-color] cursor-move select-none {isSelected ? 'border-secondary bg-secondary/15 ring-2 ring-secondary/40' : 'border-outline-variant/30 bg-surface-container-lowest/40 hover:border-secondary/40'}"
							style="left: {day.position.x}px; top: {day.position.y}px; width: {w}px; height: {h}px; z-index: 1;"
							onmousedown={(e) => startNodeDrag(e, day.id)}
							oncontextmenu={(e) => openNodeContextMenu(e, day.id)}
							onmouseup={(e) => {
								if (connectingSourceNodeId && connectingSourceNodeId !== day.id) {
									completeConnection(e, day.id);
								}
							}}
						>
							<!-- Top Handle (Input / Target for day container) -->
							<button
								type="button"
								class="absolute top-0 left-1/2 -translate-x-1/2 -translate-y-1/2 w-4 h-4 rounded-full bg-surface-container-highest border-2 border-secondary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20 {connectingSourceNodeId && connectingSourceNodeId !== day.id ? 'ring-2 ring-secondary/60 scale-110' : ''}"
								title="Day Input port (connect Start or previous Day here)"
								onmousedown={(e) => {
									e.stopPropagation();
									if (connectingSourceNodeId) completeConnection(e, day.id);
								}}
								onmouseup={(e) => {
									e.stopPropagation();
									if (connectingSourceNodeId) completeConnection(e, day.id);
								}}
								onclick={(e) => e.stopPropagation()}
							>
								<span class="w-1.5 h-1.5 rounded-full bg-secondary"></span>
							</button>
							<!-- Day Header Banner matching Prototype StructureNode -->
							<div
								data-day-header={day.id}
								class="day-header relative flex items-center justify-between gap-3 p-4 border-b border-outline-variant/20 bg-surface-container-low/95 rounded-t-3xl"
							>
								<div class="flex items-center gap-3 min-w-0">
									<div class="p-2 rounded-2xl bg-secondary/15 text-secondary border border-secondary/25 shadow-sm flex items-center justify-center shrink-0">
										<span class="material-symbols-outlined text-xl">calendar_today</span>
									</div>
									<div class="min-w-0">
										<div class="text-[10px] font-bold text-secondary uppercase tracking-widest leading-none mb-1">
											Workout Day
										</div>
										<div class="flex items-center gap-2">
											<h3 class="text-sm font-bold text-on-surface truncate">
												{day.data?.name || day.data?.label || 'Workout Day'}
											</h3>
											{#if rawDayOrder}
												<span class="text-[10px] font-black px-2 py-0.5 rounded-full bg-secondary/20 text-secondary border border-secondary/30 shrink-0">
													DAY {rawDayOrder}
												</span>
											{/if}
										</div>
										{#if day.data?.subtitle}
											<div class="text-[11px] text-on-surface-variant/80 truncate mt-0.5">
												{day.data.subtitle}
											</div>
										{/if}
									</div>
								</div>

								<div class="flex items-center gap-1.5 shrink-0">
									{#if dayIssues.length > 0}
										<span
											class="px-1.5 py-0.5 rounded-md bg-warning/15 text-warning border border-warning/30 text-[10px] font-bold"
											title={dayIssues.map((i) => i.message).join('\n')}
										>
											{dayIssues.length}
										</span>
									{/if}
									<button
										type="button"
										class="w-7 h-7 rounded-xl bg-surface-container border border-outline-variant/30 text-on-surface-variant hover:text-on-surface transition-all flex items-center justify-center"
										title={isCollapsed ? 'Expand day' : 'Collapse day'}
										onclick={(e) => {
											e.stopPropagation();
											toggleDayCollapse(day.id);
										}}
									>
										<span class="material-symbols-outlined text-base">{isCollapsed ? 'unfold_more' : 'unfold_less'}</span>
									</button>
									<button
										class="w-7 h-7 rounded-xl bg-surface-container border border-outline-variant/30 text-on-surface-variant hover:text-secondary hover:border-secondary/40 transition-all flex items-center justify-center"
										title="Add exercise to this day"
										onclick={(e) => {
											e.stopPropagation();
											if (isCollapsed) toggleDayCollapse(day.id);
											addNodeToDay(day.id);
										}}
									>
										<span class="material-symbols-outlined text-base">add</span>
									</button>
								</div>

								<button
									type="button"
									class="group/port absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-1/2 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-primary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="Click to Quick-Add node, or drag to connect"
									onmousedown={(e) => startConnection(e, day.id, 'output')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-primary group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-primary">+</span>
								</button>
							</div>

							{#if isCollapsed}
								<div class="px-4 py-3 flex items-center justify-between text-xs text-on-surface-variant">
									<span>{dayExerciseCount} exercise{dayExerciseCount === 1 ? '' : 's'} • {dayChildren.length} nodes</span>
									<button
										type="button"
										class="text-secondary font-bold hover:underline"
										onclick={(e) => {
											e.stopPropagation();
											toggleDayCollapse(day.id);
										}}
									>
										Expand
									</button>
								</div>
							{/if}
						</div>
					{/each}

					<!-- 2. Edges SVG & Marquee Selection Layer -->
					<svg class="absolute top-0 left-0 w-px h-px pointer-events-none overflow-visible" style="z-index: 5;">
						<defs>
							<marker id="edge-arrow" viewBox="0 0 10 10" refX="13" refY="5" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
								<path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="var(--color-secondary)" />
							</marker>
							<marker id="edge-arrow-success" viewBox="0 0 10 10" refX="13" refY="5" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
								<path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="var(--color-success)" />
							</marker>
							<marker id="edge-arrow-failed" viewBox="0 0 10 10" refX="13" refY="5" markerWidth="5.5" markerHeight="5.5" orient="auto-start-reverse">
								<path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="var(--color-error)" />
							</marker>
						</defs>

						{#each renderedEdges as edge (edge.id)}
							<!-- svelte-ignore a11y_no_static_element_interactions -->
							<g
								class="pointer-events-auto"
								onmouseenter={() => setHoveredEdge(edge.id)}
								onmouseleave={() => scheduleClearHoveredEdge(edge.id)}
							>
								<path d={edge.d} fill="none" stroke="transparent" stroke-width="18" />
								<path
									d={edge.d}
									fill="none"
									stroke={edge.strokeColor}
									stroke-width={hoveredEdgeId === edge.id ? 3.5 : 2.5}
									stroke-linecap="round"
									marker-end={edge.markerId}
									class="opacity-95 transition-[stroke-width]"
								/>
								{#if edge.label && edge.labelX !== undefined && edge.labelY !== undefined}
									<g transform="translate({edge.labelX}, {edge.labelY})">
										<rect
											x="-20"
											y="-9"
											width="40"
											height="18"
											rx="6"
											fill={edge.isFailedBranch ? 'var(--color-error-container)' : 'var(--color-success-container)'}
											stroke={edge.isFailedBranch ? 'var(--color-error)' : 'var(--color-success)'}
											stroke-width="1"
										/>
										<text
											x="0"
											y="3.5"
											text-anchor="middle"
											font-size="9"
											font-weight="800"
											fill={edge.isFailedBranch ? 'var(--color-error)' : 'var(--color-success)'}
										>
											{edge.label}
										</text>
									</g>
								{/if}
							</g>
						{/each}

						<!-- Pending connection preview wire -->
						{#if connectingSourceNodeId}
							{@const srcNode = nodeById.get(connectingSourceNodeId)}
							{#if srcNode}
								{@const port = getSourcePortPosition(srcNode, connectingSourceHandle)}
								{@const x1 = port.x}
								{@const y1 = port.y}
								{@const hLower = (connectingSourceHandle || 'output').toLowerCase()}
								{@const previewColor = hLower === 'failed' || hLower === 'false' ? 'var(--color-error)' : hLower === 'success' || hLower === 'true' ? 'var(--color-success)' : 'var(--color-primary)'}
								{@const previewPath = port.side === 'right'
									? `M ${x1} ${y1} C ${x1 + 50} ${y1}, ${connectMouseX - 50} ${connectMouseY}, ${connectMouseX} ${connectMouseY}`
									: `M ${x1} ${y1} C ${x1} ${y1 + 40}, ${connectMouseX} ${connectMouseY - 40}, ${connectMouseX} ${connectMouseY}`}
								<path
									d={previewPath}
									fill="none"
									stroke={previewColor}
									stroke-width="2.5"
									stroke-dasharray="5"
								/>
							{/if}
						{/if}

						<!-- Active Marquee / Box Selection Rectangle -->
						{#if isBoxSelecting}
							{@const rx = Math.min(boxStartGraphX, boxCurrentGraphX)}
							{@const ry = Math.min(boxStartGraphY, boxCurrentGraphY)}
							{@const rw = Math.abs(boxCurrentGraphX - boxStartGraphX)}
							{@const rh = Math.abs(boxCurrentGraphY - boxStartGraphY)}
							<rect
								x={rx}
								y={ry}
								width={rw}
								height={rh}
								fill="color-mix(in srgb, var(--color-primary) 12%, transparent)"
								stroke="var(--color-primary)"
								stroke-width="1.5"
								stroke-dasharray="4"
								rx="6"
							/>
						{/if}
					</svg>

					<!-- 3. Standard Nodes Layer (Foreground Cards) -->
					{#each standardNodes as node (node.id)}
						{#if !collapsedChildIds.has(node.id)}
						{@const visual = getNodeVisual(node.type)}
						{@const isSelected = selectedNodeIds.has(node.id)}
						{@const w = getNodeWidth(node)}
						{@const nodeIssues = lintIssuesByNodeId.get(node.id) ?? []}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							data-node-id={node.id}
							class="node-card absolute rounded-2xl bg-surface-container border {isSelected ? 'border-primary shadow-md ring-2 ring-primary/50 ring-offset-2 ring-offset-background' : 'border-outline-variant/30 shadow-sm hover:border-outline-variant/60'} cursor-move transition-[border-color] select-none {isPanning ? 'pointer-events-none' : ''}"
							style="left: {node.position.x}px; top: {node.position.y}px; width: {w}px; z-index: 10;"
							onmousedown={(e) => startNodeDrag(e, node.id)}
							oncontextmenu={(e) => openNodeContextMenu(e, node.id)}
							onmouseup={(e) => {
								if (connectingSourceNodeId && connectingSourceNodeId !== node.id && node.type !== 'start') {
									completeConnection(e, node.id);
								}
							}}
						>
							<!-- Top Accent Color Stripe -->
							<div class="h-1.5 rounded-t-2xl w-full {visual.stripe}"></div>

							<!-- Top Handle (Input / Target) -->
							{#if node.type !== 'start'}
								<button
									type="button"
									class="absolute top-0 left-1/2 -translate-x-1/2 -translate-y-1/2 w-4 h-4 rounded-full bg-surface-container-highest border-2 border-secondary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20 {connectingSourceNodeId && connectingSourceNodeId !== node.id ? 'ring-2 ring-secondary/60 scale-115' : ''}"
									title="Input port (drop or click here to connect)"
									onmousedown={(e) => {
										e.stopPropagation();
										if (connectingSourceNodeId) completeConnection(e, node.id);
									}}
									onmouseup={(e) => {
										e.stopPropagation();
										if (connectingSourceNodeId) completeConnection(e, node.id);
									}}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-secondary"></span>
								</button>
							{/if}

							<!-- Bottom Handle (Output / Success Source) -->
							{#if node.type === 'ifFailed'}
								<button
									type="button"
									class="group/port absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-1/2 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-success hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="Success / Hit Targets — Click to Quick-Add, or drag to connect"
									onmousedown={(e) => startConnection(e, node.id, 'success')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-success group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-success">+</span>
								</button>
							{:else if node.type !== 'dayEnd' && node.type !== 'ifCondition'}
								<button
									type="button"
									class="group/port absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-1/2 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-primary hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="Output port — Click to Quick-Add, or drag to connect"
									onmousedown={(e) => startConnection(e, node.id, 'output')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-primary group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-primary">+</span>
								</button>
							{/if}

							<!-- Side Output Handles for Logic Nodes -->
							{#if node.type === 'ifFailed'}
								<button
									type="button"
									class="group/port absolute -right-2.5 top-1/2 -translate-y-1/2 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-error hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="Failed branch — Click to Quick-Add, or drag to connect"
									onmousedown={(e) => startConnection(e, node.id, 'failed')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-error group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-error">+</span>
								</button>
							{:else if node.type === 'ifCondition'}
								<button
									type="button"
									class="group/port absolute -right-2.5 top-3.5 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-success hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="True branch — Click to Quick-Add, or drag to connect"
									onmousedown={(e) => startConnection(e, node.id, 'true')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-success group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-success">+</span>
								</button>
								<button
									type="button"
									class="group/port absolute -right-2.5 top-10 w-5 h-5 rounded-full bg-surface-container-highest border-2 border-error hover:scale-125 transition-transform flex items-center justify-center cursor-crosshair shadow-md z-20"
									title="False branch — Click to Quick-Add, or drag to connect"
									onmousedown={(e) => startConnection(e, node.id, 'false')}
									onclick={(e) => e.stopPropagation()}
								>
									<span class="w-1.5 h-1.5 rounded-full bg-error group-hover/port:hidden"></span>
									<span class="hidden group-hover/port:inline text-[11px] font-black leading-none text-error">+</span>
								</button>
							{/if}

							<!-- Card Content Body -->
							<div class="p-3 space-y-1.5">
								<div class="flex items-center justify-between gap-2">
									<div class="flex items-center gap-2 min-w-0">
										<div class="p-1.5 rounded-xl bg-surface-container-high flex items-center justify-center">
											<span class="material-symbols-outlined text-base {visual.badgeText}">{visual.icon}</span>
										</div>
										<span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-md {visual.badgeBg} {visual.badgeText}">
											{node.type}
										</span>
										{#if node.data?.tier}
											<span class="text-[10px] font-black px-1.5 py-0.2 rounded bg-warning text-on-warning">
												{node.data.tier}
											</span>
										{/if}
									</div>
									<div class="flex items-center gap-1">
										{#if nodeIssues.length > 0}
											{@const hasErr = nodeIssues.some((i) => i.severity === 'error')}
											<span
												class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md text-[10px] font-bold {hasErr ? 'bg-error/15 text-error border border-error/30' : 'bg-warning/15 text-warning border border-warning/30'}"
												title={nodeIssues.map((i) => i.message).join('\n')}
											>
												<span class="material-symbols-outlined text-[12px]">{hasErr ? 'error' : 'warning'}</span>
												<span>{nodeIssues.length}</span>
											</span>
										{/if}
										{#if node.type !== 'start'}
											<button
												class="text-on-surface-variant hover:text-error text-xs p-1"
												title="Delete node"
												onclick={(e) => {
													e.stopPropagation();
													selectedNodeIds = new Set([node.id]);
													deleteSelectedNodes();
												}}
											>
												✕
											</button>
										{/if}
									</div>
								</div>

								<!-- Title / Name -->
								{#if node.type === 'start'}
									<div class="font-headline font-bold text-sm text-on-surface leading-snug">
										Workout Start
									</div>
								{:else if node.type === 'rest'}
									<div class="font-headline font-bold text-sm text-on-surface leading-snug">
										Rest • {node.data.duration_seconds || node.data.duration || node.data.rest_seconds || 90}s
									</div>
								{:else if node.type === 'superset'}
									<div class="font-headline font-bold text-sm text-on-surface leading-snug">
										{node.data.name || 'Superset'}
									</div>
								{:else if node.type === 'dayEnd'}
									<div class="font-headline font-bold text-sm text-success leading-snug">
										{node.data.label || 'Day Complete'}
									</div>
								{:else if node.type === 'exerciseBlock' || node.type === 'exercise' || node.type === 'exercise_timed'}
									<div class="font-headline font-bold text-sm leading-snug break-words {node.data.exercise_name || node.data.name ? 'text-on-surface' : 'text-on-surface-variant/60 italic'}">
										{node.data.exercise_name || node.data.name || 'Exercise Name'}
									</div>
								{:else}
									<div class="font-headline font-bold text-sm text-on-surface leading-snug break-words">
										{node.data.name || node.data.title || node.data.label || node.data.variable_key || node.type}
									</div>
								{/if}

								<!-- Pills for Exercise & Superset -->
								{#if node.type === 'exerciseBlock' || node.type === 'exercise'}
									<div class="flex flex-wrap gap-1.5 text-xs pt-0.5">
										<span class="rounded bg-surface-container-high px-2 py-0.5 font-semibold text-on-surface text-[11px]">
											{node.data.sets || 3} sets
										</span>
										<span class="rounded bg-surface-container-high px-2 py-0.5 font-semibold text-on-surface text-[11px]">
											{node.data.reps || '8-12'} reps
										</span>
										{#if node.data.target_load !== undefined}
											<span class="rounded bg-primary/10 text-primary border border-primary/20 px-2 py-0.5 font-bold text-[11px]">
												{node.data.target_load} {node.data.load_unit || 'kg'}
											</span>
										{/if}
										{#if node.data.rest_seconds}
											<span class="rounded bg-surface-container-high px-1.5 py-0.5 text-on-surface-variant text-[11px]">
												{node.data.rest_seconds}s rest
											</span>
										{/if}
									</div>
								{:else if node.type === 'superset'}
									<div class="space-y-0.5 text-xs pt-0.5">
										<div class="text-[11px] font-medium truncate {node.data.exercise_a_name ? 'text-on-surface' : 'text-on-surface-variant/60 italic'}">
											A: {node.data.exercise_a_name || 'Exercise A'} ({node.data.reps_a || '8-12'} reps)
										</div>
										<div class="text-[11px] font-medium truncate {node.data.exercise_b_name ? 'text-on-surface' : 'text-on-surface-variant/60 italic'}">
											B: {node.data.exercise_b_name || 'Exercise B'} ({node.data.reps_b || '8-12'} reps)
										</div>
									</div>
								{:else if node.type === 'start'}
									<div class="text-[11px] text-on-surface-variant">
										Root configuration • Barbell cap: 72kg
									</div>
								{:else if node.type === 'dayEnd'}
									<div class="text-[11px] text-success font-semibold">
										Session Complete • Advances state
									</div>
								{:else if node.type === 'rest'}
									<div class="text-[11px] text-on-surface-variant">
										Rest {node.data.duration_seconds || node.data.rest_seconds || 90}s
									</div>
								{:else if node.type === 'ifCondition'}
									<div class="rounded-lg bg-surface-container-high p-1.5 font-mono text-[11px] text-warning border border-warning/25">
										{node.data.left_operand} {node.data.operator} {node.data.right_operand}
									</div>
								{:else if node.type === 'adjustWeight'}
									<div class="text-xs text-success font-semibold">
										{node.data.exercise_name || 'Exercise'}: {node.data.delta > 0 ? '+' : ''}{node.data.delta} kg
									</div>
								{:else if node.type === 'waveLoad'}
									<div class="text-xs text-tertiary font-semibold">
										{node.data.percentage}% of {node.data.base_variable}
									</div>
								{/if}
							</div>
						</div>
						{/if}
					{/each}

					<!-- 4. Edge Midpoint Quick-Add (+) & Delete (✕) Micro-Toolbar -->
					{#each renderedEdges as edge (edge.id)}
						{#if hoveredEdgeId === edge.id}
							<!-- svelte-ignore a11y_no_static_element_interactions -->
							<div
								class="absolute -translate-x-1/2 -translate-y-1/2 flex items-center gap-1 p-0.5 rounded-full bg-surface-container-highest/95 border border-outline-variant/40 shadow-lg z-30"
								style="left: {edge.midX}px; top: {edge.midY}px;"
								onmouseenter={() => setHoveredEdge(edge.id)}
								onmouseleave={() => scheduleClearHoveredEdge(edge.id)}
								onmousedown={(e) => e.stopPropagation()}
							>
								<button
									type="button"
									class="w-5 h-5 rounded-full bg-primary/15 hover:bg-primary hover:text-on-primary text-primary flex items-center justify-center transition-colors text-xs font-black"
									title="Insert node on this connection"
									onclick={(e) => {
										e.stopPropagation();
										openQuickAdd({
											mode: 'edge',
											edgeId: edge.id,
											graphX: edge.midX,
											graphY: edge.midY
										});
									}}
								>
									+
								</button>
								<button
									type="button"
									class="w-5 h-5 rounded-full bg-error/15 hover:bg-error hover:text-on-error text-error flex items-center justify-center transition-colors text-[10px] font-bold"
									title="Delete connection"
									onclick={(e) => deleteEdge(edge.id, e)}
								>
									✕
								</button>
							</div>
						{/if}
					{/each}
				</div>
				</main>

				<!-- Day Jumper Bar (top-left outside <main>) -->
				{#if dayJumperItems.length > 1}
					<div class="absolute top-3 left-3 max-w-[calc(100%-24px)] overflow-x-auto bg-surface-container-low/90 backdrop-blur border border-outline-variant/20 rounded-xl p-1 flex items-center gap-1 text-[11px] shadow-lg z-20">
						{#each dayJumperItems as item (item.id)}
							{@const isDayActive = selectedNodeIds.has(item.id) || (selectedNode?.parentId && selectedNode.parentId === item.id)}
							<button
								type="button"
								class="px-2.5 py-1 rounded-lg font-bold whitespace-nowrap transition-colors flex items-center gap-1 {isDayActive ? 'bg-secondary/20 text-secondary border border-secondary/40' : 'text-on-surface-variant hover:text-on-surface hover:bg-surface-container border border-transparent'}"
								onclick={() => focusNodeOnCanvas(item.id)}
								title={`Focus ${item.label}`}
							>
								{#if item.isStart}
									<span class="material-symbols-outlined text-xs text-primary">play_circle</span>
								{:else}
									<span class="material-symbols-outlined text-xs">calendar_today</span>
								{/if}
								<span>{item.label}</span>
							</button>
						{/each}
					</div>
				{/if}

				<!-- Context Menu Popover -->
				{#if contextMenu}
					{@const cmWidth = 220}
					{@const cmHeight = contextMenu.kind === 'node' ? 280 : 190}
					{@const cw = canvasElement ? canvasElement.clientWidth : 1000}
					{@const ch = canvasElement ? canvasElement.clientHeight : 700}
					{@const cmX = Math.max(12, Math.min(contextMenu.x, cw - cmWidth - 12))}
					{@const cmY = Math.max(12, Math.min(contextMenu.y, ch - cmHeight - 12))}
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<div
						class="studio-context-menu absolute w-56 bg-surface-container-low/95 backdrop-blur-md border border-outline-variant/35 rounded-2xl shadow-2xl z-40 p-1.5 space-y-0.5 text-xs animate-fade-in"
						style="left: {cmX}px; top: {cmY}px;"
						onmousedown={(e) => e.stopPropagation()}
						onwheel={(e) => e.stopPropagation()}
					>
						{#if contextMenu.kind === 'node'}
							{@const targetNode = nodeById.get(contextMenu.nodeId)}
							{@const moveStatus = canMoveNodeWithinDay($state.snapshot(graph) as WorkflowGraph, contextMenu.nodeId)}
							{#if targetNode && targetNode.type !== 'dayEnd'}
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-primary/15 text-primary font-semibold flex items-center gap-2"
									onclick={() => {
										const handle =
											targetNode.type === 'ifCondition' ? 'true' : targetNode.type === 'ifFailed' ? 'success' : 'output';
										const port = getSourcePortPosition(targetNode, handle);
										contextMenu = null;
										openQuickAdd({
											mode: 'port',
											sourceNodeId: targetNode.id,
											sourceHandle: handle,
											graphX: port.x,
											graphY: port.y + 8
										});
									}}
								>
									<span class="material-symbols-outlined text-sm">add_circle</span>
									<span>Quick-Add Next Node</span>
								</button>
							{/if}
							{#if moveStatus.canMoveUp}
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
									onclick={() => {
										const id = contextMenu!.kind === 'node' ? contextMenu!.nodeId : '';
										contextMenu = null;
										if (id) reorderNodeInDay(id, 'up');
									}}
								>
									<span class="material-symbols-outlined text-sm">arrow_upward</span>
									<span>Move Up in Day</span>
								</button>
							{/if}
							{#if moveStatus.canMoveDown}
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
									onclick={() => {
										const id = contextMenu!.kind === 'node' ? contextMenu!.nodeId : '';
										contextMenu = null;
										if (id) reorderNodeInDay(id, 'down');
									}}
								>
									<span class="material-symbols-outlined text-sm">arrow_downward</span>
									<span>Move Down in Day</span>
								</button>
							{/if}
							{#if targetNode?.type !== 'start'}
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
									onclick={() => {
										contextMenu = null;
										copySelectedNodes();
									}}
								>
									<span class="material-symbols-outlined text-sm">content_copy</span>
									<span>Copy JSON</span>
								</button>
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
									onclick={() => {
										contextMenu = null;
										duplicateSelectedNodes();
									}}
								>
									<span class="material-symbols-outlined text-sm">library_add</span>
									<span>Duplicate</span>
								</button>
							{/if}
							<button
								type="button"
								class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
								onclick={() => {
									contextMenu = null;
									openJsonModal('selection');
								}}
							>
								<span class="material-symbols-outlined text-sm">data_object</span>
								<span>View / Edit JSON</span>
							</button>
							{#if targetNode?.type !== 'start'}
								<div class="h-px bg-outline-variant/20 my-1"></div>
								<button
									type="button"
									class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-error/15 text-error font-semibold flex items-center gap-2"
									onclick={() => {
										contextMenu = null;
										deleteSelectedNodes();
									}}
								>
									<span class="material-symbols-outlined text-sm">delete</span>
									<span>Delete</span>
								</button>
							{/if}
						{:else}
							<button
								type="button"
								class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-primary/15 text-primary font-semibold flex items-center gap-2"
								onclick={() => {
									const gx = contextMenu!.kind === 'canvas' ? contextMenu!.graphX : 200;
									const gy = contextMenu!.kind === 'canvas' ? contextMenu!.graphY : 200;
									contextMenu = null;
									openQuickAdd({ mode: 'canvas', graphX: gx, graphY: gy });
								}}
							>
								<span class="material-symbols-outlined text-sm">add_circle</span>
								<span>Add Node Here</span>
							</button>
							<button
								type="button"
								class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
								onclick={() => {
									contextMenu = null;
									pasteNodes();
								}}
							>
								<span class="material-symbols-outlined text-sm">content_paste</span>
								<span>Paste JSON</span>
							</button>
							<button
								type="button"
								class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-on-surface flex items-center gap-2"
								onclick={() => {
									contextMenu = null;
									fitView();
								}}
							>
								<span class="material-symbols-outlined text-sm">fit_screen</span>
								<span>Fit View</span>
							</button>
							<button
								type="button"
								class="w-full text-left px-2.5 py-1.5 rounded-xl hover:bg-surface-container-high text-tertiary font-semibold flex items-center gap-2"
								onclick={() => {
									contextMenu = null;
									handleAutoLayout();
								}}
							>
								<span class="material-symbols-outlined text-sm">auto_fix_high</span>
								<span>Auto Layout</span>
							</button>
						{/if}
					</div>
				{/if}

				<!-- Multi-Select Floating Action Pill (outside <main> canvas events) -->
				{#if selectedNodeIds.size > 1}
					<div class="absolute top-4 left-1/2 -translate-x-1/2 bg-surface-container-high/95 backdrop-blur border border-primary/40 rounded-2xl px-4 py-2 flex items-center gap-3 text-xs shadow-2xl z-30 animate-fade-in">
						<div class="flex items-center gap-1.5 font-bold text-primary">
							<span class="material-symbols-outlined text-base">check_box</span>
							<span>{selectedNodeIds.size} selected</span>
						</div>

						<div class="h-4 w-px bg-outline-variant/30"></div>

						<button
							class="px-2.5 py-1 rounded-lg bg-surface-container hover:bg-surface-container-highest text-on-surface font-semibold flex items-center gap-1 transition-colors"
							onclick={() => copySelectedNodes()}
							title="Copy selected as JSON (Ctrl+C)"
						>
							<span class="material-symbols-outlined text-sm">content_copy</span>
							<span>Copy</span>
						</button>

						<button
							class="px-2.5 py-1 rounded-lg bg-surface-container hover:bg-surface-container-highest text-on-surface font-semibold flex items-center gap-1 transition-colors"
							onclick={() => cutSelectedNodes()}
							title="Cut selected (Ctrl+X)"
						>
							<span class="material-symbols-outlined text-sm">content_cut</span>
							<span>Cut</span>
						</button>

						<button
							class="px-2.5 py-1 rounded-lg bg-surface-container hover:bg-surface-container-highest text-on-surface font-semibold flex items-center gap-1 transition-colors"
							onclick={() => openJsonModal('selection')}
							title="View or copy selection JSON"
						>
							<span class="material-symbols-outlined text-sm">data_object</span>
							<span>JSON</span>
						</button>

						<button
							class="px-2.5 py-1 rounded-lg bg-surface-container hover:bg-surface-container-highest text-on-surface font-semibold flex items-center gap-1 transition-colors"
							onclick={duplicateSelectedNodes}
							title="Duplicate selected (Ctrl+D)"
						>
							<span class="material-symbols-outlined text-sm">library_add</span>
							<span>Duplicate</span>
						</button>

						<button
							class="px-2.5 py-1 rounded-lg bg-tertiary/20 hover:bg-tertiary/30 text-tertiary font-semibold flex items-center gap-1 transition-colors"
							onclick={handleAutoLayout}
							title="Arrange selected (Shift+L)"
						>
							<span class="material-symbols-outlined text-sm">auto_fix_high</span>
							<span>Arrange</span>
						</button>

						<button
							class="px-2.5 py-1 rounded-lg bg-error/15 hover:bg-error/25 text-error font-semibold flex items-center gap-1 transition-colors"
							onclick={deleteSelectedNodes}
							title="Delete selected (Del)"
						>
							<span class="material-symbols-outlined text-sm">delete</span>
							<span>Delete</span>
						</button>

						<button
							class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-on-surface transition-colors"
							onclick={() => (selectedNodeIds = new Set())}
							title="Clear selection (Esc)"
						>
							<span class="material-symbols-outlined text-base">close</span>
						</button>
					</div>
				{/if}

				<!-- Floating Studio Toast -->
				{#if studioToast}
					<div class="absolute bottom-16 left-4 bg-surface-container-highest/95 border border-primary/40 text-on-surface text-xs font-semibold px-3.5 py-2 rounded-xl shadow-2xl z-30 flex items-center gap-2 animate-fade-in">
						<span class="material-symbols-outlined text-sm text-primary">check_circle</span>
						<span>{studioToast}</span>
					</div>
				{/if}

				<!-- Quick-Add (+) Searchable Popover (completely isolated outside <main> canvas events) -->
				{#if quickAddTarget}
					{@const popWidth = 320}
					{@const popMaxHeight = 400}
					{@const rawScreenX = panX + quickAddTarget.graphX * zoom}
					{@const rawScreenY = panY + quickAddTarget.graphY * zoom}
					{@const cWidth = canvasElement ? canvasElement.clientWidth : 1000}
					{@const cHeight = canvasElement ? canvasElement.clientHeight : 700}
					{@const preferredY = rawScreenY + popMaxHeight > cHeight - 16 && rawScreenY - popMaxHeight > 16 ? rawScreenY - popMaxHeight - 12 : rawScreenY}
					{@const popX = Math.max(12, Math.min(rawScreenX + quickAddDragOffset.x, cWidth - popWidth - 12))}
					{@const popY = Math.max(12, Math.min(preferredY + quickAddDragOffset.y, cHeight - 120))}
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<div
						class="quick-add-popover absolute w-80 bg-surface-container-low/95 backdrop-blur-md border border-primary/40 rounded-2xl shadow-2xl z-40 overflow-hidden flex flex-col animate-fade-in"
						style="left: {popX}px; top: {popY}px; max-height: {Math.min(popMaxHeight, cHeight - 24)}px;"
						onmousedown={(e) => e.stopPropagation()}
						onwheel={(e) => e.stopPropagation()}
					>
						<!-- Draggable Header Bar -->
						<div
							class="px-3 py-2 border-b border-outline-variant/20 bg-surface-container-high/70 flex items-center justify-between gap-2 cursor-grab active:cursor-grabbing select-none"
							onmousedown={startQuickAddDrag}
							title="Drag to move popover"
						>
							<div class="flex items-center gap-1.5 text-[11px] font-bold text-on-surface">
								<span class="material-symbols-outlined text-sm text-on-surface-variant">drag_indicator</span>
								<span class="material-symbols-outlined text-sm text-primary">add_circle</span>
								<span>
									{quickAddTarget.mode === 'edge'
										? 'Insert Node on Connection'
										: quickAddTarget.mode === 'port'
											? 'Quick-Add Next Node'
											: 'Add Node to Canvas'}
								</span>
							</div>
							<button
								type="button"
								class="w-5 h-5 rounded-md hover:bg-surface-container-highest text-on-surface-variant hover:text-on-surface flex items-center justify-center text-xs"
								onclick={() => (quickAddTarget = null)}
								title="Close (Esc)"
							>
								✕
							</button>
						</div>

						<!-- Search Bar -->
						<div class="px-2.5 py-2 border-b border-outline-variant/15 flex items-center gap-2 bg-surface-container">
							<span class="material-symbols-outlined text-base text-on-surface-variant">search</span>
							<input
								bind:this={quickAddInputEl}
								bind:value={quickAddSearch}
								oninput={() => (quickAddIndex = 0)}
								onkeydown={(e) => {
									if (e.key === 'Escape') {
										e.preventDefault();
										quickAddTarget = null;
									} else if (e.key === 'ArrowDown') {
										e.preventDefault();
										if (quickAddItems.length > 0) {
											quickAddIndex = (quickAddIndex + 1) % quickAddItems.length;
											scrollQuickAddOptionIntoView(quickAddIndex);
										}
									} else if (e.key === 'ArrowUp') {
										e.preventDefault();
										if (quickAddItems.length > 0) {
											quickAddIndex = (quickAddIndex - 1 + quickAddItems.length) % quickAddItems.length;
											scrollQuickAddOptionIntoView(quickAddIndex);
										}
									} else if (e.key === 'Enter') {
										e.preventDefault();
										const picked = quickAddItems[quickAddIndex] ?? quickAddItems[0];
										if (picked) confirmQuickAdd(picked);
									}
								}}
								placeholder="Type exercise, rest, condition..."
								class="flex-1 bg-transparent text-xs text-on-surface placeholder:text-on-surface-variant/60 focus:outline-none"
							/>
							{#if quickAddSearch}
								<button
									type="button"
									class="text-[10px] text-on-surface-variant hover:text-on-surface px-1"
									onclick={() => {
										quickAddSearch = '';
										quickAddIndex = 0;
										quickAddInputEl?.focus();
									}}
									title="Clear search"
								>
									Clear
								</button>
							{/if}
						</div>

						<!-- Category Filter Pills -->
						<div class="px-2 py-1.5 border-b border-outline-variant/15 flex items-center gap-1 bg-surface-container/60">
							{#each [
								{ id: 'all', label: 'All' },
								{ id: 'structural', label: 'Structure' },
								{ id: 'flow', label: 'Flow' },
								{ id: 'progression', label: 'Progression' }
							] as tab (tab.id)}
								<button
									type="button"
									class="px-2 py-1 rounded-lg text-[10px] font-bold transition-colors {quickAddCategory === tab.id ? 'bg-primary/20 text-primary border border-primary/40' : 'text-on-surface-variant hover:bg-surface-container-high border border-transparent'}"
									onclick={() => {
										quickAddCategory = tab.id as typeof quickAddCategory;
										quickAddIndex = 0;
										quickAddListEl?.scrollTo({ top: 0 });
										quickAddInputEl?.focus();
									}}
								>
									{tab.label}
								</button>
							{/each}
						</div>

						<!-- Scrollable Items List -->
						<div
							bind:this={quickAddListEl}
							class="flex-1 min-h-0 max-h-64 overflow-y-auto overscroll-contain p-1.5 space-y-1"
							onwheel={(e) => e.stopPropagation()}
						>
							{#if quickAddItems.length === 0}
								<div class="px-3 py-6 text-center text-[11px] text-on-surface-variant">
									No matching nodes
								</div>
							{:else}
								{#each quickAddItems as item, idx (item.type)}
									{@const visual = getNodeVisual(item.type)}
									<button
										type="button"
										data-qa-index={idx}
										class="w-full text-left px-2.5 py-2 rounded-xl transition-colors flex items-start gap-2.5 {idx === quickAddIndex ? 'bg-primary/15 border border-primary/40' : 'hover:bg-surface-container-high border border-transparent'}"
										onmouseenter={() => (quickAddIndex = idx)}
										onclick={() => confirmQuickAdd(item)}
									>
										<span class="material-symbols-outlined text-base mt-0.5 shrink-0 {visual.badgeText}">{visual.icon}</span>
										<div class="min-w-0 flex-1">
											<div class="flex items-center justify-between gap-2">
												<span class="text-xs font-bold text-on-surface truncate">{item.label}</span>
												<span class="text-[9px] uppercase font-bold tracking-wider px-1.5 py-0.5 rounded shrink-0 {visual.badgeBg} {visual.badgeText}">
													{item.category}
												</span>
											</div>
											<div class="text-[10px] text-on-surface-variant line-clamp-1">{item.description}</div>
										</div>
									</button>
								{/each}
							{/if}
						</div>

						<!-- Footer Shortcut Hints -->
						<div class="px-3 py-1.5 border-t border-outline-variant/15 bg-surface-container/80 flex items-center justify-between text-[10px] text-on-surface-variant">
							<span>↑↓ Navigate • ↵ Add</span>
							<span>{quickAddItems.length} nodes</span>
						</div>
					</div>
				{/if}

				<!-- Floating Navigation & Zoom Bar -->
				<div class="absolute bottom-4 left-4 bg-surface-container-low/90 backdrop-blur border border-outline-variant/20 rounded-xl p-1.5 flex items-center space-x-2 text-xs shadow-xl z-20">
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface font-bold" onclick={zoomOutKeyboard} title="Zoom Out (-)">-</button>
					<span class="w-12 text-center text-on-surface font-mono">{Math.round(zoom * 100)}%</span>
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface font-bold" onclick={zoomInKeyboard} title="Zoom In (+)">+</button>
					<button class="px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface-variant text-[11px]" onclick={() => zoomAtCenter(1.0)} title="Zoom 100% (Ctrl+1)">100%</button>

					<div class="h-4 w-px bg-outline-variant/30"></div>

					<button
						class="flex items-center gap-1 px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface text-[11px] font-semibold"
						onclick={() => fitView()}
						title="Fit View (Ctrl+0)"
					>
						<span class="material-symbols-outlined text-sm">fit_screen</span>
						<span>Fit</span>
					</button>

					<button
						class="flex items-center gap-1 px-2.5 py-1 bg-tertiary/15 hover:bg-tertiary/25 border border-tertiary/30 rounded-lg text-tertiary text-[11px] font-bold"
						onclick={handleAutoLayout}
						title="Auto Layout (Shift+L)"
					>
						<span class="material-symbols-outlined text-sm">auto_fix_high</span>
						<span>Arrange</span>
					</button>

					<div class="h-4 w-px bg-outline-variant/30"></div>

					<button
						class="flex items-center gap-1 px-2.5 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface text-[11px] font-semibold"
						onclick={() => openJsonModal('paste')}
						title="Paste or Import Node JSON"
					>
						<span class="material-symbols-outlined text-sm">data_object</span>
						<span>Paste JSON</span>
					</button>

					<button
						class="flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] transition-colors {showMinimap ? 'bg-secondary/20 text-secondary border border-secondary/35' : 'bg-surface-container hover:bg-surface-container-high text-on-surface-variant hover:text-on-surface'}"
						onclick={() => (showMinimap = !showMinimap)}
						title="Toggle Minimap (M)"
					>
						<span class="material-symbols-outlined text-sm">map</span>
					</button>

					<button
						class="flex items-center gap-1 px-2 py-1 bg-surface-container hover:bg-surface-container-high rounded-lg text-on-surface-variant hover:text-on-surface text-[11px]"
						onclick={() => (showShortcutsModal = true)}
						title="Keyboard Shortcuts (?)"
					>
						<span class="material-symbols-outlined text-sm">keyboard</span>
					</button>
				</div>

				{#if showMinimap}
					<GraphMinimap
						nodes={graph.nodes}
						{selectedNodeIds}
						{collapsedDayIds}
						{panX}
						{panY}
						{zoom}
						canvasWidth={canvasElement ? canvasElement.clientWidth : 1000}
						canvasHeight={canvasElement ? canvasElement.clientHeight : 700}
						{getNodeWidth}
						{getNodeHeight}
						onPanTo={(nx, ny) => {
							panX = nx;
							panY = ny;
						}}
						onClose={() => (showMinimap = false)}
					/>
				{/if}
			</div>

			<!-- Right Node Properties Drawer with RepEngine Forms -->
			{#if selectedNode}
				<!-- svelte-ignore a11y_no_static_element_interactions -->
				<aside
					class="w-80 bg-surface-container-low border-l border-outline-variant/20 p-5 overflow-y-auto z-10 flex flex-col"
					onfocusin={() => {
						if (!inspectorFocusSnapshot) {
							inspectorFocusSnapshot = $state.snapshot(graph) as WorkflowGraph;
							inspectorFocusSnapshotJson = JSON.stringify(inspectorFocusSnapshot);
						}
					}}
					oninput={() => {
						editRevision += 1;
					}}
					onchange={() => {
						editRevision += 1;
					}}
					onfocusout={(e) => {
						const nextTarget = e.relatedTarget as Node | null;
						if (nextTarget && e.currentTarget.contains(nextTarget)) return;
						if (inspectorFocusSnapshot && inspectorFocusSnapshotJson) {
							const currentJson = JSON.stringify($state.snapshot(graph));
							if (currentJson !== inspectorFocusSnapshotJson) {
								historyStack = pushHistory(historyStack, inspectorFocusSnapshot, 'Edit properties');
							}
						}
						inspectorFocusSnapshot = null;
						inspectorFocusSnapshotJson = null;
					}}
				>
					<div class="flex items-center justify-between pb-3 border-b border-outline-variant/20 mb-4">
						<div class="flex items-center gap-2">
							<span class="material-symbols-outlined text-primary text-lg">tune</span>
							<h3 class="font-headline font-bold text-sm text-on-surface">Properties</h3>
						</div>
						<div class="flex items-center gap-1">
							{#if selectedMoveStatus.canMoveUp || selectedMoveStatus.canMoveDown}
								<button
									type="button"
									class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-on-surface disabled:opacity-30 transition-colors"
									disabled={!selectedMoveStatus.canMoveUp}
									title="Move Up in Day"
									onclick={() => selectedNode && reorderNodeInDay(selectedNode.id, 'up')}
								>
									<span class="material-symbols-outlined text-base">arrow_upward</span>
								</button>
								<button
									type="button"
									class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-on-surface disabled:opacity-30 transition-colors"
									disabled={!selectedMoveStatus.canMoveDown}
									title="Move Down in Day"
									onclick={() => selectedNode && reorderNodeInDay(selectedNode.id, 'down')}
								>
									<span class="material-symbols-outlined text-base">arrow_downward</span>
								</button>
							{/if}
							{#if selectedNode.type !== 'start'}
								<button
									type="button"
									class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-primary transition-colors"
									title="Copy Node JSON (Ctrl+C)"
									onclick={() => copySelectedNodes()}
								>
									<span class="material-symbols-outlined text-base">content_copy</span>
								</button>
							{/if}
							<button
								type="button"
								class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-secondary transition-colors"
								title="View / Edit Node JSON"
								onclick={() => openJsonModal('selection')}
							>
								<span class="material-symbols-outlined text-base">data_object</span>
							</button>
							<button
								type="button"
								class="p-1 rounded-lg hover:bg-surface-container text-on-surface-variant hover:text-on-surface text-base leading-none"
								onclick={() => (selectedNodeIds = new Set())}
							>
								✕
							</button>
						</div>
					</div>

					<div class="space-y-4 text-xs">
						{#snippet progressionPresetCard()}
							<div class="rounded-2xl bg-surface-container border border-outline-variant/30 overflow-hidden">
								<button
									type="button"
									class="w-full px-3 py-2.5 flex items-center justify-between gap-2 text-left hover:bg-surface-container-high/70 transition-colors"
									onclick={() => (presetExpanded = !presetExpanded)}
								>
									<div class="flex items-center gap-2">
										<span class="material-symbols-outlined text-base text-tertiary">trending_up</span>
										<span class="font-bold text-on-surface text-xs">Quick Progression Rule</span>
									</div>
									<div class="flex items-center gap-1.5">
										<span class="text-[9px] font-black uppercase tracking-wider px-1.5 py-0.5 rounded bg-tertiary/15 text-tertiary">1-Click</span>
										<span class="material-symbols-outlined text-sm text-on-surface-variant">{presetExpanded ? 'expand_less' : 'expand_more'}</span>
									</div>
								</button>

								{#if presetExpanded}
									<div class="p-3 pt-2 border-t border-outline-variant/20 space-y-3">
										<div class="grid grid-cols-2 gap-1.5">
											{#each [
												{ id: 'linear', label: 'Linear' },
												{ id: 'double', label: 'Double' },
												{ id: 'gzclp', label: 'GZCLP' },
												{ id: 'amrap', label: 'AMRAP' }
											] as option (option.id)}
												<button
													type="button"
													class="px-2 py-1.5 rounded-xl text-[11px] font-bold border transition-colors {presetKind === option.id ? 'bg-primary/20 border-primary text-primary' : 'bg-surface-container-high border-outline-variant/20 text-on-surface-variant hover:text-on-surface'}"
													onclick={() => (presetKind = option.id as ProgressionPresetKind)}
												>
													{option.label}
												</button>
											{/each}
										</div>

										<div class="grid grid-cols-2 gap-2">
											<div>
												<span class="text-[10px] text-on-surface-variant block mb-1">Increment (kg)</span>
												<input
													type="number"
													step="0.5"
													bind:value={presetIncrement}
													class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface font-semibold"
												/>
											</div>
											<div>
												<span class="text-[10px] text-on-surface-variant block mb-1">Max Load Cap (kg, 0=none)</span>
												<input
													type="number"
													step="0.5"
													bind:value={presetMaxLoad}
													class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface"
												/>
											</div>
										</div>

										{#if presetKind === 'double'}
											<div class="grid grid-cols-2 gap-2">
												<div>
													<span class="text-[10px] text-on-surface-variant block mb-1">Min Reps</span>
													<input
														type="number"
														bind:value={presetMinReps}
														class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface"
													/>
												</div>
												<div>
													<span class="text-[10px] text-on-surface-variant block mb-1">Max Reps</span>
													<input
														type="number"
														bind:value={presetMaxReps}
														class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface"
													/>
												</div>
											</div>
										{:else if presetKind === 'gzclp'}
											<div>
												<span class="text-[10px] text-on-surface-variant block mb-1">Stage Sequence on Fail</span>
												<input
													type="text"
													bind:value={presetFailSequence}
													class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface font-mono text-[11px]"
													placeholder="3x5+ -> 5x3+ -> 6x2+"
												/>
											</div>
										{:else if presetKind === 'amrap'}
											<div>
												<span class="text-[10px] text-on-surface-variant block mb-1">AMRAP Reps Threshold</span>
												<input
													type="number"
													bind:value={presetAmrapThreshold}
													class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1.5 text-on-surface font-semibold"
												/>
											</div>
										{/if}

										<div class="text-[10px] text-on-surface-variant leading-relaxed">
											{#if presetKind === 'linear'}
												Creates <span class="text-warning font-semibold">ifFailed</span> → pass: <span class="text-success font-semibold">+{presetIncrement}kg</span> / fail: hold → <span class="text-secondary font-semibold">merge</span>{presetMaxLoad > 0 ? ' (+ cap milestone)' : ''}.
											{:else if presetKind === 'double'}
												Sets {presetMinReps}–{presetMaxReps} rep range &amp; wires <span class="text-warning font-semibold">ifFailed</span> → pass: <span class="text-success font-semibold">+{presetIncrement}kg</span> → <span class="text-secondary font-semibold">merge</span>.
											{:else if presetKind === 'gzclp'}
												Wires <span class="text-warning font-semibold">ifFailed</span> → pass: <span class="text-success font-semibold">+{presetIncrement}kg</span> / fail: <span class="text-tertiary font-semibold">changeStage</span> → <span class="text-secondary font-semibold">merge</span>.
											{:else}
												Wires <span class="text-warning font-semibold">ifCondition</span> (AMRAP ≥ {presetAmrapThreshold}) → <span class="text-success font-semibold">+{presetIncrement}kg</span> → <span class="text-secondary font-semibold">merge</span>.
											{/if}
										</div>

										<label class="flex items-center gap-2 text-[11px] text-on-surface-variant cursor-pointer">
											<input
												type="checkbox"
												bind:checked={presetReplaceDownstream}
												class="rounded border-outline-variant/40 bg-surface-container-high text-primary focus:ring-primary"
											/>
											<span>Replace existing progression nodes</span>
										</label>

										<button
											type="button"
											class="w-full py-2 rounded-xl bg-primary text-on-primary font-bold text-xs hover:brightness-110 transition-all shadow-sm"
											onclick={applyPresetToSelectedNode}
										>
											Apply Preset to Graph
										</button>
									</div>
								{/if}
							</div>
						{/snippet}
						<datalist id="graph-exercise-names">
							{#each exerciseNameSuggestions as suggestion}
								<option value={suggestion}></option>
							{/each}
						</datalist>

						{#snippet exerciseSelector(label: string, nameKey: string, slugKey: string, isTimed: boolean)}
							<ExerciseCombobox
								{label}
								exerciseName={String(selectedNode?.data?.[nameKey] ?? '')}
								exerciseSlug={selectedNode?.data?.[slugKey] ? String(selectedNode.data[slugKey]) : undefined}
								{isTimed}
								onSelect={(picked) => {
									if (!selectedNode) return;
									recordHistory(`Change ${label.toLowerCase()}`);
									selectedNode.data[nameKey] = picked.name;
									selectedNode.data[slugKey] = picked.slug;
									if (isTimed && picked.defaultDuration && !selectedNode.data.duration) {
										selectedNode.data.duration = picked.defaultDuration;
									}
								}}
								onOpenDemo={(name, slug) => openExerciseDemo(name, slug)}
							/>
						{/snippet}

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
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Estimated Duration (min)</span>
								<input type="number" bind:value={selectedNode.data.estimated_minutes} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>

						{:else if selectedNode.type === 'exerciseBlock' || selectedNode.type === 'exercise'}
							{@render exerciseSelector('Exercise', 'exercise_name', 'exercise_slug', false)}
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Sets</span>
									<input type="number" bind:value={selectedNode.data.sets} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Reps (e.g. 5 or 8-12)</span>
									<input type="text" bind:value={selectedNode.data.reps} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Target Load (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.target_load} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-primary font-bold focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Rest Seconds</span>
									<input type="number" bind:value={selectedNode.data.rest_seconds} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
							</div>
							{@render progressionPresetCard()}

						{:else if selectedNode.type === 'exercise_timed'}
							{@render exerciseSelector('Timed Exercise', 'exercise_name', 'exercise_slug', true)}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Duration (seconds)</span>
								<input type="number" bind:value={selectedNode.data.duration} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Notes</span>
								<textarea rows="3" bind:value={selectedNode.data.notes} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary"></textarea>
							</div>

						{:else if selectedNode.type === 'rest'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Rest Duration (seconds)</span>
								<input
									type="number"
									value={selectedNode.data.duration_seconds ?? selectedNode.data.duration ?? selectedNode.data.rest_seconds ?? 90}
									oninput={(e) => {
										const sec = Number((e.currentTarget as HTMLInputElement).value) || 0;
										selectedNode.data.duration_seconds = sec;
										selectedNode.data.duration = sec;
										selectedNode.data.rest_seconds = sec;
									}}
									class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold"
								/>
							</div>

						{:else if selectedNode.type === 'superset'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Superset Title</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Sets</span>
									<input type="number" bind:value={selectedNode.data.sets} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Rest (sec)</span>
									<input type="number" bind:value={selectedNode.data.rest_seconds} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
								</div>
							</div>
							<div class="p-2.5 rounded-xl bg-surface-container border border-outline-variant/20 space-y-2">
								<div class="text-[10px] font-bold uppercase tracking-wider text-primary">Exercise A</div>
								{@render exerciseSelector('Select A', 'exercise_a_name', 'exercise_a_slug', false)}
								<div class="grid grid-cols-2 gap-1.5">
									<input type="text" bind:value={selectedNode.data.reps_a} placeholder="5-8" title="Reps A" class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1 text-on-surface" />
									<input type="number" step="0.5" bind:value={selectedNode.data.start_load_a} placeholder="kg" title="Load A" class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1 text-primary font-bold" />
								</div>
							</div>
							<div class="p-2.5 rounded-xl bg-surface-container border border-outline-variant/20 space-y-2">
								<div class="text-[10px] font-bold uppercase tracking-wider text-secondary">Exercise B</div>
								{@render exerciseSelector('Select B', 'exercise_b_name', 'exercise_b_slug', false)}
								<div class="grid grid-cols-2 gap-1.5">
									<input type="text" bind:value={selectedNode.data.reps_b} placeholder="5-8" title="Reps B" class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1 text-on-surface" />
									<input type="number" step="0.5" bind:value={selectedNode.data.start_load_b} placeholder="kg" title="Load B" class="w-full bg-surface-container-high border border-outline-variant/30 rounded-lg px-2 py-1 text-primary font-bold" />
								</div>
							</div>
							{@render progressionPresetCard()}

						{:else if selectedNode.type === 'ifCondition'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Condition Label</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="Deadlift >= 72kg?" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Left Operand</span>
								<input type="text" bind:value={selectedNode.data.left_operand} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="signal.rpe" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Operator</span>
								<select bind:value={selectedNode.data.operator} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary">
									<option value="==">== (Equal)</option>
									<option value="!=">!= (Not Equal)</option>
									<option value=">">&gt; (Greater than)</option>
									<option value=">=">&gt;= (Greater or Equal)</option>
									<option value="<">&lt; (Less than)</option>
									<option value="<=">&lt;= (Less or Equal)</option>
								</select>
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Right Operand</span>
								<input type="text" bind:value={selectedNode.data.right_operand} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="8.5" />
							</div>

						{:else if selectedNode.type === 'ifFailed'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Question Label</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="Hit target reps?" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name (optional)</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="Deadlift" />
							</div>

						{:else if selectedNode.type === 'switchCase'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Label</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Variable Key</span>
								<input type="text" bind:value={selectedNode.data.variable_key} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="stage" />
							</div>

						{:else if selectedNode.type === 'milestone'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Milestone Title</span>
								<input type="text" bind:value={selectedNode.data.title} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Description</span>
								<textarea rows="3" bind:value={selectedNode.data.description} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary"></textarea>
							</div>

						{:else if selectedNode.type === 'merge'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Merge Label</span>
								<input type="text" bind:value={selectedNode.data.name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="Continue" />
							</div>

						{:else if selectedNode.type === 'adjustWeight'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Target Exercise Name</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Weight Delta (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.delta} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-success font-bold focus:border-primary" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Equipment Cap (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.equipment_cap} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-warning font-bold focus:border-primary" placeholder="72" />
								</div>
							</div>

						{:else if selectedNode.type === 'adjustTM'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Lift Name</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.lift_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">TM Delta (kg)</span>
								<input type="number" step="0.5" bind:value={selectedNode.data.delta} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-success font-bold focus:border-primary" />
							</div>

						{:else if selectedNode.type === 'changeStage'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-bold" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">New Stage</span>
								<input type="text" bind:value={selectedNode.data.new_stage} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="stage_2" />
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

						{:else if selectedNode.type === 'waveLoad'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Base Variable</span>
								<input type="text" bind:value={selectedNode.data.base_variable} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="tm_bench" />
							</div>
							<div class="grid grid-cols-2 gap-2">
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Percentage (%)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.percentage} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-tertiary font-bold focus:border-primary" placeholder="85" />
								</div>
								<div>
									<span class="text-on-surface-variant block mb-1 font-medium">Round To (kg)</span>
									<input type="number" step="0.5" bind:value={selectedNode.data.round_to} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="2.5" />
								</div>
							</div>

						{:else if selectedNode.type === 'deload'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name (or "all")</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="all" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Reduction (%)</span>
								<input type="number" step="1" bind:value={selectedNode.data.reduction_percentage} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-tertiary font-bold focus:border-primary" placeholder="15" />
							</div>

						{:else if selectedNode.type === 'testMax'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Exercise Name</span>
								<input type="text" list="graph-exercise-names" bind:value={selectedNode.data.exercise_name} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">1RM Formula</span>
								<select bind:value={selectedNode.data.formula} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary">
									<option value="epley">Epley</option>
									<option value="brzycki">Brzycki</option>
								</select>
							</div>

						{:else if selectedNode.type === 'dayEnd'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Label</span>
								<input type="text" bind:value={selectedNode.data.label} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary" placeholder="Day Complete" />
							</div>
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Next Day ID</span>
								<input type="text" bind:value={selectedNode.data.next_day_id} class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-on-surface focus:border-primary font-mono" placeholder="day_2" />
							</div>

						{:else if selectedNode.type === 'start'}
							<div>
								<span class="text-on-surface-variant block mb-1 font-medium">Barbell Plate Cap (kg)</span>
								<input
									type="number"
									step="0.5"
									value={selectedNode.data.equipment_caps?.barbell ?? 72}
									oninput={(e) => {
										const cap = Number((e.currentTarget as HTMLInputElement).value) || 0;
										selectedNode.data.equipment_caps = { ...(selectedNode.data.equipment_caps || {}), barbell: cap };
									}}
									class="w-full bg-surface-container-high border border-outline-variant/30 rounded-xl px-3 py-2 text-warning font-bold focus:border-primary"
								/>
							</div>
						{/if}
					</div>
				</aside>
			{/if}
		</div>
	{:else}
		<WorkoutPreview {workflowId} {graph} onOpenDemo={openExerciseDemo} />
	{/if}

	<!-- Node / Clipboard JSON Modal -->
	{#if jsonModalOpen}
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div
			class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
			role="presentation"
			onclick={(e) => {
				if (e.target === e.currentTarget) jsonModalOpen = false;
			}}
		>
			<div
				role="dialog"
				aria-modal="true"
				class="w-full max-w-2xl bg-surface-container-low border border-outline-variant/30 rounded-3xl p-6 shadow-2xl space-y-4 animate-fade-in text-on-surface"
			>
				<div class="flex items-center justify-between pb-3 border-b border-outline-variant/20">
					<div class="flex items-center gap-2.5">
						<span class="material-symbols-outlined text-secondary text-2xl">data_object</span>
						<div>
							<h3 class="font-headline font-bold text-base">
								{jsonModalMode === 'selection' ? 'Selection JSON Inspector' : 'Paste Node / Subgraph JSON'}
							</h3>
							<p class="text-xs text-on-surface-variant">
								{jsonModalMode === 'selection'
									? 'Inspect, copy, or edit JSON for the currently selected node(s).'
									: 'Paste a RepEngine clipboard bundle or single node JSON to insert onto the canvas.'}
							</p>
						</div>
					</div>
					<button
						type="button"
						class="w-8 h-8 rounded-full bg-surface-container hover:bg-surface-container-high flex items-center justify-center text-on-surface-variant hover:text-on-surface transition-colors"
						onclick={() => (jsonModalOpen = false)}
					>
						✕
					</button>
				</div>

				<textarea
					bind:value={jsonModalText}
					rows="14"
					spellcheck="false"
					placeholder={`{\n  "kind": "repengine-graph-selection",\n  "nodes": [...]\n}`}
					class="w-full bg-surface-container-highest border border-outline-variant/30 rounded-2xl p-3 font-mono text-xs text-on-surface focus:border-primary focus:outline-none"
				></textarea>

				{#if jsonModalError}
					<div class="p-2.5 rounded-xl bg-error/15 border border-error/30 text-error text-xs">
						{jsonModalError}
					</div>
				{/if}

				<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
					<button
						type="button"
						class="px-3.5 py-2 rounded-xl bg-surface-container hover:bg-surface-container-high border border-outline-variant/30 text-xs font-semibold text-on-surface flex items-center gap-1.5"
						onclick={async () => {
							try {
								await navigator.clipboard.writeText(jsonModalText);
								showToast('Copied JSON to clipboard');
							} catch {
								showToast('Copy JSON failed — select text manually');
							}
						}}
					>
						<span class="material-symbols-outlined text-sm">content_copy</span>
						<span>Copy JSON</span>
					</button>

					<div class="flex items-center gap-2">
						{#if jsonModalMode === 'selection' && selectedNode}
							<button
								type="button"
								class="px-3.5 py-2 rounded-xl bg-secondary/15 hover:bg-secondary/25 border border-secondary/30 text-secondary text-xs font-bold transition-colors"
								onclick={applyJsonModalUpdateSelected}
							>
								Update Selected
							</button>
						{/if}
						<button
							type="button"
							class="px-4 py-2 rounded-xl bg-primary text-on-primary text-xs font-bold hover:brightness-110 transition-all"
							onclick={applyJsonModalPaste}
						>
							Paste as New
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Keyboard Shortcuts Help Modal -->
	{#if showShortcutsModal}
		<div
			class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4"
			onclick={(e) => {
				if (e.target === e.currentTarget) showShortcutsModal = false;
			}}
		>
			<div class="w-full max-w-lg bg-surface-container-low border border-outline-variant/30 rounded-3xl p-6 shadow-2xl space-y-5 animate-fade-in text-on-surface">
				<div class="flex items-center justify-between pb-3 border-b border-outline-variant/20">
					<div class="flex items-center gap-2.5">
						<span class="material-symbols-outlined text-primary text-2xl">keyboard</span>
						<div>
							<h3 class="font-headline font-bold text-base">Keyboard Shortcuts & Gestures</h3>
							<p class="text-xs text-on-surface-variant">Productivity and full canvas control</p>
						</div>
					</div>
					<button
						class="w-8 h-8 rounded-full bg-surface-container hover:bg-surface-container-high flex items-center justify-center text-on-surface-variant hover:text-on-surface transition-colors"
						onclick={() => (showShortcutsModal = false)}
					>
						✕
					</button>
				</div>

				<div class="grid grid-cols-2 gap-4 text-xs">
					<div class="space-y-2">
						<h4 class="text-[11px] font-bold text-primary uppercase tracking-wider">Navigation & Zoom</h4>
						<div class="space-y-1.5">
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Zoom In / Out</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-tertiary">+ / - or Scroll</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Fit to screen</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-tertiary">Ctrl + 0</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Zoom 100%</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-tertiary">Ctrl + 1</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Pan canvas (Hand)</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-tertiary">Space + Drag</span>
							</div>
						</div>
					</div>

					<div class="space-y-2">
						<h4 class="text-[11px] font-bold text-secondary uppercase tracking-wider">Selection & Layout</h4>
						<div class="space-y-1.5">
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Box Selection</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Drag background</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Multi-select</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Shift + Click</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Select all</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Ctrl + A</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Auto Layout</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Shift + L</span>
							</div>
						</div>
					</div>

					<div class="col-span-2 space-y-2 pt-2 border-t border-outline-variant/20">
						<h4 class="text-[11px] font-bold text-tertiary uppercase tracking-wider">Editing & Quick-Add</h4>
						<div class="grid grid-cols-2 gap-2">
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Quick-Add Next Node</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-primary">Tab / /</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Duplicate</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-on-surface">Ctrl + D</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Copy / Cut / Paste</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-on-surface">Ctrl+C / X / V</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Undo / Redo</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Ctrl+Z / Shift+Z</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Move in Day</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-secondary">Alt + ↑ / ↓</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Toggle Minimap</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-tertiary">M</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Add Next in Outline</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-primary">Ctrl + Enter</span>
							</div>
							<div class="flex items-center justify-between p-2 rounded-xl bg-surface-container">
								<span>Delete</span>
								<span class="font-mono bg-surface-container-highest px-1.5 py-0.5 rounded text-[11px] text-error">Delete / Backspace</span>
							</div>
						</div>
					</div>
				</div>

				<div class="pt-2 text-right">
					<button
						class="px-4 py-2 rounded-xl bg-primary text-on-primary text-xs font-bold hover:brightness-110 transition-all"
						onclick={() => (showShortcutsModal = false)}
					>
						Got it
					</button>
				</div>
			</div>
		</div>
	{/if}

	<ExerciseDemoModal
		open={demoModalState.open}
		exerciseName={demoModalState.name}
		exerciseSlug={demoModalState.slug}
		onclose={() => (demoModalState = { ...demoModalState, open: false })}
	/>
</div>
