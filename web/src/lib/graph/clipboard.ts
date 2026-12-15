import { clonePlain } from './autoLayout.ts';
import type { GraphEdge, GraphNode, Position, WorkflowGraph } from './types.ts';

export const GRAPH_CLIPBOARD_KIND = 'repengine-graph-selection';
export const GRAPH_CLIPBOARD_VERSION = '2.0';

export interface GraphClipboardPayload {
	kind: typeof GRAPH_CLIPBOARD_KIND;
	version: string;
	nodes: GraphNode[];
	edges: GraphEdge[];
}

export interface SerializedSelectionResult {
	payload: GraphClipboardPayload;
	json: string;
	nodeCount: number;
	edgeCount: number;
}

export interface InstantiateClipboardOptions {
	anchor?: Position;
	offset?: Position;
}

export interface InstantiatedClipboardResult {
	nodes: GraphNode[];
	edges: GraphEdge[];
	newIds: Set<string>;
}

/**
 * Serializes selected nodes (expanding dayBlock children and preserving internal edges)
 * into a portable RepEngine Graph Selection JSON envelope.
 */
export function serializeSelectionToClipboard(
	graph: Pick<WorkflowGraph, 'nodes' | 'edges'>,
	selectedNodeIds: Set<string>
): SerializedSelectionResult {
	const includedIds = new Set<string>();

	for (const node of graph.nodes) {
		if (!selectedNodeIds.has(node.id) || node.type === 'start') continue;
		includedIds.add(node.id);

		if (node.type === 'dayBlock') {
			const dayKey = typeof node.data?.day_id === 'string' ? node.data.day_id : '';
			for (const child of graph.nodes) {
				if (child.type === 'start') continue;
				if (child.parentId === node.id || (dayKey && child.parentId === dayKey)) {
					includedIds.add(child.id);
				}
			}
		}
	}

	const nodes = graph.nodes
		.filter((n) => includedIds.has(n.id))
		.map((n) => clonePlain(n));

	const edges = graph.edges
		.filter((e) => includedIds.has(e.source) && includedIds.has(e.target))
		.map((e) => clonePlain(e));

	const payload: GraphClipboardPayload = {
		kind: GRAPH_CLIPBOARD_KIND,
		version: GRAPH_CLIPBOARD_VERSION,
		nodes,
		edges
	};

	return {
		payload,
		json: JSON.stringify(payload, null, 2),
		nodeCount: nodes.length,
		edgeCount: edges.length
	};
}

function normalizeRawNode(raw: unknown, fallbackIdx: number): GraphNode | null {
	if (!raw || typeof raw !== 'object') return null;
	const candidate = raw as Record<string, unknown>;
	if (typeof candidate.type !== 'string' || !candidate.type.trim()) return null;
	const type = candidate.type.trim();
	if (type === 'start') return null;

	const id =
		typeof candidate.id === 'string' && candidate.id.trim()
			? candidate.id.trim()
			: `clipboard_${type}_${fallbackIdx}`;

	const rawPos = candidate.position as Record<string, unknown> | undefined;
	const position: Position = {
		x: typeof rawPos?.x === 'number' && Number.isFinite(rawPos.x) ? rawPos.x : 0,
		y: typeof rawPos?.y === 'number' && Number.isFinite(rawPos.y) ? rawPos.y : fallbackIdx * 140
	};

	const data =
		candidate.data && typeof candidate.data === 'object' && !Array.isArray(candidate.data)
			? clonePlain(candidate.data as Record<string, unknown>)
			: {};

	const node: GraphNode = {
		id,
		type,
		position,
		data
	};

	if (typeof candidate.parentId === 'string' && candidate.parentId.trim()) {
		node.parentId = candidate.parentId.trim();
	}
	if (candidate.style && typeof candidate.style === 'object' && !Array.isArray(candidate.style)) {
		node.style = clonePlain(candidate.style as Record<string, unknown>);
	}

	return node;
}

function normalizeRawEdge(raw: unknown, fallbackIdx: number): GraphEdge | null {
	if (!raw || typeof raw !== 'object') return null;
	const candidate = raw as Record<string, unknown>;
	if (typeof candidate.source !== 'string' || typeof candidate.target !== 'string') return null;
	const source = candidate.source.trim();
	const target = candidate.target.trim();
	if (!source || !target) return null;

	const edge: GraphEdge = {
		id:
			typeof candidate.id === 'string' && candidate.id.trim()
				? candidate.id.trim()
				: `clipboard_edge_${fallbackIdx}`,
		source,
		target
	};
	if (typeof candidate.sourceHandle === 'string' && candidate.sourceHandle.trim()) {
		edge.sourceHandle = candidate.sourceHandle.trim();
	}
	if (typeof candidate.targetHandle === 'string' && candidate.targetHandle.trim()) {
		edge.targetHandle = candidate.targetHandle.trim();
	}
	return edge;
}

/**
 * Tolerantly parses clipboard JSON representing a graph selection, node array, or single node.
 */
export function parseClipboardPayload(text: string): GraphClipboardPayload | null {
	if (!text || !text.trim()) return null;

	let parsed: unknown;
	try {
		parsed = JSON.parse(text.trim());
	} catch {
		return null;
	}

	if (!parsed || typeof parsed !== 'object') return null;

	let rawNodes: unknown[] = [];
	let rawEdges: unknown[] = [];

	if (Array.isArray(parsed)) {
		rawNodes = parsed;
	} else {
		const obj = parsed as Record<string, unknown>;
		if (Array.isArray(obj.nodes)) {
			rawNodes = obj.nodes;
			rawEdges = Array.isArray(obj.edges) ? obj.edges : [];
		} else if (typeof obj.type === 'string') {
			rawNodes = [obj];
		} else {
			return null;
		}
	}

	const nodes: GraphNode[] = [];
	for (let i = 0; i < rawNodes.length; i++) {
		const normalized = normalizeRawNode(rawNodes[i], i);
		if (normalized) nodes.push(normalized);
	}

	if (nodes.length === 0) return null;

	const nodeIds = new Set(nodes.map((n) => n.id));
	const edges: GraphEdge[] = [];
	for (let i = 0; i < rawEdges.length; i++) {
		const normalized = normalizeRawEdge(rawEdges[i], i);
		if (normalized && nodeIds.has(normalized.source) && nodeIds.has(normalized.target)) {
			edges.push(normalized);
		}
	}

	return {
		kind: GRAPH_CLIPBOARD_KIND,
		version: GRAPH_CLIPBOARD_VERSION,
		nodes,
		edges
	};
}

/**
 * Instantiates parsed clipboard nodes & edges with fresh unique IDs, unique day_ids,
 * remapped parentId/edges, and positioned either around `anchor` or shifted by `offset`.
 */
export function instantiateClipboardPayload(
	payload: GraphClipboardPayload,
	existingGraph: Pick<WorkflowGraph, 'nodes'>,
	options: InstantiateClipboardOptions = {}
): InstantiatedClipboardResult {
	const existingIds = new Set(existingGraph.nodes.map((n) => n.id));
	const usedDayIds = new Set<string>();
	for (const n of existingGraph.nodes) {
		if (n.type === 'dayBlock') {
			const did = typeof n.data?.day_id === 'string' ? n.data.day_id : n.id;
			if (did) usedDayIds.add(did);
		}
	}

	const baseTs = Date.now();
	const idMap = new Map<string, string>();
	const dayKeyToNewId = new Map<string, string>();
	let seq = 0;

	const nextUniqueId = (type: string): string => {
		let candidate = `node_${type}_${baseTs}_${seq++}`;
		while (existingIds.has(candidate) || Array.from(idMap.values()).includes(candidate)) {
			candidate = `node_${type}_${baseTs}_${seq++}`;
		}
		return candidate;
	};

	const nextUniqueDayId = (): string => {
		let idx = usedDayIds.size + 1;
		let candidate = `day_${idx}`;
		while (usedDayIds.has(candidate)) {
			idx += 1;
			candidate = `day_${idx}`;
		}
		usedDayIds.add(candidate);
		return candidate;
	};

	for (const n of payload.nodes) {
		const newId = nextUniqueId(n.type);
		idMap.set(n.id, newId);
		if (n.type === 'dayBlock') {
			dayKeyToNewId.set(n.id, newId);
			if (typeof n.data?.day_id === 'string' && n.data.day_id) {
				dayKeyToNewId.set(n.data.day_id, newId);
			}
		}
	}

	// Calculate translation delta
	let dx = options.offset?.x ?? 40;
	let dy = options.offset?.y ?? 40;
	if (options.anchor && payload.nodes.length > 0) {
		let minX = Infinity;
		let minY = Infinity;
		let maxX = -Infinity;
		let maxY = -Infinity;
		for (const n of payload.nodes) {
			minX = Math.min(minX, n.position.x);
			minY = Math.min(minY, n.position.y);
			maxX = Math.max(maxX, n.position.x + 320);
			maxY = Math.max(maxY, n.position.y + 130);
		}
		const centerX = (minX + maxX) / 2;
		const centerY = (minY + maxY) / 2;
		dx = Math.round((options.anchor.x - centerX) / 20) * 20;
		dy = Math.round((options.anchor.y - centerY) / 20) * 20;
	}

	const newIds = new Set<string>();
	const nodes: GraphNode[] = payload.nodes.map((orig) => {
		const newId = idMap.get(orig.id)!;
		newIds.add(newId);
		const data = clonePlain(orig.data || {});

		if (orig.type === 'dayBlock') {
			const newDayId = nextUniqueDayId();
			data.day_id = newDayId;
		}

		let parentId: string | undefined;
		if (orig.parentId) {
			if (dayKeyToNewId.has(orig.parentId)) {
				parentId = dayKeyToNewId.get(orig.parentId);
			} else if (existingIds.has(orig.parentId)) {
				parentId = orig.parentId;
			}
		}

		const cloned: GraphNode = {
			id: newId,
			type: orig.type,
			position: {
				x: orig.position.x + dx,
				y: orig.position.y + dy
			},
			data
		};
		if (parentId) cloned.parentId = parentId;
		if (orig.style) cloned.style = clonePlain(orig.style);
		return cloned;
	});

	const edges: GraphEdge[] = [];
	let edgeSeq = 0;
	for (const e of payload.edges) {
		const newSource = idMap.get(e.source);
		const newTarget = idMap.get(e.target);
		if (!newSource || !newTarget) continue;
		edges.push({
			id: `edge_${baseTs}_${edgeSeq++}`,
			source: newSource,
			target: newTarget,
			...(e.sourceHandle ? { sourceHandle: e.sourceHandle } : {}),
			...(e.targetHandle ? { targetHandle: e.targetHandle } : {})
		});
	}

	return { nodes, edges, newIds };
}
