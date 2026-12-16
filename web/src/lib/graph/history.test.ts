import test from 'node:test';
import assert from 'node:assert/strict';
import {
	createHistoryStack,
	pushHistory,
	undoHistory,
	redoHistory,
	canUndo,
	canRedo
} from './history.ts';
import type { WorkflowGraph } from './types.ts';

function makeGraph(name: string, count = 1): WorkflowGraph {
	return {
		version: '2.0',
		name,
		nodes: Array.from({ length: count }, (_, i) => ({
			id: `n${i + 1}`,
			type: i === 0 ? 'start' : 'exerciseBlock',
			position: { x: 0, y: i * 100 },
			data: { exercise_name: `Ex ${i + 1}` }
		})),
		edges: []
	};
}

test('pushHistory, undoHistory, and redoHistory round-trip cleanly with deep clones', () => {
	let stack = createHistoryStack(5);
	let current = makeGraph('Routine A', 1);

	assert.equal(canUndo(stack), false);
	assert.equal(canRedo(stack), false);

	stack = pushHistory(stack, current, 'Add exercise');
	current = makeGraph('Routine A', 2);

	assert.equal(canUndo(stack), true);
	assert.equal(canRedo(stack), false);

	const undone = undoHistory(stack, current);
	assert.ok(undone);
	assert.equal(undone.label, 'Add exercise');
	assert.equal(undone.graph.nodes.length, 1);
	assert.equal(canUndo(undone.stack), false);
	assert.equal(canRedo(undone.stack), true);

	const redone = redoHistory(undone.stack, undone.graph);
	assert.ok(redone);
	assert.equal(redone.label, 'Add exercise');
	assert.equal(redone.graph.nodes.length, 2);

	// Push new action after undo clears future stack
	const branched = pushHistory(undone.stack, undone.graph, 'Different edit');
	assert.equal(canRedo(branched), false);
});

test('pushHistory trims oldest entries beyond maxEntries', () => {
	let stack = createHistoryStack(2);
	stack = pushHistory(stack, makeGraph('G1', 1), 'Step 1');
	stack = pushHistory(stack, makeGraph('G2', 2), 'Step 2');
	stack = pushHistory(stack, makeGraph('G3', 3), 'Step 3');

	assert.equal(stack.past.length, 2);
	assert.equal(stack.past[0].label, 'Step 2');
	assert.equal(stack.past[1].label, 'Step 3');
});
