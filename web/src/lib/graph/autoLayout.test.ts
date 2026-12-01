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

	// Start node must sit completely above Day 1 without overlapping it
	assert.ok(start.position.y >= 20);
	assert.ok(start.position.y + 122 < d1.position.y);
});

test('autoLayoutGraph positions side branches horizontally and aligns sibling branches', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Branching Workout',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_1', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 1' } },
			{ id: 'ex_deadlift', type: 'exerciseBlock', position: { x: 0, y: 0 }, data: { exercise_name: 'Deadlift' } },
			{ id: 'check_failed', type: 'ifFailed', position: { x: 0, y: 0 }, data: {} },
			{ id: 'adj_success', type: 'adjustWeight', position: { x: 0, y: 0 }, data: { delta: 5 } },
			{ id: 'adj_failed', type: 'adjustWeight', position: { x: 0, y: 0 }, data: { delta: 0 } },
			{ id: 'merge_dl', type: 'merge', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_end_1', type: 'dayEnd', position: { x: 0, y: 0 }, data: { label: 'Day 1 Complete' } },
			{ id: 'day_2', type: 'dayBlock', position: { x: 0, y: 0 }, data: { name: 'Day 2' } },
			{ id: 'ex_squat', type: 'exerciseBlock', position: { x: 0, y: 0 }, data: { exercise_name: 'Squat' } }
		],
		edges: [
			{ id: 'e1', source: 'day_1', target: 'ex_deadlift' },
			{ id: 'e2', source: 'ex_deadlift', target: 'check_failed' },
			{ id: 'e3', source: 'check_failed', target: 'adj_success', sourceHandle: 'success' },
			{ id: 'e4', source: 'check_failed', target: 'adj_failed', sourceHandle: 'failed' },
			{ id: 'e5', source: 'adj_success', target: 'merge_dl' },
			{ id: 'e6', source: 'adj_failed', target: 'merge_dl' },
			{ id: 'e7', source: 'merge_dl', target: 'day_end_1' },
			{ id: 'e8', source: 'day_end_1', target: 'day_2' },
			{ id: 'e9', source: 'day_2', target: 'ex_squat' }
		]
	};

	const layouted = autoLayoutGraph(graph);

	const d1 = layouted.nodes.find((n) => n.id === 'day_1')!;
	const d2 = layouted.nodes.find((n) => n.id === 'day_2')!;
	const checkFailed = layouted.nodes.find((n) => n.id === 'check_failed')!;
	const adjSuccess = layouted.nodes.find((n) => n.id === 'adj_success')!;
	const adjFailed = layouted.nodes.find((n) => n.id === 'adj_failed')!;
	const mergeDl = layouted.nodes.find((n) => n.id === 'merge_dl')!;
	const end1 = layouted.nodes.find((n) => n.id === 'day_end_1')!;

	// adjSuccess should be on Track 0 (aligned with check_failed and merge_dl)
	assert.equal(adjSuccess.position.x, checkFailed.position.x);
	assert.equal(mergeDl.position.x, checkFailed.position.x);
	assert.equal(end1.position.x, checkFailed.position.x);

	// adjFailed should be offset to the right on Track 1 (greater X than adjSuccess)
	assert.ok(adjFailed.position.x >= adjSuccess.position.x + 320);

	// Both sibling branches should start at the same vertical level
	assert.equal(adjSuccess.position.y, adjFailed.position.y);

	// merge_dl should be placed below both branch cards
	assert.ok(mergeDl.position.y > adjSuccess.position.y);

	// Day 1 container should expand in width to enclose the branch
	assert.ok(Number(d1.data.width) >= 700);

	// Day 2 must start to the right of Day 1's expanded container
	assert.ok(d2.position.x >= d1.position.x + Number(d1.data.width));
});

test('autoLayoutGraph restores collapsed multi-day graph into distinct day columns with 0 orphans', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Multi-Day Routine',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'node_day_1', type: 'dayBlock', position: { x: 80, y: 140 }, data: { day_id: 'day_1', name: 'Day 1' } },
			{ id: 'node_d1_ex', type: 'exerciseBlock', parentId: 'node_day_1', position: { x: 80, y: 50 }, data: { exercise_name: 'Deadlift' } },
			{ id: 'node_d1_end', type: 'dayEnd', parentId: 'node_day_1', position: { x: 80, y: 150 }, data: { label: 'Day 1 Complete' } },
			{ id: 'node_day_2', type: 'dayBlock', position: { x: 900, y: 140 }, data: { day_id: 'day_2', name: 'Day 2' } },
			{ id: 'node_d2_ex', type: 'exerciseBlock', parentId: 'node_day_2', position: { x: 80, y: 250 }, data: { exercise_name: 'Squat' } },
			{ id: 'node_d2_end', type: 'dayEnd', parentId: 'node_day_2', position: { x: 80, y: 350 }, data: { label: 'Day 2 Complete' } },
			{ id: 'node_day_3', type: 'dayBlock', position: { x: 1720, y: 140 }, data: { day_id: 'day_3', name: 'Day 3' } },
			{ id: 'node_d3_ex', type: 'exerciseBlock', parentId: 'node_day_3', position: { x: 80, y: 450 }, data: { exercise_name: 'Bench Press' } },
			{ id: 'node_d3_end', type: 'dayEnd', parentId: 'node_day_3', position: { x: 80, y: 550 }, data: { label: 'Day 3 Complete' } }
		],
		edges: [
			{ id: 'e1', source: 'node_day_1', target: 'node_d1_ex' },
			{ id: 'e2', source: 'node_d1_ex', target: 'node_d1_end' },
			{ id: 'e3', source: 'node_d1_end', target: 'node_day_2' },
			{ id: 'e4', source: 'node_day_2', target: 'node_d2_ex' },
			{ id: 'e5', source: 'node_d2_ex', target: 'node_d2_end' },
			{ id: 'e6', source: 'node_d2_end', target: 'node_day_3' },
			{ id: 'e7', source: 'node_day_3', target: 'node_d3_ex' },
			{ id: 'e8', source: 'node_d3_ex', target: 'node_d3_end' }
		]
	};

	const layouted = autoLayoutGraph(graph);

	const d1 = layouted.nodes.find((n) => n.id === 'node_day_1')!;
	const d2 = layouted.nodes.find((n) => n.id === 'node_day_2')!;
	const d3 = layouted.nodes.find((n) => n.id === 'node_day_3')!;

	const d1Ex = layouted.nodes.find((n) => n.id === 'node_d1_ex')!;
	const d2Ex = layouted.nodes.find((n) => n.id === 'node_d2_ex')!;
	const d3Ex = layouted.nodes.find((n) => n.id === 'node_d3_ex')!;

	// Each exercise must be inside its respective day column
	assert.ok(d1Ex.position.x >= d1.position.x && d1Ex.position.x < d2.position.x);
	assert.ok(d2Ex.position.x >= d2.position.x && d2Ex.position.x < d3.position.x);
	assert.ok(d3Ex.position.x >= d3.position.x);

	// Days must be spaced side by side horizontally
	assert.ok(d2.position.x > d1.position.x);
	assert.ok(d3.position.x > d2.position.x);
});

function wrapDeepProxy<T extends object>(obj: T): T {
	return new Proxy(obj, {
		get(target, prop, receiver) {
			const val = Reflect.get(target, prop, receiver);
			if (val !== null && typeof val === 'object') {
				return wrapDeepProxy(val);
			}
			return val;
		}
	});
}

test('autoLayoutGraph handles Svelte-like Proxy objects without DataCloneError and preserves non-overlapping heights', () => {
	const rawGraph: WorkflowGraph = {
		version: '2.0',
		name: 'Proxy Test',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'd1', type: 'dayBlock', position: { x: 80, y: 200 }, data: { day_id: 'day_1', name: 'Day 1' } },
			{ id: 'rest_1', type: 'rest', parentId: 'd1', position: { x: 110, y: 250 }, data: { rest_seconds: 90 } },
			{ id: 'ex_1', type: 'exerciseBlock', parentId: 'd1', position: { x: 110, y: 300 }, data: { exercise_name: 'Deadlift', max_load: 72 } },
			{ id: 'cond_1', type: 'ifFailed', parentId: 'd1', position: { x: 110, y: 400 }, data: {} },
			{ id: 'adj_ok', type: 'adjustWeight', parentId: 'd1', position: { x: 110, y: 500 }, data: { delta: 5 } },
			{ id: 'adj_fail', type: 'adjustWeight', parentId: 'd1', position: { x: 500, y: 500 }, data: { delta: 0 } },
			{ id: 'merge_1', type: 'merge', parentId: 'd1', position: { x: 110, y: 600 }, data: {} }
		],
		edges: [
			{ id: 'e0', source: 'start', target: 'd1' },
			{ id: 'e1', source: 'd1', target: 'rest_1' },
			{ id: 'e2', source: 'rest_1', target: 'ex_1' },
			{ id: 'e3', source: 'ex_1', target: 'cond_1' },
			{ id: 'e4', source: 'cond_1', target: 'adj_ok', sourceHandle: 'success' },
			{ id: 'e5', source: 'cond_1', target: 'adj_fail', sourceHandle: 'failed' },
			{ id: 'e6', source: 'adj_ok', target: 'merge_1' },
			{ id: 'e7', source: 'adj_fail', target: 'merge_1' }
		]
	};

	const proxied = wrapDeepProxy(rawGraph);
	const measured = new Map<string, number>([
		['rest_1', 108],
		['ex_1', 162],
		['cond_1', 96],
		['adj_ok', 110],
		['adj_fail', 110]
	]);

	const laidOut = autoLayoutGraph(proxied, { nodeHeights: measured });

	const start = laidOut.nodes.find((n) => n.id === 'start')!;
	const d1 = laidOut.nodes.find((n) => n.id === 'd1')!;
	const rest1 = laidOut.nodes.find((n) => n.id === 'rest_1')!;
	const ex1 = laidOut.nodes.find((n) => n.id === 'ex_1')!;
	const adjOk = laidOut.nodes.find((n) => n.id === 'adj_ok')!;
	const adjFail = laidOut.nodes.find((n) => n.id === 'adj_fail')!;
	const merge1 = laidOut.nodes.find((n) => n.id === 'merge_1')!;

	// Start must sit completely above d1 without overlap
	assert.ok(start.position.y + 122 < d1.position.y);

	// Real measured height (108) + spacing must be respected between rest_1 and ex_1
	assert.ok(ex1.position.y >= rest1.position.y + 108 + 44);

	// Side branch must sit to the right on the same Y row as main branch
	assert.ok(adjFail.position.x > adjOk.position.x);
	assert.equal(adjFail.position.y, adjOk.position.y);

	// Merge must sit below both adjOk and adjFail
	assert.ok(merge1.position.y >= adjOk.position.y + 110 + 44);
});


