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

test('autoLayoutGraph cleanly handles unassigned/disjoint nodes without leaving orphans', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Routine with Unassigned Nodes',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_1', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 1' } },
			{ id: 'node_ex_1', type: 'exerciseBlock', position: { x: -500, y: 200 }, data: { exercise_name: 'Deadlift' } },
			{ id: 'node_super_2', type: 'superset', position: { x: -300, y: 400 }, data: { exercise_a_name: 'Pull-up', exercise_b_name: 'Lunge' } },
			{ id: 'node_rest_3', type: 'rest', position: { x: -200, y: 600 }, data: { duration: 90 } },
			{ id: 'day_end_1', type: 'dayEnd', position: { x: 0, y: 0 }, data: { label: 'Day 1 Complete' } },
			{ id: 'day_2', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 2' } },
			{ id: 'node_ex_4', type: 'exerciseBlock', position: { x: 500, y: 200 }, data: { exercise_name: 'Squat' } }
		],
		edges: [
			{ id: 'e1', source: 'day_1', target: 'node_ex_1' },
			{ id: 'e2', source: 'node_ex_1', target: 'node_super_2' },
			{ id: 'e3', source: 'node_super_2', target: 'node_rest_3' },
			{ id: 'e4', source: 'node_rest_3', target: 'day_end_1' },
			{ id: 'e5', source: 'day_end_1', target: 'day_2' },
			{ id: 'e6', source: 'day_2', target: 'node_ex_4' }
		]
	};

	const layouted = autoLayoutGraph(graph);

	const d1 = layouted.nodes.find((n) => n.id === 'day_1')!;
	const ex1 = layouted.nodes.find((n) => n.id === 'node_ex_1')!;
	const sup2 = layouted.nodes.find((n) => n.id === 'node_super_2')!;
	const rest3 = layouted.nodes.find((n) => n.id === 'node_rest_3')!;
	const end1 = layouted.nodes.find((n) => n.id === 'day_end_1')!;
	const start = layouted.nodes.find((n) => n.id === 'start')!;

	// All Day 1 children must have parentId set to day_1
	assert.equal(ex1.parentId, 'day_1');
	assert.equal(sup2.parentId, 'day_1');
	assert.equal(rest3.parentId, 'day_1');
	assert.equal(end1.parentId, 'day_1');

	// All Day 1 children must share the centered X coordinate inside Day 1
	assert.equal(ex1.position.x, 80 + 30);
	assert.equal(sup2.position.x, 80 + 30);
	assert.equal(rest3.position.x, 80 + 30);
	assert.equal(end1.position.x, 80 + 30);

	// They must be ordered vertically with no negative coordinates
	assert.ok(ex1.position.y > d1.position.y);
	assert.ok(sup2.position.y > ex1.position.y);
	assert.ok(rest3.position.y > sup2.position.y);
	assert.ok(end1.position.y > rest3.position.y);

	// Start node must be above Day 1
	assert.equal(start.position.y, 35);
	assert.ok(start.position.y < d1.position.y);
});
