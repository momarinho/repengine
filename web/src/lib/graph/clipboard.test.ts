import test from 'node:test';
import assert from 'node:assert/strict';
import {
	GRAPH_CLIPBOARD_KIND,
	instantiateClipboardPayload,
	parseClipboardPayload,
	serializeSelectionToClipboard
} from './clipboard.ts';
import type { WorkflowGraph } from './types.ts';

function sampleGraph(): WorkflowGraph {
	return {
		version: '2.0',
		name: 'Test Routine',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{
				id: 'day_node_1',
				type: 'dayBlock',
				position: { x: 80, y: 200 },
				data: { day_id: 'day_1', name: 'Day 1' }
			},
			{
				id: 'ex_1',
				type: 'exerciseBlock',
				parentId: 'day_node_1',
				position: { x: 110, y: 340 },
				data: { exercise_name: 'Bench Press', sets: 3, reps: '5', target_load: 60 }
			},
			{
				id: 'chk_1',
				type: 'ifFailed',
				parentId: 'day_node_1',
				position: { x: 110, y: 500 },
				data: { exercise_name: 'Bench Press' }
			},
			{
				id: 'adj_1',
				type: 'adjustWeight',
				parentId: 'day_node_1',
				position: { x: 110, y: 640 },
				data: { exercise_name: 'Bench Press', delta: 2.5 }
			}
		],
		edges: [
			{ id: 'e0', source: 'start', target: 'day_node_1' },
			{ id: 'e1', source: 'day_node_1', target: 'ex_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e2', source: 'ex_1', target: 'chk_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e3', source: 'chk_1', target: 'adj_1', sourceHandle: 'success', targetHandle: 'input' }
		]
	};
}

test('serializeSelectionToClipboard preserves internal edges, omits start, and expands dayBlock children', () => {
	const g = sampleGraph();

	const resSubgraph = serializeSelectionToClipboard(g, new Set(['start', 'ex_1', 'chk_1']));
	assert.equal(resSubgraph.nodeCount, 2);
	assert.equal(resSubgraph.edgeCount, 1);
	assert.equal(resSubgraph.payload.kind, GRAPH_CLIPBOARD_KIND);
	assert.equal(resSubgraph.payload.edges[0].source, 'ex_1');
	assert.equal(resSubgraph.payload.edges[0].target, 'chk_1');

	const resDay = serializeSelectionToClipboard(g, new Set(['day_node_1']));
	assert.equal(resDay.nodeCount, 4);
	assert.equal(resDay.edgeCount, 3);
});

test('parseClipboardPayload accepts envelope, node array, or single node JSON', () => {
	const single = parseClipboardPayload(
		JSON.stringify({ type: 'rest', data: { duration: 120 } })
	);
	assert.ok(single);
	assert.equal(single.nodes.length, 1);
	assert.equal(single.nodes[0].type, 'rest');

	const arr = parseClipboardPayload(
		JSON.stringify([
			{ id: 'a', type: 'exerciseBlock', data: { exercise_name: 'Squat' } },
			{ id: 's', type: 'start', data: {} }
		])
	);
	assert.ok(arr);
	assert.equal(arr.nodes.length, 1);
	assert.equal(arr.nodes[0].data.exercise_name, 'Squat');

	assert.equal(parseClipboardPayload('not json'), null);
	assert.equal(parseClipboardPayload('{}'), null);
});

test('instantiateClipboardPayload remaps IDs, parentIds, edges, and generates unique day_id', () => {
	const g = sampleGraph();
	const serialized = serializeSelectionToClipboard(g, new Set(['day_node_1']));
	const parsed = parseClipboardPayload(serialized.json)!;

	const inst = instantiateClipboardPayload(parsed, g, { offset: { x: 420, y: 0 } });
	assert.equal(inst.nodes.length, 4);
	assert.equal(inst.edges.length, 3);

	const newDay = inst.nodes.find((n) => n.type === 'dayBlock')!;
	assert.notEqual(newDay.id, 'day_node_1');
	assert.equal(newDay.data.day_id, 'day_2');
	assert.equal(newDay.position.x, 500);

	const newEx = inst.nodes.find((n) => n.type === 'exerciseBlock')!;
	assert.equal(newEx.parentId, newDay.id);

	const edgeDayToEx = inst.edges.find((e) => e.source === newDay.id && e.target === newEx.id);
	assert.ok(edgeDayToEx);
});
