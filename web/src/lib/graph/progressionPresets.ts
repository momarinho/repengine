import { clonePlain } from './autoLayout.ts';
import type { GraphEdge, GraphNode, WorkflowGraph } from './types.ts';

export type ProgressionPresetKind = 'linear' | 'double' | 'gzclp' | 'amrap';

export interface ProgressionPresetConfig {
	kind: ProgressionPresetKind;
	exerciseName?: string;
	increment: number;
	maxLoad?: number | null;
	minReps?: number;
	maxReps?: number;
	failSequence?: string;
	amrapThreshold?: number;
}

const PROGRESSION_NODE_TYPES = new Set([
	'ifCondition',
	'ifFailed',
	'milestone',
	'adjustWeight',
	'changeStage',
	'merge'
]);

function parseNextStageFromSequence(seq: string): { stageName: string; sets: number; reps: string } {
	const parts = seq
		.split('->')
		.map((s) => s.trim())
		.filter(Boolean);
	const target = parts[1] || parts[0] || '5x3+';
	const m = target.match(/(\d+)\s*x\s*([^\s]+)/i);
	return {
		stageName: target,
		sets: m ? Number(m[1]) || 5 : 5,
		reps: m ? m[2] : '3+'
	};
}

/**
 * Finds immediate downstream progression nodes connected right after `sourceNodeId`
 * (stopping before the next structural exercise/rest/superset/dayEnd node) and returns
 * their IDs plus the continuation target ID after the progression chain (if any).
 */
function findDownstreamProgressionChain(
	graph: WorkflowGraph,
	sourceNodeId: string
): { chainNodeIds: Set<string>; continuationTargetIds: string[] } {
	const nodeById = new Map(graph.nodes.map((n) => [n.id, n]));
	const outEdges = new Map<string, GraphEdge[]>();
	for (const e of graph.edges) {
		const list = outEdges.get(e.source) ?? [];
		list.push(e);
		outEdges.set(e.source, list);
	}

	const chainNodeIds = new Set<string>();
	const continuationSet = new Set<string>();
	const queue: string[] = (outEdges.get(sourceNodeId) ?? []).map((e) => e.target);
	const visited = new Set<string>();

	while (queue.length > 0) {
		const currId = queue.shift()!;
		if (visited.has(currId)) continue;
		visited.add(currId);

		const node = nodeById.get(currId);
		if (!node) continue;

		if (!PROGRESSION_NODE_TYPES.has(node.type)) {
			continuationSet.add(currId);
			continue;
		}

		chainNodeIds.add(currId);
		for (const e of outEdges.get(currId) ?? []) {
			queue.push(e.target);
		}
	}

	return {
		chainNodeIds,
		continuationTargetIds: Array.from(continuationSet)
	};
}

/**
 * Generates and inserts a progression subgraph downstream of `targetNodeId` in a cloned WorkflowGraph.
 * Preserves downstream workout flow by reconnecting the terminal `merge` node to any prior continuation.
 */
export function applyProgressionPresetToGraph(
	inputGraph: WorkflowGraph,
	targetNodeId: string,
	config: ProgressionPresetConfig,
	options: { replaceDownstream?: boolean } = { replaceDownstream: true }
): { graph: WorkflowGraph; createdNodeIds: string[] } {
	const graph = clonePlain(inputGraph);
	const targetNode = graph.nodes.find((n) => n.id === targetNodeId);
	if (!targetNode) {
		return { graph, createdNodeIds: [] };
	}

	const replaceDownstream = options.replaceDownstream ?? true;
	const exName =
		(config.exerciseName && config.exerciseName.trim()) ||
		String(targetNode.data?.exercise_name || targetNode.data?.exercise_a_name || 'Exercise').trim() ||
		'Exercise';

	const sets = Number(targetNode.data?.sets) || 3;
	let reps = String(targetNode.data?.reps || targetNode.data?.reps_a || '5');
	if (config.kind === 'double' && config.minReps && config.maxReps) {
		reps = `${config.minReps}-${config.maxReps}`;
		if (targetNode.type === 'exerciseBlock' || targetNode.type === 'exercise') {
			targetNode.data.reps = reps;
		}
	}

	const { chainNodeIds, continuationTargetIds } = findDownstreamProgressionChain(graph, targetNodeId);

	if (replaceDownstream && chainNodeIds.size > 0) {
		graph.nodes = graph.nodes.filter((n) => !chainNodeIds.has(n.id));
		graph.edges = graph.edges.filter(
			(e) =>
				!chainNodeIds.has(e.source) &&
				!chainNodeIds.has(e.target) &&
				!(e.source === targetNodeId && continuationTargetIds.includes(e.target))
		);
	} else if (continuationTargetIds.length > 0 && chainNodeIds.size === 0) {
		// Remove direct targetNode -> continuation edges so the new progression sits inline
		graph.edges = graph.edges.filter(
			(e) => !(e.source === targetNodeId && continuationTargetIds.includes(e.target))
		);
	}

	const ts = Date.now();
	let seq = 0;
	const makeId = (prefix: string) => `node_${prefix}_${ts}_${seq++}`;
	const makeEdge = (source: string, target: string, sourceHandle = 'output'): GraphEdge => ({
		id: `edge_${ts}_${seq++}`,
		source,
		target,
		sourceHandle,
		targetHandle: 'input'
	});

	const mainX = targetNode.position.x;
	const sideX = mainX + 370;
	let curY = targetNode.position.y + 180;
	const createdNodes: GraphNode[] = [];
	const createdEdges: GraphEdge[] = [];
	const mergeSources: Array<{ id: string; handle?: string }> = [];

	let entryNodeId = '';
	let prevMainId = targetNodeId;
	let prevMainHandle = 'output';

	const maxLoad = typeof config.maxLoad === 'number' && config.maxLoad > 0 ? config.maxLoad : 0;
	if (maxLoad > 0) {
		const capId = makeId('cap');
		const mileId = makeId('mile');
		createdNodes.push({
			id: capId,
			type: 'ifCondition',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: mainX, y: curY },
			data: {
				name: `${exName} >= ${maxLoad}kg?`,
				left_operand: `${exName}.load`,
				operator: '>=',
				right_operand: maxLoad
			}
		});
		createdNodes.push({
			id: mileId,
			type: 'milestone',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: sideX, y: curY + 130 },
			data: {
				title: `${exName} ${maxLoad}kg Cap Reached!`,
				description: 'Equipment cap reached. Expand reps or transition variation.'
			}
		});
		createdEdges.push(makeEdge(prevMainId, capId, prevMainHandle));
		createdEdges.push(makeEdge(capId, mileId, 'true'));
		mergeSources.push({ id: mileId, handle: 'output' });

		entryNodeId = capId;
		prevMainId = capId;
		prevMainHandle = 'false';
		curY += 170;
	}

	const checkId = makeId('chk');
	const okId = makeId('adj_ok');
	const failId = makeId('adj_fail');
	const mergeId = makeId('merge');

	if (!entryNodeId) entryNodeId = checkId;

	const inc = Number.isFinite(config.increment) && config.increment > 0 ? config.increment : 2.5;
	let okHandle = 'success';
	let failHandle = 'failed';

	if (config.kind === 'amrap') {
		const threshold = config.amrapThreshold && config.amrapThreshold > 0 ? config.amrapThreshold : 20;
		createdNodes.push({
			id: checkId,
			type: 'ifCondition',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: mainX, y: curY },
			data: {
				name: `${exName} AMRAP >= ${threshold}?`,
				left_operand: 'signal.amrap_reps',
				operator: '>=',
				right_operand: threshold
			}
		});
		okHandle = 'true';
		failHandle = 'false';
	} else {
		createdNodes.push({
			id: checkId,
			type: 'ifFailed',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: mainX, y: curY },
			data: {
				name: `Hit ${sets}x${reps} ${exName}?`,
				exercise_name: exName
			}
		});
	}
	createdEdges.push(makeEdge(prevMainId, checkId, prevMainHandle));

	const adjY = curY + 145;
	createdNodes.push({
		id: okId,
		type: 'adjustWeight',
		...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
		position: { x: mainX, y: adjY },
		data: {
			exercise_name: exName,
			delta: inc,
			...(maxLoad > 0 ? { equipment_cap: maxLoad } : {})
		}
	});
	createdEdges.push(makeEdge(checkId, okId, okHandle));
	mergeSources.push({ id: okId, handle: 'output' });

	if (config.kind === 'gzclp') {
		const nextStage = parseNextStageFromSequence(config.failSequence || '3x5+ -> 5x3+ -> 6x2+');
		createdNodes.push({
			id: failId,
			type: 'changeStage',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: sideX, y: adjY },
			data: {
				exercise_name: exName,
				new_stage: nextStage.stageName,
				sets: nextStage.sets,
				reps: nextStage.reps
			}
		});
	} else {
		createdNodes.push({
			id: failId,
			type: 'adjustWeight',
			...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
			position: { x: sideX, y: adjY },
			data: {
				exercise_name: exName,
				delta: 0,
				...(maxLoad > 0 ? { equipment_cap: maxLoad } : {})
			}
		});
	}
	createdEdges.push(makeEdge(checkId, failId, failHandle));
	mergeSources.push({ id: failId, handle: 'output' });

	const mergeY = adjY + 152;
	createdNodes.push({
		id: mergeId,
		type: 'merge',
		...(targetNode.parentId ? { parentId: targetNode.parentId } : {}),
		position: { x: mainX, y: mergeY },
		data: { name: 'Continue' }
	});

	for (const src of mergeSources) {
		createdEdges.push(makeEdge(src.id, mergeId, src.handle || 'output'));
	}

	if (replaceDownstream) {
		for (const contId of continuationTargetIds) {
			createdEdges.push(makeEdge(mergeId, contId, 'output'));
		}
	}

	graph.nodes.push(...createdNodes);
	graph.edges.push(...createdEdges);

	return {
		graph,
		createdNodeIds: createdNodes.map((n) => n.id)
	};
}
