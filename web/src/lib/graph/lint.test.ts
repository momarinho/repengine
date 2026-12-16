import test from 'node:test';
import assert from 'node:assert/strict';
import { lintWorkflowGraph } from './lint.ts';
import type { WorkflowGraph } from './types.ts';

test('lintWorkflowGraph reports no errors on valid wired workout day', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Valid Routine',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'day_1', type: 'dayBlock', position: { x: 0, y: 120 }, data: { name: 'Day 1', day_id: 'day_1' } },
			{
				id: 'ex_1',
				type: 'exerciseBlock',
				parentId: 'day_1',
				position: { x: 20, y: 200 },
				data: { exercise_name: 'Squat', sets: 3, reps: '5' }
			},
			{
				id: 'end_1',
				type: 'dayEnd',
				parentId: 'day_1',
				position: { x: 20, y: 340 },
				data: { label: 'Complete' }
			}
		],
		edges: [
			{ id: 'e1', source: 'start', target: 'day_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e2', source: 'day_1', target: 'ex_1', sourceHandle: 'output', targetHandle: 'input' },
			{ id: 'e3', source: 'ex_1', target: 'end_1', sourceHandle: 'output', targetHandle: 'input' }
		]
	};

	const issues = lintWorkflowGraph(graph);
	assert.equal(issues.length, 0);
});

test('lintWorkflowGraph catches missing start, illegal cycles, and exercise warnings', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Broken',
		nodes: [
			{
				id: 'ex_1',
				type: 'exerciseBlock',
				position: { x: 0, y: 0 },
				data: { exercise_name: '', sets: 0 }
			},
			{
				id: 'ex_2',
				type: 'exerciseBlock',
				position: { x: 0, y: 150 },
				data: { exercise_name: 'Bench', sets: 3 }
			},
			{
				id: 'cond_1',
				type: 'ifCondition',
				position: { x: 300, y: 0 },
				data: { name: 'Check RPE' }
			}
		],
		edges: [
			{ id: 'e1', source: 'ex_1', target: 'ex_2' },
			{ id: 'e2', source: 'ex_2', target: 'ex_1' }
		]
	};

	const issues = lintWorkflowGraph(graph);
	assert.ok(issues.some((i) => i.severity === 'error' && i.id === 'missing_start'));
	assert.ok(issues.some((i) => i.severity === 'error' && i.id.startsWith('cycle_')));
	assert.ok(issues.some((i) => i.severity === 'warning' && i.id === 'missing_ex_name_ex_1'));
	assert.ok(issues.some((i) => i.severity === 'warning' && i.id === 'invalid_sets_ex_1'));
	assert.ok(issues.some((i) => i.severity === 'warning' && i.id === 'if_missing_true_cond_1'));
});

test('lintWorkflowGraph allows bounded loopEnd -> loopStart cycles', () => {
	const graph: WorkflowGraph = {
		version: '2.0',
		name: 'Loop OK',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 0, y: 0 }, data: {} },
			{ id: 'ls', type: 'loopStart', position: { x: 0, y: 120 }, data: {} },
			{ id: 'le', type: 'loopEnd', position: { x: 0, y: 240 }, data: {} }
		],
		edges: [
			{ id: 'e1', source: 'start', target: 'ls' },
			{ id: 'e2', source: 'ls', target: 'le' },
			{ id: 'e3', source: 'le', target: 'ls' }
		]
	};

	const issues = lintWorkflowGraph(graph);
	assert.equal(issues.filter((i) => i.severity === 'error').length, 0);
});
