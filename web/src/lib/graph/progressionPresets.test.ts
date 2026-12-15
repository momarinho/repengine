import test from 'node:test';
import assert from 'node:assert/strict';
import { applyProgressionPresetToGraph } from './progressionPresets.ts';
import type { WorkflowGraph } from './types.ts';

function baseWorkoutGraph(): WorkflowGraph {
	return {
		version: '2.0',
		name: 'Preset Test',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_1', type: 'dayBlock', position: { x: 80, y: 200 }, data: { day_id: 'day_1', name: 'Day 1' } },
			{
				id: 'ex_1',
				type: 'exerciseBlock',
				parentId: 'day_1',
				position: { x: 110, y: 340 },
				data: { exercise_name: 'Barbell Floor Press', sets: 4, reps: '5-8', target_load: 50 }
			},
			{
				id: 'rest_1',
				type: 'rest',
				parentId: 'day_1',
				position: { x: 110, y: 540 },
				data: { duration: 180 }
			}
		],
		edges: [
			{ id: 'e0', source: 'start', target: 'day_1' },
			{ id: 'e1', source: 'day_1', target: 'ex_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e2', source: 'ex_1', target: 'rest_1', sourceHandle: 'output', targetHandle: 'input' }
		]
	};
}

test('applyProgressionPresetToGraph inserts double progression with equipment cap inline before rest_1', () => {
	const g = baseWorkoutGraph();
	const { graph: next, createdNodeIds } = applyProgressionPresetToGraph(g, 'ex_1', {
		kind: 'double',
		increment: 2,
		minReps: 5,
		maxReps: 8,
		maxLoad: 72
	});

	assert.equal(createdNodeIds.length, 6); // cap, milestone, ifFailed, adj_ok, adj_fail, merge
	const mergeNode = next.nodes.find((n) => n.type === 'merge')!;
	assert.ok(mergeNode);

	// rest_1 should now follow mergeNode instead of direct edge from ex_1
	assert.ok(next.edges.some((e) => e.source === mergeNode.id && e.target === 'rest_1'));
	assert.equal(next.edges.some((e) => e.source === 'ex_1' && e.target === 'rest_1'), false);
});

test('applyProgressionPresetToGraph replaces prior downstream progression cleanly when re-applied', () => {
	const g = baseWorkoutGraph();
	const first = applyProgressionPresetToGraph(g, 'ex_1', {
		kind: 'linear',
		increment: 2.5
	});

	const second = applyProgressionPresetToGraph(first.graph, 'ex_1', {
		kind: 'gzclp',
		increment: 5,
		failSequence: '3x5+ -> 5x3+ -> 6x2+'
	});

	assert.equal(second.graph.nodes.filter((n) => n.type === 'changeStage').length, 1);
	assert.equal(second.graph.nodes.filter((n) => n.type === 'ifFailed').length, 1);
	const stageNode = second.graph.nodes.find((n) => n.type === 'changeStage')!;
	assert.equal(stageNode.data.sets, 5);
	assert.equal(stageNode.data.reps, '3+');
	const mergeNode = second.graph.nodes.find((n) => n.type === 'merge')!;
	assert.ok(second.graph.edges.some((e) => e.source === mergeNode.id && e.target === 'rest_1'));
});

test('applyProgressionPresetToGraph supports AMRAP threshold preset', () => {
	const g = baseWorkoutGraph();
	const { graph } = applyProgressionPresetToGraph(g, 'ex_1', {
		kind: 'amrap',
		increment: 2.5,
		amrapThreshold: 20
	});

	const cond = graph.nodes.find((n) => n.type === 'ifCondition')!;
	assert.ok(cond);
	assert.equal(cond.data.left_operand, 'signal.amrap_reps');
	assert.equal(cond.data.right_operand, 20);
});
