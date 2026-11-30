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
	startY: 100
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

	// Add any nodes skipped due to cycles
	for (const id of nodeIds) {
		if (!visited.has(id)) {
			result.push(id);
		}
	}

	return result;
}

/**
 * Organizes a WorkflowGraph into clean, readable vertical day columns (swimlanes) side-by-side.
 * Matches the n8n / RepEngine prototype layout architecture.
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

	const assignedNodeIds = new Set<string>();
	if (startNode) assignedNodeIds.add(startNode.id);
	for (const db of dayBlocks) assignedNodeIds.add(db.id);

	// Map of children per dayBlock ID
	const dayChildrenMap = new Map<string, string[]>();

	for (const db of dayBlocks) {
		const dbDayId = db.data?.day_id || db.id;
		const children: string[] = [];

		for (const node of clonedGraph.nodes) {
			if (assignedNodeIds.has(node.id)) continue;

			// Direct parentId match
			if (node.parentId === db.id || node.parentId === dbDayId) {
				children.push(node.id);
				assignedNodeIds.add(node.id);
				continue;
			}

			// Matching data.day_id or node ID prefix (e.g. node_day_1_ex_1)
			if (node.data?.day_id && (node.data.day_id === dbDayId || node.data.day_id === db.id)) {
				children.push(node.id);
				assignedNodeIds.add(node.id);
				continue;
			}
		}

		dayChildrenMap.set(db.id, children);
	}

	// If children were not explicitly tagged with parentId or day_id,
	// assign by graph connectivity: traverse edges starting from each dayBlock
	for (let i = 0; i < dayBlocks.length; i++) {
		const db = dayBlocks[i];
		const nextDb = dayBlocks[i + 1];
		const currentList = dayChildrenMap.get(db.id) || [];

		if (currentList.length === 0) {
			const visited = new Set<string>([db.id]);
			const queue = [db.id];

			while (queue.length > 0) {
				const curr = queue.shift()!;
				const outgoing = clonedGraph.edges.filter((e) => e.source === curr);

				for (const edge of outgoing) {
					const targetId = edge.target;
					// Don't cross into another dayBlock
					if (nextDb && targetId === nextDb.id) continue;
					if (dayBlocks.some((d) => d.id === targetId)) continue;

					if (!visited.has(targetId) && !assignedNodeIds.has(targetId)) {
						visited.add(targetId);
						assignedNodeIds.add(targetId);
						currentList.push(targetId);
						queue.push(targetId);
					}
				}
			}
			dayChildrenMap.set(db.id, currentList);
		}
	}

	// Layout each day block column
	let currentDayX = opts.startX;

	for (let dayIndex = 0; dayIndex < dayBlocks.length; dayIndex++) {
		const db = dayBlocks[dayIndex];
		const childIds = dayChildrenMap.get(db.id) || [];

		// Filter edges between these children for topological sorting
		const childEdges = clonedGraph.edges.filter(
			(e) => childIds.includes(e.source) && childIds.includes(e.target)
		);

		const sortedIds = topologicalSort(childIds, childEdges);

		// Prioritize setup nodes at top, dayEnd at bottom
		sortedIds.sort((a, b) => {
			const nodeA = clonedGraph.nodes.find((n) => n.id === a);
			const nodeB = clonedGraph.nodes.find((n) => n.id === b);
			const typeA = nodeA?.type || '';
			const typeB = nodeB?.type || '';

			if (typeA === 'dayEnd') return 1;
			if (typeB === 'dayEnd') return -1;
			if (typeA === 'switchCase' || typeA === 'waveLoad') return -1;
			if (typeB === 'switchCase' || typeB === 'waveLoad') return 1;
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

		const totalHeight = Math.max(480, currentChildY - dayY + 15);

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
			y: Math.max(20, opts.startY - 70)
		};
	}

	// Layout remaining orphan / free nodes in a column to the right
	const unassigned = clonedGraph.nodes.filter(
		(n) => !assignedNodeIds.has(n.id) && !dayBlocks.some((d) => (dayChildrenMap.get(d.id) || []).includes(n.id))
	);

	if (unassigned.length > 0) {
		let orphanY = opts.startY;
		const orphanX = currentDayX;
		for (const onode of unassigned) {
			onode.position = { x: orphanX, y: orphanY };
			orphanY += getEstimatedNodeHeight(onode) + opts.nodeSpacingY;
		}
	}

	return clonedGraph;
}
