import { autoLayoutGraph, clonePlain } from './autoLayout.ts';
import {
	instantiateClipboardPayload,
	serializeSelectionToClipboard,
	type GraphClipboardPayload
} from './clipboard.ts';
import { applyProgressionPresetToGraph } from './progressionPresets.ts';
import type { Position, WorkflowGraph } from './types.ts';

export const CUSTOM_SNIPPETS_STORAGE_KEY = 'repengine.studio.custom_snippets.v1';

export interface GraphSnippet {
	id: string;
	name: string;
	description: string;
	category: 'builtin' | 'custom';
	payload: GraphClipboardPayload;
}

function buildBuiltinPayload(
	seedGraph: WorkflowGraph,
	targetNodeId: string,
	presetConfig: Parameters<typeof applyProgressionPresetToGraph>[2]
): GraphClipboardPayload {
	const { graph: withPreset } = applyProgressionPresetToGraph(seedGraph, targetNodeId, presetConfig);
	const allIds = new Set(withPreset.nodes.map((n) => n.id));
	return serializeSelectionToClipboard(withPreset, allIds).payload;
}

export const BUILTIN_SNIPPETS: GraphSnippet[] = [
	{
		id: 'builtin_warmup_double_compound',
		name: 'Warmup + Compound + Double Progression',
		description: 'Warmup ramp (50%/70%) into main compound lift with 5-8 double progression.',
		category: 'builtin',
		payload: (() => {
			const base: WorkflowGraph = {
				version: '2.0',
				name: 'Warmup Double',
				nodes: [
					{
						id: 'wu',
						type: 'warmupSets',
						position: { x: 0, y: 0 },
						data: {
							sets_distribution: [
								{ pct: 50, reps: 5 },
								{ pct: 70, reps: 3 }
							]
						}
					},
					{
						id: 'ex',
						type: 'exerciseBlock',
						position: { x: 0, y: 150 },
						data: {
							exercise_name: 'Barbell Squat',
							exercise_slug: 'barbell_squat',
							sets: 3,
							reps: '5-8',
							target_load: 60,
							load_unit: 'kg',
							rest_seconds: 180
						}
					}
				],
				edges: [
					{
						id: 'e_wu_ex',
						source: 'wu',
						target: 'ex',
						sourceHandle: 'output',
						targetHandle: 'input'
					}
				]
			};
			return buildBuiltinPayload(base, 'ex', {
				kind: 'double',
				increment: 2.5,
				minReps: 5,
				maxReps: 8
			});
		})()
	},
	{
		id: 'builtin_gzclp_t1',
		name: 'GZCLP Tier 1 (3x5+ -> 5x3+ -> 6x2+)',
		description: 'Heavy T1 compound with automatic GZCLP stage fallback on failure.',
		category: 'builtin',
		payload: (() => {
			const base: WorkflowGraph = {
				version: '2.0',
				name: 'GZCLP T1',
				nodes: [
					{
						id: 'ex',
						type: 'exerciseBlock',
						position: { x: 0, y: 0 },
						data: {
							exercise_name: 'Bench Press',
							exercise_slug: 'barbell_bench_press',
							tier: 'T1',
							sets: 3,
							reps: '5+',
							target_load: 50,
							load_unit: 'kg',
							rest_seconds: 180
						}
					}
				],
				edges: []
			};
			return buildBuiltinPayload(base, 'ex', {
				kind: 'gzclp',
				increment: 2.5,
				failSequence: '3x5+ -> 5x3+ -> 6x2+'
			});
		})()
	},
	{
		id: 'builtin_superset_double',
		name: 'Antagonist Superset + Double Progression',
		description: 'Paired antagonist superset (3x8-12) with automatic progression.',
		category: 'builtin',
		payload: (() => {
			const base: WorkflowGraph = {
				version: '2.0',
				name: 'Superset Double',
				nodes: [
					{
						id: 'ss',
						type: 'superset',
						position: { x: 0, y: 0 },
						data: {
							name: 'Push / Pull Superset',
							exercise_a_name: 'Ring Push-Up',
							exercise_a_slug: 'ring_push_up',
							exercise_b_name: 'Inverted Row',
							exercise_b_slug: 'inverted_row',
							sets: 3,
							reps_a: '8-12',
							reps_b: '8-12',
							start_load_a: 0,
							start_load_b: 0,
							load_unit_a: 'kg',
							load_unit_b: 'kg',
							rest_seconds: 90
						}
					}
				],
				edges: []
			};
			return buildBuiltinPayload(base, 'ss', {
				kind: 'double',
				increment: 2,
				minReps: 8,
				maxReps: 12
			});
		})()
	},
	{
		id: 'builtin_amrap_test',
		name: 'AMRAP Finisher + 1RM Test',
		description: 'AMRAP set feeding estimated 1RM calculation and threshold bump.',
		category: 'builtin',
		payload: (() => {
			const base: WorkflowGraph = {
				version: '2.0',
				name: 'AMRAP Test',
				nodes: [
					{
						id: 'ex',
						type: 'exerciseBlock',
						position: { x: 0, y: 0 },
						data: {
							exercise_name: 'Overhead Press (OHP)',
							exercise_slug: 'barbell_overhead_press',
							sets: 3,
							reps: '10+',
							target_load: 30,
							load_unit: 'kg',
							rest_seconds: 90
						}
					},
					{
						id: 'tm',
						type: 'testMax',
						position: { x: 0, y: 150 },
						data: {
							exercise_name: 'Overhead Press (OHP)',
							formula: 'epley'
						}
					}
				],
				edges: [
					{
						id: 'e_ex_tm',
						source: 'ex',
						target: 'tm',
						sourceHandle: 'output',
						targetHandle: 'input'
					}
				]
			};
			return buildBuiltinPayload(base, 'ex', {
				kind: 'amrap',
				increment: 2,
				amrapThreshold: 12
			});
		})()
	}
];

export function loadCustomSnippets(rawJson: string | null): GraphSnippet[] {
	if (!rawJson) return [];
	try {
		const parsed = JSON.parse(rawJson);
		if (!Array.isArray(parsed)) return [];
		return parsed.filter(
			(item): item is GraphSnippet =>
				item &&
				typeof item === 'object' &&
				typeof item.id === 'string' &&
				typeof item.name === 'string' &&
				item.payload &&
				Array.isArray(item.payload.nodes)
		);
	} catch {
		return [];
	}
}

export function saveSelectionAsSnippet(
	name: string,
	description: string,
	graph: WorkflowGraph,
	selectedIds: Set<string>,
	existing: GraphSnippet[]
): { snippets: GraphSnippet[]; created: GraphSnippet | null } {
	const cleanName = name.trim();
	if (!cleanName || selectedIds.size === 0) {
		return { snippets: existing, created: null };
	}
	const { payload, nodeCount } = serializeSelectionToClipboard(graph, selectedIds);
	if (nodeCount === 0) {
		return { snippets: existing, created: null };
	}

	const created: GraphSnippet = {
		id: `snippet_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
		name: cleanName,
		description: description.trim() || `${nodeCount} node${nodeCount > 1 ? 's' : ''} custom block`,
		category: 'custom',
		payload: clonePlain(payload)
	};

	return {
		snippets: [created, ...existing],
		created
	};
}

export function deleteCustomSnippet(id: string, existing: GraphSnippet[]): GraphSnippet[] {
	return existing.filter((s) => s.id !== id);
}

export function insertSnippetIntoGraph(
	snippet: GraphSnippet,
	inputGraph: WorkflowGraph,
	options?: {
		anchor?: Position;
		targetParentId?: string;
		connectFromNodeId?: string;
	}
): { graph: WorkflowGraph; newIds: Set<string> } {
	const graph = clonePlain(inputGraph);
	const { nodes: newNodes, edges: newEdges, newIds } = instantiateClipboardPayload(
		snippet.payload,
		graph,
		{ anchor: options?.anchor }
	);

	if (newNodes.length === 0) {
		return { graph, newIds };
	}

	const containsDayBlock = newNodes.some((n) => n.type === 'dayBlock');
	if (options?.targetParentId && !containsDayBlock) {
		for (const n of newNodes) {
			if (!n.parentId && n.type !== 'dayBlock' && n.type !== 'start') {
				n.parentId = options.targetParentId;
			}
		}
	}

	// Find entry node(s) of snippet (nodes with no incoming edges inside the snippet)
	const targetsInsideSnippet = new Set(newEdges.map((e) => e.target));
	const headNode = newNodes.find((n) => !targetsInsideSnippet.has(n.id)) ?? newNodes[0];

	graph.nodes.push(...newNodes);
	graph.edges.push(...newEdges);

	if (options?.connectFromNodeId && headNode) {
		graph.edges.push({
			id: `edge_snip_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
			source: options.connectFromNodeId,
			target: headNode.id,
			sourceHandle: 'output',
			targetHandle: 'input'
		});
	}

	const shouldAutoLayout = Boolean(options?.targetParentId) || containsDayBlock;
	return {
		graph: shouldAutoLayout ? autoLayoutGraph(graph) : graph,
		newIds
	};
}
