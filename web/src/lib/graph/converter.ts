import type { WorkflowGraph, GraphNode, GraphEdge } from './types';

export function convertBlocksToGraph(
	workflowName: string,
	description: string = '',
	blocks: Array<{ id?: number; node_type_slug: string; position?: number; data: Record<string, any> }>
): WorkflowGraph {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: workflowName || 'Workout Routine',
		description,
		nodes: [],
		edges: [],
		variables: {}
	};

	let startNode: GraphNode = {
		id: 'node_start',
		type: 'start',
		position: { x: 80, y: 100 },
		data: { equipment_caps: { barbell: 72 } }
	};
	graph.nodes.push(startNode);

	let currentDayIndex = 0;
	let currentDayNodeId = '';
	let lastNodeId = 'node_start';
	let posX = 80;
	let posY = 100;
	const spacingX = 240;
	const spacingY = 140;
	let edgeCounter = 1;

	function addEdge(source: string, target: string, sourceHandle?: string, targetHandle?: string) {
		graph.edges.push({
			id: `edge_${edgeCounter++}`,
			source,
			target,
			sourceHandle: sourceHandle || 'output',
			targetHandle: targetHandle || 'input'
		});
	}

	function ensureDayBlock(title?: string, subtitle?: string): string {
		currentDayIndex++;
		const dayId = `day_${currentDayIndex}`;
		const nodeId = `node_day_${currentDayIndex}`;
		posX += spacingX;
		posY = 100 + (currentDayIndex - 1) * spacingY * 3;

		const dayNode: GraphNode = {
			id: nodeId,
			type: 'dayBlock',
			position: { x: posX, y: posY },
			data: {
				day_id: dayId,
				name: title || `Day ${currentDayIndex}`,
				subtitle: subtitle || '',
				estimated_minutes: 60
			}
		};
		graph.nodes.push(dayNode);
		if (lastNodeId) {
			addEdge(lastNodeId, nodeId);
		}
		lastNodeId = nodeId;
		currentDayNodeId = nodeId;
		return nodeId;
	}

	for (let i = 0; i < blocks.length; i++) {
		const b = blocks[i];
		const slug = (b.node_type_slug || '').toLowerCase();

		switch (slug) {
			case 'section': {
				const kind = b.data?.kind || '';
				if (kind === 'day' || kind === '' || !currentDayNodeId) {
					ensureDayBlock(b.data?.title, b.data?.subtitle);
				}
				break;
			}
			case 'exercise': {
				if (!currentDayNodeId) ensureDayBlock('Day 1');
				posX += spacingX;
				const nodeId = `node_ex_${i + 1}`;
				const exNode: GraphNode = {
					id: nodeId,
					type: 'exerciseBlock',
					position: { x: posX, y: posY },
					data: {
						exercise_name: b.data?.exercise_name || '',
						sets: Number(b.data?.sets) || 3,
						reps: String(b.data?.reps || '5'),
						min_reps: Number(b.data?.min_reps) || 0,
						max_reps: Number(b.data?.max_reps) || 0,
						target_load: Number(b.data?.target_load ?? b.data?.load ?? b.data?.load_value ?? 0),
						load_unit: b.data?.load_unit || 'kg',
						rest_seconds: Number(b.data?.rest_seconds) || 90,
						notes: b.data?.notes || '',
						max_load: Number(b.data?.max_load) || 0,
						increment: Number(b.data?.increment) || 2.5,
						progression_type: b.data?.progression_type || ''
					}
				};
				graph.nodes.push(exNode);
				addEdge(lastNodeId, nodeId);
				lastNodeId = nodeId;
				break;
			}
			case 'superset': {
				if (!currentDayNodeId) ensureDayBlock('Day 1');
				posX += spacingX;
				const nodeId = `node_super_${i + 1}`;
				const superNode: GraphNode = {
					id: nodeId,
					type: 'superset',
					position: { x: posX, y: posY },
					data: { ...b.data }
				};
				graph.nodes.push(superNode);
				addEdge(lastNodeId, nodeId);
				lastNodeId = nodeId;
				break;
			}
			case 'exercise_timed': {
				if (!currentDayNodeId) ensureDayBlock('Day 1');
				posX += spacingX;
				const nodeId = `node_timed_${i + 1}`;
				const timedNode: GraphNode = {
					id: nodeId,
					type: 'exercise_timed',
					position: { x: posX, y: posY },
					data: { ...b.data }
				};
				graph.nodes.push(timedNode);
				addEdge(lastNodeId, nodeId);
				lastNodeId = nodeId;
				break;
			}
			case 'rest': {
				if (!currentDayNodeId) ensureDayBlock('Day 1');
				posX += spacingX;
				const nodeId = `node_rest_${i + 1}`;
				const restNode: GraphNode = {
					id: nodeId,
					type: 'rest',
					position: { x: posX, y: posY },
					data: { ...b.data }
				};
				graph.nodes.push(restNode);
				addEdge(lastNodeId, nodeId);
				lastNodeId = nodeId;
				break;
			}
		}
	}

	if (currentDayNodeId) {
		posX += spacingX;
		const dayEndNode: GraphNode = {
			id: `node_day_end_${currentDayIndex}`,
			type: 'dayEnd',
			position: { x: posX, y: posY },
			data: { advance_day: true }
		};
		graph.nodes.push(dayEndNode);
		addEdge(lastNodeId, dayEndNode.id);
	}

	return graph;
}

export function convertGraphToBlocks(graph: WorkflowGraph): Array<{
	node_type_slug: string;
	position: number;
	data: Record<string, any>;
}> {
	if (!graph || !graph.nodes) return [];

	const nodeMap = new Map(graph.nodes.map((n) => [n.id, n]));
	const outgoingEdges = new Map<string, GraphEdge[]>();
	for (const edge of graph.edges) {
		if (!outgoingEdges.has(edge.source)) outgoingEdges.set(edge.source, []);
		outgoingEdges.get(edge.source)!.push(edge);
	}

	const dayNodes = graph.nodes.filter((n) => n.type === 'dayBlock');
	const blocks: Array<{ node_type_slug: string; position: number; data: Record<string, any> }> = [];
	let pos = 0;
	const visited = new Set<string>();

	function addBlock(slug: string, data: Record<string, any>) {
		blocks.push({
			node_type_slug: slug,
			position: pos++,
			data: structuredClone(data)
		});
	}

	for (const day of dayNodes) {
		addBlock('section', {
			kind: 'day',
			title: day.data?.name || day.data?.day_id || 'Workout Day',
			subtitle: day.data?.subtitle || ''
		});

		const queue = [day.id];
		while (queue.length > 0) {
			const currId = queue.shift()!;
			const edges = outgoingEdges.get(currId) || [];

			for (const edge of edges) {
				const tgtId = edge.target;
				if (visited.has(tgtId)) continue;
				const tgtNode = nodeMap.get(tgtId);
				if (!tgtNode) continue;

				switch (tgtNode.type) {
					case 'exerciseBlock':
					case 'exercise':
						visited.add(tgtId);
						addBlock('exercise', tgtNode.data);
						queue.push(tgtId);
						break;
					case 'superset':
						visited.add(tgtId);
						addBlock('superset', tgtNode.data);
						queue.push(tgtId);
						break;
					case 'exercise_timed':
						visited.add(tgtId);
						addBlock('exercise_timed', tgtNode.data);
						queue.push(tgtId);
						break;
					case 'rest':
						visited.add(tgtId);
						addBlock('rest', tgtNode.data);
						queue.push(tgtId);
						break;
					case 'dayEnd':
						visited.add(tgtId);
						break;
					case 'ifFailed':
					case 'ifCondition':
					case 'switchCase':
					case 'merge':
						visited.add(tgtId);
						queue.push(tgtId);
						break;
				}
			}
		}
	}

	return blocks;
}

