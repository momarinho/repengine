import type { WorkflowGraph, GraphNode, GraphEdge } from './types';

export interface LayoutOptions {
	columnWidth?: number;
	columnGap?: number;
	nodeWidth?: number;
	nodeSpacingY?: number;
	startX?: number;
	startY?: number;
}

const DEFAULT_OPTIONS: Required<LayoutOptions> = {
	columnWidth: 380,
	columnGap: 80,
	nodeWidth: 320,
	nodeSpacingY: 36,
	startX: 80,
	startY: 140
};

export function getEstimatedNodeHeight(node: GraphNode): number {
	switch (node.type) {
		case 'dayBlock':
			return Number(node.data?.height) || 500;
		case 'start':
			return 52;
		case 'dayEnd':
			return 56;
		case 'rest':
			return 52;
		case 'superset':
			return 130;
		case 'exerciseBlock':
		case 'exercise':
			return 125;
		case 'exercise_timed':
			return 105;
		case 'ifFailed':
			return 80;
		case 'ifCondition':
			return 85;
		default:
			return 90;
	}
}

function naturalCompare(a: string, b: string): number {
	return a.localeCompare(b, undefined, { numeric: true, sensitivity: 'base' });
}

/**
 * Topologically sorts an array of node IDs based on the directed edges between them.
 * Preserves deterministic order and breaks cycles if any.
 */
export function topologicalSort(nodeIds: string[], edges: GraphEdge[]): string[] {
	const idSet = new Set(nodeIds);
	const inDegree = new Map<string, number>();
	const adjacency = new Map<string, string[]>();

	for (const id of nodeIds) {
		inDegree.set(id, 0);
		adjacency.set(id, []);
	}

	for (const edge of edges) {
		if (idSet.has(edge.source) && idSet.has(edge.target)) {
			adjacency.get(edge.source)!.push(edge.target);
			inDegree.set(edge.target, (inDegree.get(edge.target) || 0) + 1);
		}
	}

	for (const [k, v] of adjacency.entries()) {
		v.sort(naturalCompare);
		adjacency.set(k, v);
	}

	const queue: string[] = [];
	for (const id of nodeIds) {
		if ((inDegree.get(id) || 0) === 0) queue.push(id);
	}
	queue.sort(naturalCompare);

	const result: string[] = [];
	const visited = new Set<string>();

	while (queue.length > 0) {
		const curr = queue.shift()!;
		result.push(curr);
		visited.add(curr);

		for (const next of adjacency.get(curr) || []) {
			const deg = (inDegree.get(next) || 1) - 1;
			inDegree.set(next, deg);
			if (deg === 0) {
				queue.push(next);
				queue.sort(naturalCompare);
			}
		}
	}

	// Add any nodes skipped due to cycles or lack of edges
	for (const id of nodeIds) {
		if (!visited.has(id)) {
			result.push(id);
		}
	}

	return result;
}

/**
 * Organizes a WorkflowGraph into clean, readable vertical day columns (swimlanes) side-by-side.
 * Guarantees all exercise/rest/superset nodes are assigned to their day container without orphans.
 */
export function autoLayoutGraph(graph: WorkflowGraph, options: LayoutOptions = {}): WorkflowGraph {
	const opts = { ...DEFAULT_OPTIONS, ...options };
	const clonedGraph: WorkflowGraph = structuredClone(graph);

	const dayBlocks = clonedGraph.nodes.filter((n) => n.type === 'dayBlock');
	const startNode = clonedGraph.nodes.find((n) => n.type === 'start');

	// Sort day blocks naturally (Day 1, Day 2, Day 3...)
	dayBlocks.sort((a, b) => {
		const labelA = String(a.data?.name || a.data?.label || a.id);
		const labelB = String(b.data?.name || b.data?.label || b.id);
		return naturalCompare(labelA, labelB);
	});

	// If no dayBlocks exist, create a default one wrapping all exercise nodes
	if (dayBlocks.length === 0) {
		const defaultDay: GraphNode = {
			id: 'node_day_1',
			type: 'dayBlock',
			position: { x: opts.startX, y: opts.startY },
			data: { day_id: 'day_1', name: 'Day 1', width: opts.columnWidth, height: 480 }
		};
		dayBlocks.push(defaultDay);
		clonedGraph.nodes.unshift(defaultDay);
	}

	// Map of children per dayBlock ID
	const dayChildrenMap = new Map<string, string[]>();
	for (const db of dayBlocks) {
		dayChildrenMap.set(db.id, []);
	}

	const assignedNodeIds = new Set<string>();
	if (startNode) assignedNodeIds.add(startNode.id);
	for (const db of dayBlocks) assignedNodeIds.add(db.id);

	// Pass 1: Explicit parentId match
	for (const db of dayBlocks) {
		const dbDayId = db.data?.day_id || db.id;
		const list = dayChildrenMap.get(db.id)!;

		for (const node of clonedGraph.nodes) {
			if (assignedNodeIds.has(node.id)) continue;

			if (node.parentId === db.id || node.parentId === dbDayId) {
				list.push(node.id);
				assignedNodeIds.add(node.id);
				continue;
			}

			if (node.data?.day_id && (node.data.day_id === dbDayId || node.data.day_id === db.id)) {
				list.push(node.id);
				assignedNodeIds.add(node.id);
				continue;
			}
		}
	}

	// Pass 2: Graph connectivity (follow edges starting from dayBlock or dayEnd)
	for (let i = 0; i < dayBlocks.length; i++) {
		const db = dayBlocks[i];
		const nextDb = dayBlocks[i + 1];
		const list = dayChildrenMap.get(db.id)!;

		const queue = [db.id, ...list];
		const visited = new Set<string>(queue);

		while (queue.length > 0) {
			const curr = queue.shift()!;
			const outgoing = clonedGraph.edges.filter((e) => e.source === curr);

			for (const edge of outgoing) {
				const tgt = edge.target;
				if (nextDb && tgt === nextDb.id) continue;
				if (dayBlocks.some((d) => d.id === tgt)) continue;

				if (!visited.has(tgt) && !assignedNodeIds.has(tgt)) {
					visited.add(tgt);
					assignedNodeIds.add(tgt);
					list.push(tgt);
					queue.push(tgt);
				}
			}
		}
	}

	// Pass 3: Fallback partition by node array order between dayBlocks
	let currentDayIdx = 0;
	for (const node of clonedGraph.nodes) {
		if (node.type === 'start') continue;
		if (node.type === 'dayBlock') {
			const foundIdx = dayBlocks.findIndex((d) => d.id === node.id);
			if (foundIdx >= 0) currentDayIdx = foundIdx;
			continue;
		}

		if (!assignedNodeIds.has(node.id)) {
			const targetDb = dayBlocks[currentDayIdx] || dayBlocks[0];
			dayChildrenMap.get(targetDb.id)!.push(node.id);
			assignedNodeIds.add(node.id);
			node.parentId = targetDb.id;
		}
	}

	// Layout each day column
	let currentDayX = opts.startX;

	for (let dayIndex = 0; dayIndex < dayBlocks.length; dayIndex++) {
		const db = dayBlocks[dayIndex];
		const childIds = dayChildrenMap.get(db.id) || [];

		// Filter edges between these children for topological sorting
		const childEdges = clonedGraph.edges.filter(
			(e) => childIds.includes(e.source) && childIds.includes(e.target)
		);

		let sortedIds = topologicalSort(childIds, childEdges);

		// Always ensure dayEnd nodes are placed at the bottom
		sortedIds.sort((a, b) => {
			const nodeA = clonedGraph.nodes.find((n) => n.id === a);
			const nodeB = clonedGraph.nodes.find((n) => n.id === b);
			const typeA = nodeA?.type || '';
			const typeB = nodeB?.type || '';

			if (typeA === 'dayEnd') return 1;
			if (typeB === 'dayEnd') return -1;
			return 0;
		});

		const dayY = opts.startY;
		const childX = currentDayX + (opts.columnWidth - opts.nodeWidth) / 2;
		let currentChildY = dayY + 85;

		for (const cid of sortedIds) {
			const childNode = clonedGraph.nodes.find((n) => n.id === cid);
			if (childNode) {
				childNode.position = {
					x: childX,
					y: currentChildY
				};
				childNode.parentId = db.id;
				const cardH = getEstimatedNodeHeight(childNode);
				currentChildY += cardH + opts.nodeSpacingY;
			}
		}

		const totalHeight = Math.max(480, currentChildY - dayY + 25);

		db.position = { x: currentDayX, y: dayY };
		db.data = {
			...db.data,
			width: opts.columnWidth,
			height: totalHeight
		};

		currentDayX += opts.columnWidth + opts.columnGap;
	}

	// Layout Start node above Day 1
	if (startNode) {
		startNode.position = {
			x: opts.startX + (opts.columnWidth - 200) / 2,
			y: 35
		};
	}

	return clonedGraph;
}
