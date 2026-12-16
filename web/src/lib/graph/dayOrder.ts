import { autoLayoutGraph, clonePlain } from './autoLayout.ts';
import type { GraphEdge, GraphNode, WorkflowGraph } from './types.ts';

const REORDERABLE_TYPES = new Set([
	'exerciseBlock',
	'exercise',
	'exercise_timed',
	'rest',
	'superset'
]);

const PROGRESSION_CHAIN_TYPES = new Set([
	'ifCondition',
	'ifFailed',
	'milestone',
	'adjustWeight',
	'adjustTM',
	'changeStage',
	'deload',
	'testMax',
	'merge'
]);

export interface DayStepUnit {
	headId: string;
	tailId: string;
	node: GraphNode;
	unitNodeIds: Set<string>;
}

/**
 * Returns the ordered sequence of reorderable step units (exercises/rests/supersets)
 * inside a given dayBlock, capturing any trailing progression sub-chain (e.g. ifFailed -> adjustWeight -> merge)
 * attached right after each block before the next structural block.
 */
export function getDayStepUnits(graph: WorkflowGraph, dayBlockId: string): DayStepUnit[] {
	const day = graph.nodes.find((n) => n.id === dayBlockId && n.type === 'dayBlock');
	if (!day) return [];

	const dayKey = day.data?.day_id || day.id;
	const dayNodes = graph.nodes.filter(
		(n) => n.parentId === day.id || n.parentId === dayKey
	);
	const dayNodeMap = new Map(dayNodes.map((n) => [n.id, n]));

	// Order reorderable nodes by directed traversal from dayBlock first, then fallback by Y
	const visited = new Set<string>();
	const orderedHeads: GraphNode[] = [];
	const adj = new Map<string, GraphEdge[]>();
	for (const edge of graph.edges) {
		if (!adj.has(edge.source)) adj.set(edge.source, []);
		adj.get(edge.source)!.push(edge);
	}

	const queue: string[] = [day.id];
	const queued = new Set<string>(queue);
	while (queue.length > 0) {
		const curr = queue.shift()!;
		const node = dayNodeMap.get(curr);
		if (node && REORDERABLE_TYPES.has(node.type) && !visited.has(node.id)) {
			visited.add(node.id);
			orderedHeads.push(node);
		}
		for (const edge of adj.get(curr) ?? []) {
			if (!queued.has(edge.target) && (dayNodeMap.has(edge.target) || edge.target === day.id)) {
				queued.add(edge.target);
				queue.push(edge.target);
			}
		}
	}

	const remaining = dayNodes
		.filter((n) => REORDERABLE_TYPES.has(n.type) && !visited.has(n.id))
		.sort((a, b) => a.position.y - b.position.y);
	orderedHeads.push(...remaining);

	return orderedHeads.map((head) => {
		const unitNodeIds = new Set<string>([head.id]);
		let tailId = head.id;
		const walk = [head.id];
		const seen = new Set<string>([head.id]);

		while (walk.length > 0) {
			const curr = walk.shift()!;
			for (const edge of adj.get(curr) ?? []) {
				const tgt = dayNodeMap.get(edge.target);
				if (!tgt || !PROGRESSION_CHAIN_TYPES.has(tgt.type)) continue;
				if (!seen.has(tgt.id)) {
					seen.add(tgt.id);
					unitNodeIds.add(tgt.id);
					walk.push(tgt.id);
					if (tgt.type === 'merge') {
						tailId = tgt.id;
					} else if (tailId === head.id || !dayNodeMap.get(tailId)?.type.includes('merge')) {
						tailId = tgt.id;
					}
				}
			}
		}

		// Prefer a merge node or terminal node inside unitNodeIds that connects outside the unit
		for (const uid of unitNodeIds) {
			if (uid === head.id) continue;
			const outs = adj.get(uid) ?? [];
			if (outs.some((e) => !unitNodeIds.has(e.target))) {
				tailId = uid;
				break;
			}
		}

		return { headId: head.id, tailId, node: head, unitNodeIds };
	});
}

export function canMoveNodeWithinDay(
	graph: WorkflowGraph,
	nodeId: string
): { canMoveUp: boolean; canMoveDown: boolean; dayId: string | null } {
	const node = graph.nodes.find((n) => n.id === nodeId);
	if (!node || !REORDERABLE_TYPES.has(node.type) || !node.parentId) {
		return { canMoveUp: false, canMoveDown: false, dayId: null };
	}
	const day = graph.nodes.find(
		(n) => n.type === 'dayBlock' && (n.id === node.parentId || n.data?.day_id === node.parentId)
	);
	if (!day) return { canMoveUp: false, canMoveDown: false, dayId: null };
	const units = getDayStepUnits(graph, day.id);
	const idx = units.findIndex((u) => u.headId === nodeId);
	if (idx === -1) return { canMoveUp: false, canMoveDown: false, dayId: day.id };
	return {
		canMoveUp: idx > 0,
		canMoveDown: idx < units.length - 1,
		dayId: day.id
	};
}

/**
 * Moves a step unit (exercise/rest/superset + its trailing progression chain) one slot
 * up or down inside its dayBlock, rewiring incoming/outgoing boundary edges and running autoLayoutGraph.
 */
export function moveNodeWithinDay(
	inputGraph: WorkflowGraph,
	nodeId: string,
	direction: 'up' | 'down'
): { graph: WorkflowGraph; moved: boolean } {
	const graph = clonePlain(inputGraph);
	const status = canMoveNodeWithinDay(graph, nodeId);
	if (!status.dayId) return { graph: inputGraph, moved: false };
	if (direction === 'up' && !status.canMoveUp) return { graph: inputGraph, moved: false };
	if (direction === 'down' && !status.canMoveDown) return { graph: inputGraph, moved: false };

	const units = getDayStepUnits(graph, status.dayId);
	const idx = units.findIndex((u) => u.headId === nodeId);
	const first = direction === 'up' ? units[idx - 1] : units[idx];
	const second = direction === 'up' ? units[idx] : units[idx + 1];

	if (!first || !second) return { graph: inputGraph, moved: false };

	// Capture boundary connections around [first -> second]:
	// 1. Incoming edges into first.headId from outside first & second
	const incomingToFirst = graph.edges.filter(
		(e) => e.target === first.headId && !first.unitNodeIds.has(e.source) && !second.unitNodeIds.has(e.source)
	);
	// 2. Outgoing edges from second.tailId to outside first & second
	const outgoingFromSecond = graph.edges.filter(
		(e) => e.source === second.tailId && !first.unitNodeIds.has(e.target) && !second.unitNodeIds.has(e.target)
	);

	// Remove edges bridging [outside -> first.head], [first.tail -> second.head], and [second.tail -> outside]
	const removedIds = new Set<string>();
	for (const e of incomingToFirst) removedIds.add(e.id);
	for (const e of outgoingFromSecond) removedIds.add(e.id);
	for (const e of graph.edges) {
		if (first.unitNodeIds.has(e.source) && e.target === second.headId) {
			removedIds.add(e.id);
		}
	}

	const nextEdges = graph.edges.filter((e) => !removedIds.has(e.id));

	// Rewire as [outside -> second.head], [second.tail -> first.head], [first.tail -> outside]
	for (const e of incomingToFirst) {
		nextEdges.push({
			...e,
			target: second.headId,
			targetHandle: 'input'
		});
	}

	nextEdges.push({
		id: `edge_reorder_${Date.now()}_${Math.floor(Math.random() * 1000)}`,
		source: second.tailId,
		target: first.headId,
		sourceHandle: 'output',
		targetHandle: 'input'
	});

	for (const e of outgoingFromSecond) {
		nextEdges.push({
			...e,
			source: first.tailId,
			sourceHandle: 'output'
		});
	}

	graph.edges = nextEdges;

	// Swap Y positions before autoLayoutGraph so fallback ordering also reflects the swap cleanly
	const firstY = first.node.position.y;
	const secondY = second.node.position.y;
	first.node.position.y = secondY;
	second.node.position.y = firstY;

	return { graph: autoLayoutGraph(graph), moved: true };
}

export function insertExerciseAfterInDay(
	inputGraph: WorkflowGraph,
	dayBlockId: string,
	afterNodeId?: string
): { graph: WorkflowGraph; newNodeId: string | null } {
	const graph = clonePlain(inputGraph);
	const day = graph.nodes.find((n) => n.id === dayBlockId && n.type === 'dayBlock');
	if (!day) return { graph: inputGraph, newNodeId: null };

	const newId = `node_ex_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
	const newNode: GraphNode = {
		id: newId,
		type: 'exerciseBlock',
		parentId: day.id,
		position: { x: day.position.x + 30, y: day.position.y + 150 },
		data: {
			exercise_name: '',
			exercise_slug: '',
			sets: 3,
			reps: '8-12',
			target_load: 0,
			load_unit: 'kg',
			rest_seconds: 90
		}
	};

	const units = getDayStepUnits(graph, day.id);
	const targetUnit = afterNodeId
		? units.find((u) => u.headId === afterNodeId)
		: units[units.length - 1];

	if (targetUnit) {
		newNode.position.y = targetUnit.node.position.y + 160;
		const outgoing = graph.edges.filter((e) => e.source === targetUnit.tailId && !targetUnit.unitNodeIds.has(e.target));
		const outgoingIds = new Set(outgoing.map((e) => e.id));
		graph.edges = graph.edges.filter((e) => !outgoingIds.has(e.id));
		graph.nodes.push(newNode);
		graph.edges.push({
			id: `edge_ins_${Date.now()}_a`,
			source: targetUnit.tailId,
			target: newId,
			sourceHandle: 'output',
			targetHandle: 'input'
		});
		for (const outEdge of outgoing) {
			graph.edges.push({
				...outEdge,
				source: newId,
				sourceHandle: 'output'
			});
		}
	} else {
		const dayEndNode = graph.nodes.find(
			(n) =>
				n.type === 'dayEnd' &&
				(n.parentId === day.id || (day.data?.day_id && n.parentId === day.data.day_id))
		);
		graph.nodes.push(newNode);
		if (dayEndNode) {
			graph.edges = graph.edges.filter((e) => !(e.source === day.id && e.target === dayEndNode.id));
			graph.edges.push(
				{
					id: `edge_ins_${Date.now()}_a`,
					source: day.id,
					target: newId,
					sourceHandle: 'output',
					targetHandle: 'input'
				},
				{
					id: `edge_ins_${Date.now()}_b`,
					source: newId,
					target: dayEndNode.id,
					sourceHandle: 'output',
					targetHandle: 'input'
				}
			);
		} else {
			graph.edges.push({
				id: `edge_ins_${Date.now()}_a`,
				source: day.id,
				target: newId,
				sourceHandle: 'output',
				targetHandle: 'input'
			});
		}
	}

	return { graph: autoLayoutGraph(graph), newNodeId: newId };
}

export function duplicateNodeWithinDay(
	inputGraph: WorkflowGraph,
	nodeId: string
): { graph: WorkflowGraph; newNodeId: string | null } {
	const graph = clonePlain(inputGraph);
	const status = canMoveNodeWithinDay(graph, nodeId);
	if (!status.dayId) return { graph: inputGraph, newNodeId: null };

	const units = getDayStepUnits(graph, status.dayId);
	const unit = units.find((u) => u.headId === nodeId);
	if (!unit) return { graph: inputGraph, newNodeId: null };

	const idMap = new Map<string, string>();
	const suffix = `${Date.now()}_${Math.floor(Math.random() * 1000)}`;
	let idx = 0;
	for (const uid of unit.unitNodeIds) {
		const orig = graph.nodes.find((n) => n.id === uid);
		if (!orig) continue;
		const clonedId = `node_${orig.type}_${suffix}_${idx++}`;
		idMap.set(uid, clonedId);
		graph.nodes.push({
			...clonePlain(orig),
			id: clonedId,
			position: { x: orig.position.x, y: orig.position.y + 150 }
		});
	}

	const newHeadId = idMap.get(unit.headId) ?? null;
	const newTailId = idMap.get(unit.tailId) ?? newHeadId;
	if (!newHeadId || !newTailId) return { graph: inputGraph, newNodeId: null };

	// Clone internal edges of the unit
	const internalEdges = graph.edges.filter(
		(e) => unit.unitNodeIds.has(e.source) && unit.unitNodeIds.has(e.target)
	);
	for (let i = 0; i < internalEdges.length; i++) {
		const e = internalEdges[i];
		graph.edges.push({
			...e,
			id: `edge_dup_${suffix}_${i}`,
			source: idMap.get(e.source)!,
			target: idMap.get(e.target)!
		});
	}

	// Rewire outgoing edges of unit.tailId -> newHeadId ... newTailId -> oldTargets
	const outgoing = graph.edges.filter(
		(e) => e.source === unit.tailId && !unit.unitNodeIds.has(e.target)
	);
	const outgoingIds = new Set(outgoing.map((e) => e.id));
	graph.edges = graph.edges.filter((e) => !outgoingIds.has(e.id));

	graph.edges.push({
		id: `edge_dup_link_${suffix}`,
		source: unit.tailId,
		target: newHeadId,
		sourceHandle: 'output',
		targetHandle: 'input'
	});

	for (const outEdge of outgoing) {
		graph.edges.push({
			...outEdge,
			source: newTailId,
			sourceHandle: 'output'
		});
	}

	return { graph: autoLayoutGraph(graph), newNodeId: newHeadId };
}
