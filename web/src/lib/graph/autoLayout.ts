import type { WorkflowGraph, GraphNode, GraphEdge } from './types';

export interface LayoutOptions {
	columnWidth?: number;
	columnGap?: number;
	nodeWidth?: number;
	nodeSpacingY?: number;
	startX?: number;
	startY?: number;
	dayHeaderHeight?: number;
	nodeHeights?: Map<string, number>;
}

const DEFAULT_OPTIONS: Omit<Required<LayoutOptions>, 'nodeHeights'> = {
	columnWidth: 380,
	columnGap: 100,
	nodeWidth: 320,
	nodeSpacingY: 44,
	startX: 80,
	startY: 200,
	dayHeaderHeight: 112
};

/**
 * Safely deep-clones plain objects, arrays, and Svelte 5 $state Proxy objects
 * without throwing DataCloneError (unlike structuredClone on Proxies).
 */
export function clonePlain<T>(value: T): T {
	if (value === null || typeof value !== 'object') {
		return value;
	}
	if (Array.isArray(value)) {
		return value.map((item) => clonePlain(item)) as unknown as T;
	}
	const out: Record<string, unknown> = {};
	for (const key of Object.keys(value as Record<string, unknown>)) {
		const val = (value as Record<string, unknown>)[key];
		if (val !== undefined && typeof val !== 'function') {
			out[key] = clonePlain(val);
		}
	}
	return out as T;
}

export function getEstimatedNodeHeight(node: GraphNode, measuredHeights?: Map<string, number>): number {
	const measured = measuredHeights?.get(node.id);
	if (measured !== undefined && measured > 20) {
		return measured;
	}

	const titleText = String(node.data?.exercise_name || node.data?.name || node.data?.title || node.data?.label || '');
	const extraTitleLine = titleText.length > 30 ? 20 : 0;

	switch (node.type) {
		case 'dayBlock':
			return Number(node.data?.height) || 500;
		case 'start':
			return 122;
		case 'dayEnd':
			return 108 + extraTitleLine;
		case 'rest':
			return 108;
		case 'superset':
			return 132 + extraTitleLine;
		case 'exerciseBlock':
		case 'exercise': {
			const hasSecondPillRow = Boolean(node.data?.max_load || node.data?.rest_seconds);
			return (hasSecondPillRow ? 156 : 132) + extraTitleLine;
		}
		case 'exercise_timed':
			return 92 + extraTitleLine;
		case 'ifFailed':
			return 92 + extraTitleLine;
		case 'ifCondition':
			return 126 + extraTitleLine;
		case 'adjustWeight':
		case 'adjustTM':
		case 'waveLoad':
			return 108 + extraTitleLine;
		case 'milestone':
		case 'merge':
		case 'switchCase':
			return 94 + extraTitleLine;
		default:
			return 108 + extraTitleLine;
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
 * Guarantees all exercise/rest/superset nodes are assigned to their day container without orphans
 * or card overlap, and safely handles Svelte 5 reactive Proxy inputs.
 */
export function autoLayoutGraph(graph: WorkflowGraph, options: LayoutOptions = {}): WorkflowGraph {
	const opts = { ...DEFAULT_OPTIONS, ...options };
	const measuredHeights = options.nodeHeights;
	const clonedGraph: WorkflowGraph = clonePlain(graph);

	const dayBlocks = clonedGraph.nodes.filter((n) => n.type === 'dayBlock');
	const startNode = clonedGraph.nodes.find((n) => n.type === 'start');

	// Sort day blocks naturally (day_order, day_id, name)
	dayBlocks.sort((a, b) => {
		const orderA = Number(a.data?.day_order);
		const orderB = Number(b.data?.day_order);
		if (Number.isFinite(orderA) && Number.isFinite(orderB) && orderA !== orderB) {
			return orderA - orderB;
		}
		const labelA = String(a.data?.day_id || a.data?.name || a.data?.label || a.id);
		const labelB = String(b.data?.day_id || b.data?.name || b.data?.label || b.id);
		return naturalCompare(labelA, labelB);
	});

	// If any node references a parentId whose dayBlock was removed, recover that container
	for (const node of clonedGraph.nodes) {
		if (node.type === 'dayBlock' || node.type === 'start') continue;
		if (node.parentId && !dayBlocks.some((d) => d.id === node.parentId || d.data?.day_id === node.parentId)) {
			const dName = node.parentId.includes('1') ? 'Day 1' : node.parentId.includes('2') ? 'Day 2' : 'Day 3';
			const recoveredDay: GraphNode = {
				id: node.parentId,
				type: 'dayBlock',
				position: { x: opts.startX, y: opts.startY },
				data: { day_id: node.parentId, name: dName, width: opts.columnWidth, height: 480 }
			};
			dayBlocks.push(recoveredDay);
			clonedGraph.nodes.push(recoveredDay);
		}
	}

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

	// Pass 1: Explicit parentId or day_id match
	for (const db of dayBlocks) {
		const dbDayId = db.data?.day_id || db.id;
		const list = dayChildrenMap.get(db.id)!;

		for (const node of clonedGraph.nodes) {
			if (assignedNodeIds.has(node.id)) continue;

			if (node.parentId === db.id || node.parentId === dbDayId) {
				list.push(node.id);
				assignedNodeIds.add(node.id);
				node.parentId = db.id;
				continue;
			}

			if (node.data?.day_id && (node.data.day_id === dbDayId || node.data.day_id === db.id)) {
				list.push(node.id);
				assignedNodeIds.add(node.id);
				node.parentId = db.id;
				continue;
			}
		}
	}

	// Pass 2: Graph connectivity (follow outgoing & incoming edges within day boundaries)
	const dayBlockIdSet = new Set(dayBlocks.map((d) => d.id));
	for (let i = 0; i < dayBlocks.length; i++) {
		const db = dayBlocks[i];
		const list = dayChildrenMap.get(db.id)!;

		const queue = [db.id, ...list];
		const visited = new Set<string>(queue);

		while (queue.length > 0) {
			const curr = queue.shift()!;
			const currNode = clonedGraph.nodes.find((n) => n.id === curr);

			// Follow outgoing edges (do not cross into another dayBlock)
			const outgoing = clonedGraph.edges.filter((e) => e.source === curr);
			for (const edge of outgoing) {
				const tgt = edge.target;
				if (dayBlockIdSet.has(tgt) || (startNode && tgt === startNode.id)) continue;

				if (!visited.has(tgt) && !assignedNodeIds.has(tgt)) {
					visited.add(tgt);
					assignedNodeIds.add(tgt);
					list.push(tgt);
					queue.push(tgt);
				}
			}

			// Also pull in unassigned predecessor nodes connected directly into a day's child
			// (e.g. node added from palette and wired above an existing exercise)
			if (curr !== db.id && currNode?.type !== 'dayBlock') {
				const incoming = clonedGraph.edges.filter((e) => e.target === curr);
				for (const edge of incoming) {
					const src = edge.source;
					if (dayBlockIdSet.has(src) || (startNode && src === startNode.id)) continue;
					const srcNode = clonedGraph.nodes.find((n) => n.id === src);
					if (srcNode?.type === 'dayEnd') continue;

					if (!visited.has(src) && !assignedNodeIds.has(src)) {
						visited.add(src);
						assignedNodeIds.add(src);
						list.push(src);
						queue.push(src);
					}
				}
			}
		}
	}

	// Pass 2.5: Spatial containment (nodes visually dropped inside a dayBlock container)
	for (const node of clonedGraph.nodes) {
		if (assignedNodeIds.has(node.id)) continue;
		for (const db of dayBlocks) {
			const dbW = Number(db.data?.width) || opts.columnWidth;
			const dbH = Number(db.data?.height) || 500;
			if (
				node.position.x >= db.position.x - 40 &&
				node.position.x <= db.position.x + dbW + 40 &&
				node.position.y >= db.position.y - 40 &&
				node.position.y <= db.position.y + dbH + 40
			) {
				dayChildrenMap.get(db.id)!.push(node.id);
				assignedNodeIds.add(node.id);
				node.parentId = db.id;
				break;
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
	let firstDayWidth = opts.columnWidth;

	for (let dayIndex = 0; dayIndex < dayBlocks.length; dayIndex++) {
		const db = dayBlocks[dayIndex];
		const childIds = dayChildrenMap.get(db.id) || [];

		// Filter edges between these children for topological sorting and DAG traversal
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

		// Determine tracks in TOPOLOGICAL order (track 0 = main, track 1 = side branch, etc.)
		const tracks = new Map<string, number>();
		for (const cid of sortedIds) {
			tracks.set(cid, 0);
		}

		for (const cid of sortedIds) {
			const node = clonedGraph.nodes.find((n) => n.id === cid);
			if (node && (node.type === 'merge' || node.type === 'dayEnd')) {
				tracks.set(cid, 0);
			}

			const outgoing = childEdges.filter((e) => e.source === cid);
			const currentTrack = tracks.get(cid) || 0;

			if (outgoing.length >= 2) {
				// The primary edge keeps current track (success/false/output continues straight down)
				const primary =
					outgoing.find((e) => {
						const h = (e.sourceHandle || '').toLowerCase();
						return h === 'success' || h === 'false' || h === 'output' || h === 'default' || h === '';
					}) || outgoing[0];

				const secondaries = outgoing.filter((e) => e !== primary);
				// Only keep primary on currentTrack if it isn't a merge node forced to 0
				const primaryNode = clonedGraph.nodes.find((n) => n.id === primary.target);
				if (primaryNode?.type === 'merge' || primaryNode?.type === 'dayEnd') {
					tracks.set(primary.target, 0);
				} else {
					tracks.set(primary.target, currentTrack);
				}

				secondaries.forEach((e, idx) => {
					const secNode = clonedGraph.nodes.find((n) => n.id === e.target);
					if (secNode?.type !== 'merge' && secNode?.type !== 'dayEnd') {
						tracks.set(e.target, currentTrack + idx + 1);
					}
				});
			} else if (outgoing.length === 1) {
				const tgt = outgoing[0].target;
				const tgtNode = clonedGraph.nodes.find((n) => n.id === tgt);
				const incomingToTgt = childEdges.filter((e) => e.target === tgt);
				if (tgtNode && (tgtNode.type === 'merge' || tgtNode.type === 'dayEnd' || incomingToTgt.length > 1)) {
					tracks.set(tgt, 0);
				} else if (currentTrack > 0) {
					// Continue side branch on same side track until merge
					tracks.set(tgt, currentTrack);
				}
			}
		}

		const dayY = opts.startY;
		const headerH = measuredHeights?.get(`${db.id}__header`) ?? opts.dayHeaderHeight;
		const mainTrackX = currentDayX + (opts.columnWidth - opts.nodeWidth) / 2;
		const trackSpacing = opts.nodeWidth + 50;

		// Track last occupied bottom Y per track
		const lastYByTrack = new Map<number, number>();
		const nodePositionMap = new Map<string, { x: number; y: number }>();

		for (const cid of sortedIds) {
			const childNode = clonedGraph.nodes.find((n) => n.id === cid);
			if (!childNode) continue;
			if (childNode.type === 'dayEnd') continue; // placed at the end

			const track = tracks.get(cid) || 0;
			const cardH = getEstimatedNodeHeight(childNode, measuredHeights);

			// Calculate minimum Y clearly below the day header banner
			let minY = dayY + headerH + 40;
			const incoming = childEdges.filter((e) => e.target === cid);
			for (const edge of incoming) {
				const predPos = nodePositionMap.get(edge.source);
				const predNode = clonedGraph.nodes.find((n) => n.id === edge.source);
				if (predPos && predNode) {
					const predH = getEstimatedNodeHeight(predNode, measuredHeights);
					minY = Math.max(minY, predPos.y + predH + opts.nodeSpacingY);
				}
			}

			// Ensure we don't overlap with previous cards on the same track
			const prevTrackBottom = lastYByTrack.get(track) || 0;
			if (prevTrackBottom > 0) {
				minY = Math.max(minY, prevTrackBottom + opts.nodeSpacingY);
			}

			const posX = mainTrackX + track * trackSpacing;
			childNode.position = { x: posX, y: minY };
			childNode.parentId = db.id;

			nodePositionMap.set(cid, { x: posX, y: minY });
			lastYByTrack.set(track, minY + cardH);
		}

		// Align side-branch siblings cleanly on the same horizontal row
		for (const cid of sortedIds) {
			const childNode = clonedGraph.nodes.find((n) => n.id === cid);
			if (!childNode || childNode.type === 'dayEnd') continue;

			const outgoing = childEdges.filter((e) => e.source === cid);
			if (outgoing.length >= 2) {
				const targets = outgoing
					.map((e) => clonedGraph.nodes.find((n) => n.id === e.target))
					.filter((n): n is GraphNode => Boolean(n && n.type !== 'dayEnd' && n.type !== 'merge'));

				if (targets.length >= 2) {
					const maxY = Math.max(...targets.map((t) => t.position.y));
					for (const t of targets) {
						t.position.y = maxY;
						const track = tracks.get(t.id) || 0;
						const cardH = getEstimatedNodeHeight(t, measuredHeights);
						lastYByTrack.set(track, Math.max(lastYByTrack.get(track) || 0, maxY + cardH));
						nodePositionMap.set(t.id, { x: t.position.x, y: maxY });
					}
				}
			}
		}

		// Ensure all downstream nodes & track siblings never overlap after alignment
		let hasShift = true;
		let shiftPasses = 0;
		while (hasShift && shiftPasses < 15) {
			hasShift = false;
			shiftPasses++;
			const trackBottoms = new Map<number, number>();

			for (const cid of sortedIds) {
				const childNode = clonedGraph.nodes.find((n) => n.id === cid);
				if (!childNode || childNode.type === 'dayEnd') continue;

				const track = tracks.get(cid) || 0;
				const cardH = getEstimatedNodeHeight(childNode, measuredHeights);
				let requiredY = childNode.position.y;

				const incoming = childEdges.filter((e) => e.target === cid);
				for (const edge of incoming) {
					const predNode = clonedGraph.nodes.find((n) => n.id === edge.source);
					if (predNode) {
						const predH = getEstimatedNodeHeight(predNode, measuredHeights);
						requiredY = Math.max(requiredY, predNode.position.y + predH + opts.nodeSpacingY);
					}
				}

				const prevSameTrackBottom = trackBottoms.get(track) || 0;
				if (prevSameTrackBottom > 0) {
					requiredY = Math.max(requiredY, prevSameTrackBottom + opts.nodeSpacingY);
				}

				if (requiredY > childNode.position.y) {
					childNode.position.y = requiredY;
					nodePositionMap.set(cid, childNode.position);
					hasShift = true;
				}
				trackBottoms.set(track, childNode.position.y + cardH);
			}
		}

		// Place dayEnd at the bottom of the main track
		const dayEndNode = clonedGraph.nodes.find((n) => childIds.includes(n.id) && n.type === 'dayEnd');
		if (dayEndNode) {
			const otherChildNodes = clonedGraph.nodes.filter(
				(n) => childIds.includes(n.id) && n.id !== dayEndNode.id
			);
			const maxBottomY =
				otherChildNodes.length > 0
					? Math.max(...otherChildNodes.map((c) => c.position.y + getEstimatedNodeHeight(c, measuredHeights)))
					: dayY + headerH + 40;

			dayEndNode.position = {
				x: mainTrackX,
				y: maxBottomY + opts.nodeSpacingY
			};
			dayEndNode.parentId = db.id;
			nodePositionMap.set(dayEndNode.id, dayEndNode.position);
		}

		// Calculate total dayBlock bounding box
		const allChildNodes = clonedGraph.nodes.filter((n) => childIds.includes(n.id));
		const maxChildRight =
			allChildNodes.length > 0
				? Math.max(...allChildNodes.map((c) => c.position.x + opts.nodeWidth))
				: currentDayX + opts.columnWidth;
		const maxChildBottom =
			allChildNodes.length > 0
				? Math.max(...allChildNodes.map((c) => c.position.y + getEstimatedNodeHeight(c, measuredHeights)))
				: dayY + 480;

		const dayWidth = Math.max(opts.columnWidth, maxChildRight - currentDayX + 30);
		const totalHeight = Math.max(480, maxChildBottom - dayY + 36);

		if (dayIndex === 0) {
			firstDayWidth = dayWidth;
		}

		db.position = { x: currentDayX, y: dayY };
		db.data = {
			...db.data,
			width: dayWidth,
			height: totalHeight
		};

		currentDayX += dayWidth + opts.columnGap;
	}

	// Layout Start node centered cleanly above Day 1
	if (startNode) {
		const startH = getEstimatedNodeHeight(startNode, measuredHeights);
		startNode.position = {
			x: opts.startX + (firstDayWidth - 200) / 2,
			y: Math.max(20, opts.startY - startH - 56)
		};
	}

	return clonedGraph;
}
