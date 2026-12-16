import test from 'node:test';
import assert from 'node:assert/strict';
import { getDayStepUnits, moveNodeWithinDay } from './dayOrder.ts';
import { applyProgressionPresetToGraph } from './progressionPresets.ts';
import type { WorkflowGraph } from './types.ts';

function buildTwoExerciseDayGraph(): WorkflowGraph {
	return {
		version: '2.0',
		name: 'Day Reorder Test',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 80, y: 40 }, data: {} },
			{
				id: 'day_1',
				type: 'dayBlock',
				position: { x: 80, y: 200 },
				data: { day_id: 'day_1', name: 'Day 1', width: 380, height: 600 }
			},
			{
				id: 'ex_1',
				type: 'exerciseBlock',
				parentId: 'day_1',
				position: { x: 110, y: 340 },
				data: { exercise_name: 'Squat', sets: 3, reps: '5' }
			},
			{
				id: 'ex_2',
				type: 'exerciseBlock',
				parentId: 'day_1',
				position: { x: 110, y: 520 },
				data: { exercise_name: 'Bench Press', sets: 3, reps: '8' }
			},
			{
				id: 'end_1',
				type: 'dayEnd',
				parentId: 'day_1',
				position: { x: 110, y: 700 },
				data: { label: 'Done' }
			}
		],
		edges: [
			{ id: 'e0', source: 'start', target: 'day_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e1', source: 'day_1', target: 'ex_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e2', source: 'ex_1', target: 'ex_2', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e3', source: 'ex_2', target: 'end_1', sourceHandle: 'output', targetHandle: 'input' }
		]
	};
}

test('moveNodeWithinDay swaps simple exercises and rewires day -> ex_2 -> ex_1 -> end_1', () => {
	const g = buildTwoExerciseDayGraph();
	const { graph: moved, moved: didMove } = moveNodeWithinDay(g, 'ex_2', 'up');
	assert.equal(didMove, true);

	const units = getDayStepUnits(moved, 'day_1');
	assert.deepEqual(
		units.map((u) => u.headId),
		['ex_2', 'ex_1']
	);
	assert.ok(moved.edges.some((e) => e.source === 'day_1' && e.target === 'ex_2'));
	assert.ok(moved.edges.some((e) => e.source === 'ex_2' && e.target === 'ex_1'));
	assert.ok(moved.edges.some((e) => e.source === 'ex_1' && e.target === 'end_1'));
});

test('moveNodeWithinDay carries trailing progression chain cleanly with swapped exercise', () => {
	const base = buildTwoExerciseDayGraph();
	const { graph: withPreset } = applyProgressionPresetToGraph(base, 'ex_1', {
		kind: 'linear',
		increment: 2.5
	});

	const unitsBefore = getDayStepUnits(withPreset, 'day_1');
	assert.equal(unitsBefore[0].headId, 'ex_1');
	assert.ok(unitsBefore[0].unitNodeIds.size > 1);
	assert.notEqual(unitsBefore[0].tailId, 'ex_1');

	const { graph: reordered, moved } = moveNodeWithinDay(withPreset, 'ex_1', 'down');
	assert.equal(moved, true);

	const unitsAfter = getDayStepUnits(reordered, 'day_1');
	assert.deepEqual(
		unitsAfter.map((u) => u.headId),
		['ex_2', 'ex_1']
	);
	assert.ok(reordered.edges.some((e) => e.source === 'day_1' && e.target === 'ex_2'));
	assert.ok(reordered.edges.some((e) => e.source === 'ex_2' && e.target === 'ex_1'));
	assert.ok(reordered.edges.some((e) => e.source === unitsAfter[1].tailId && e.target === 'end_1'));
});
