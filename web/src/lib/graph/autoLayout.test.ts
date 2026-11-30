import test from 'node:test';
import assert from 'node:assert/strict';
import { autoLayoutGraph, topologicalSort } from './autoLayout.ts';
import type { WorkflowGraph } from './types.ts';

test('topologicalSort sorts nodes respecting directed edge dependencies', () => {
	const nodeIds = ['C', 'A', 'B'];
	const edges = [
		{ id: 'e1', source: 'A', target: 'B' },
		{ id: 'e2', source: 'B', target: 'C' }
	];
	const sorted = topologicalSort(nodeIds, edges);
	assert.deepEqual(sorted, ['A', 'B', 'C']);
});

test('autoLayoutGraph organizes days in horizontal columns and exercises in vertical stacks', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: '3-Day Split',
		nodes: [
			{ id: 'node_start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_1', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 1 - Push' } },
			{ id: 'ex_1_1', type: 'exerciseBlock', parentId: 'day_1', position: { x: 0, y: 0 }, data: { exercise_name: 'Bench Press' } },
			{ id: 'ex_1_2', type: 'exerciseBlock', parentId: 'day_1', position: { x: 0, y: 0 }, data: { exercise_name: 'Overhead Press' } },
			{ id: 'end_1', type: 'dayEnd', parentId: 'day_1', position: { x: 0, y: 0 }, data: { label: 'Day 1 Done' } },
			{ id: 'day_2', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 2 - Pull' } },
			{ id: 'ex_2_1', type: 'exerciseBlock', parentId: 'day_2', position: { x: 0, y: 0 }, data: { exercise_name: 'Deadlift' } },
			{ id: 'end_2', type: 'dayEnd', parentId: 'day_2', position: { x: 0, y: 0 }, data: { label: 'Day 2 Done' } }
		],
		edges: [
			{ id: 'e0', source: 'node_start', target: 'day_1' },
			{ id: 'e1', source: 'day_1', target: 'ex_1_1' },
			{ id: 'e2', source: 'ex_1_1', target: 'ex_1_2' },
			{ id: 'e3', source: 'ex_1_2', target: 'end_1' },
			{ id: 'e4', source: 'end_1', target: 'day_2' },
			{ id: 'e5', source: 'day_2', target: 'ex_2_1' },
			{ id: 'e6', source: 'ex_2_1', target: 'end_2' }
		]
	};

	const layouted = autoLayoutGraph(graph);

	const d1 = layouted.nodes.find((n) => n.id === 'day_1')!;
	const d2 = layouted.nodes.find((n) => n.id === 'day_2')!;
	const ex11 = layouted.nodes.find((n) => n.id === 'ex_1_1')!;
	const ex12 = layouted.nodes.find((n) => n.id === 'ex_1_2')!;
	const end1 = layouted.nodes.find((n) => n.id === 'end_1')!;

	// Day 2 should be in a separate column to the right of Day 1
	assert.ok(d2.position.x > d1.position.x, 'Day 2 should have higher X than Day 1');
	assert.equal(d1.position.x, 80);
	assert.equal(d2.position.x, 80 + 380 + 80); // startX + columnWidth + columnGap

	// Inside Day 1, exercises must be stacked vertically (Y increases)
	assert.ok(ex11.position.y < ex12.position.y, 'ex1_1 should be above ex1_2');
	assert.ok(ex12.position.y < end1.position.y, 'ex1_2 should be above end1');

	// Inside Day 1, children must share the same X column centered inside Day 1
	assert.equal(ex11.position.x, ex12.position.x);
	assert.ok(ex11.position.x > d1.position.x);

	// Day 1 container must have height and width set
	assert.equal(d1.data.width, 380);
	assert.ok(Number(d1.data.height) >= 480);
});
