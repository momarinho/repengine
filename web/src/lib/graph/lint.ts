import type { GraphNode, WorkflowGraph } from './types.ts';

export type LintSeverity = 'error' | 'warning';

export interface GraphLintIssue {
	id: string;
	severity: LintSeverity;
	nodeId?: string;
	edgeId?: string;
	message: string;
}

const KNOWN_NODE_TYPES = new Set([
	'start',
	'programSetup',
	'dayBlock',
	'exerciseBlock',
	'superset',
	'dayEnd',
	'ifCondition',
	'switchCase',
	'ifFailed',
	'loopStart',
	'loopEnd',
	'merge',
	'milestone',
	'waveLoad',
	'adjustWeight',
	'adjustTM',
	'adjustState',
	'changeStage',
	'warmupSets',
	'setRPE',
	'testMax',
	'deload',
	'exercise',
	'exercise_timed',
	'rest'
]);

const EXERCISE_LIKE_TYPES = new Set(['exerciseBlock', 'exercise', 'exercise_timed', 'superset']);

export function lintWorkflowGraph(graph: WorkflowGraph): GraphLintIssue[] {
	const issues: GraphLintIssue[] = [];
	const nodes = graph.nodes ?? [];
	const edges = graph.edges ?? [];

	if (nodes.length === 0) {
		issues.push({
			id: 'empty_graph',
			severity: 'error',
			message: 'Graph has no nodes.'
		});
		return issues;
	}

	const nodeMap = new Map<string, GraphNode>();
	const startNodes: GraphNode[] = [];

	for (const node of nodes) {
		if (!node.id) {
			issues.push({
				id: `missing_id_${issues.length}`,
				severity: 'error',
				message: `A "${node.type}" node is missing an ID.`
			});
			continue;
		}
		if (nodeMap.has(node.id)) {
			issues.push({
				id: `dup_id_${node.id}`,
				severity: 'error',
				nodeId: node.id,
				message: `Duplicate node ID "${node.id}".`
			});
		}
		nodeMap.set(node.id, node);

		if (!KNOWN_NODE_TYPES.has(node.type)) {
			issues.push({
				id: `unknown_type_${node.id}`,
				severity: 'error',
				nodeId: node.id,
				message: `Unknown node type "${node.type}".`
			});
		}
		if (node.type === 'start') {
			startNodes.push(node);
		}
	}

	if (startNodes.length === 0) {
		issues.push({
			id: 'missing_start',
			severity: 'error',
			message: 'Graph must contain a "start" node.'
		});
	} else if (startNodes.length > 1) {
		for (const extra of startNodes.slice(1)) {
			issues.push({
				id: `multiple_start_${extra.id}`,
				severity: 'error',
				nodeId: extra.id,
				message: 'Graph cannot contain more than one "start" node.'
			});
		}
	}

	const adj = new Map<string, string[]>();
	const incomingCount = new Map<string, number>();
	const outgoingHandles = new Map<string, Set<string>>();

	for (const edge of edges) {
		if (!nodeMap.has(edge.source) || !nodeMap.has(edge.target)) {
			issues.push({
				id: `invalid_edge_${edge.id}`,
				severity: 'error',
				edgeId: edge.id,
				message: `Connection "${edge.id}" points to a missing node.`
			});
			continue;
		}
		if (!adj.has(edge.source)) adj.set(edge.source, []);
		adj.get(edge.source)!.push(edge.target);
		incomingCount.set(edge.target, (incomingCount.get(edge.target) ?? 0) + 1);
		if (!outgoingHandles.has(edge.source)) outgoingHandles.set(edge.source, new Set());
		outgoingHandles.get(edge.source)!.add((edge.sourceHandle || 'output').toLowerCase());
	}

	// Cycle detection (aligned with api/internal/graph_runtime/validator.go)
	const visitState = new Map<string, number>();
	const detectCycles = (nodeId: string) => {
		visitState.set(nodeId, 1);
		for (const nextId of adj.get(nodeId) ?? []) {
			const state = visitState.get(nextId) ?? 0;
			if (state === 1) {
				const src = nodeMap.get(nodeId);
				const tgt = nodeMap.get(nextId);
				if (src?.type === 'loopEnd' && tgt?.type === 'loopStart') {
					continue;
				}
				issues.push({
					id: `cycle_${nodeId}_${nextId}`,
					severity: 'error',
					nodeId,
					message: `Illegal cycle detected between "${nodeId}" and "${nextId}".`
				});
			} else if (state === 0) {
				detectCycles(nextId);
			}
		}
		visitState.set(nodeId, 2);
	};

	for (const node of nodes) {
		if (node.id && (visitState.get(node.id) ?? 0) === 0) {
			detectCycles(node.id);
		}
	}

	// Reachability from start (following directed edges and dayBlock parent containment)
	const reachable = new Set<string>();
	const childrenByDay = new Map<string, GraphNode[]>();
	const dayNodes = nodes.filter((n) => n.type === 'dayBlock');
	for (const day of dayNodes) {
		childrenByDay.set(day.id, []);
	}
	for (const node of nodes) {
		if (!node.parentId) continue;
		const matchingDay = dayNodes.find(
			(d) => d.id === node.parentId || d.data?.day_id === node.parentId
		);
		if (matchingDay) {
			childrenByDay.get(matchingDay.id)!.push(node);
		}
	}

	if (startNodes.length > 0) {
		const queue = [startNodes[0].id];
		reachable.add(startNodes[0].id);
		while (queue.length > 0) {
			const curr = queue.shift()!;
			for (const next of adj.get(curr) ?? []) {
				if (!reachable.has(next)) {
					reachable.add(next);
					queue.push(next);
				}
			}
		}
	}

	// Node-level structural & ergonomic warnings
	for (const node of nodes) {
		if (!node.id) continue;

		if (node.type === 'exerciseBlock' || node.type === 'exercise') {
			const name = String(node.data?.exercise_name ?? '').trim();
			const sets = Number(node.data?.sets ?? 0);
			if (!name) {
				issues.push({
					id: `missing_ex_name_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: 'Exercise node has no exercise name selected.'
				});
			}
			if (!Number.isFinite(sets) || sets <= 0) {
				issues.push({
					id: `invalid_sets_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `${name || 'Exercise'} should prescribe at least 1 set.`
				});
			}
		} else if (node.type === 'exercise_timed') {
			const name = String(node.data?.exercise_name ?? '').trim();
			if (!name) {
				issues.push({
					id: `missing_timed_name_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: 'Timed exercise node has no exercise name selected.'
				});
			}
		} else if (node.type === 'superset') {
			const a = String(node.data?.exercise_a_name ?? '').trim();
			const b = String(node.data?.exercise_b_name ?? '').trim();
			if (!a || !b) {
				issues.push({
					id: `missing_superset_ex_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: 'Superset pair is missing Exercise A or Exercise B.'
				});
			}
		} else if (node.type === 'ifCondition') {
			const handles = outgoingHandles.get(node.id) ?? new Set();
			if (!handles.has('true') && !handles.has('success')) {
				issues.push({
					id: `if_missing_true_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${node.data?.name || 'If Condition'}" has no TRUE branch connected.`
				});
			}
			if (!handles.has('false') && !handles.has('failed')) {
				issues.push({
					id: `if_missing_false_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${node.data?.name || 'If Condition'}" has no FALSE branch connected.`
				});
			}
		} else if (node.type === 'ifFailed') {
			const handles = outgoingHandles.get(node.id) ?? new Set();
			if (handles.size === 0) {
				issues.push({
					id: `if_failed_dead_end_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${node.data?.name || 'If Failed Set'}" has no outgoing connections.`
				});
			}
		} else if (node.type === 'dayBlock') {
			const dayLabel = String(node.data?.name || node.data?.label || node.id);
			const children = childrenByDay.get(node.id) ?? [];
			const hasWorkoutChild = children.some((c) => EXERCISE_LIKE_TYPES.has(c.type));
			if (!hasWorkoutChild) {
				issues.push({
					id: `day_empty_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${dayLabel}" has no exercise or superset nodes yet.`
				});
			}
			const hasDayEnd = children.some((c) => c.type === 'dayEnd');
			if (children.length > 0 && !hasDayEnd) {
				issues.push({
					id: `day_missing_end_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${dayLabel}" has no End Workout Day node.`
				});
			}
		}

		// Disconnected / unreachable node check
		if (startNodes.length > 0 && node.type !== 'start') {
			const hasIncoming = (incomingCount.get(node.id) ?? 0) > 0;
			const hasOutgoing = (adj.get(node.id)?.length ?? 0) > 0;
			if (!hasIncoming && !hasOutgoing) {
				issues.push({
					id: `disconnected_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${node.data?.exercise_name || node.data?.name || node.type}" is completely disconnected.`
				});
			} else if (!reachable.has(node.id) && node.type !== 'dayBlock') {
				issues.push({
					id: `unreachable_${node.id}`,
					severity: 'warning',
					nodeId: node.id,
					message: `"${node.data?.exercise_name || node.data?.name || node.type}" is not reachable from Start.`
				});
			}
		}
	}

	return issues;
}
