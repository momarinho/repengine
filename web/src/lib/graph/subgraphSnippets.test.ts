import test from 'node:test';
import assert from 'node:assert/strict';
import {
	BUILTIN_SNIPPETS,
	insertSnippetIntoGraph,
	saveSelectionAsSnippet
} from './subgraphSnippets.ts';
import { lintWorkflowGraph } from './lint.ts';
import type { WorkflowGraph } from './types.ts';

function makeBaseDayGraph(): WorkflowGraph {
	return {
		version: '2.0',
		name: 'Snippet Target',
		nodes: [
			{ id: 'start', type: 'start', position: { x: 80, y: 40 }, data: {} },
			{
				id: 'day_1',
				type: 'dayBlock',
				position: { x: 80, y: 200 },
				data: { day_id: 'day_1', name: 'Day 1', width: 380, height: 500 }
			}
		],
		edges: [
			{ id: 'e0', source: 'start', target: 'day_1', sourceHandle: 'output', targetHandle: 'input' }
		]
	};
}

test('all BUILTIN_SNIPPETS have valid internal edges and lint cleanly when inserted', () => {
	for (const snippet of BUILTIN_SNIPPETS) {
		assert.ok(snippet.payload.nodes.length >= 2, `${snippet.id} should have >= 2 nodes`);
		const ids = new Set(snippet.payload.nodes.map((n) => n.id));
		for (const edge of snippet.payload.edges) {
			assert.ok(ids.has(edge.source), `${snippet.id} missing source ${edge.source}`);
			assert.ok(ids.has(edge.target), `${snippet.id} missing target ${edge.target}`);
		}

		const base = makeBaseDayGraph();
		const { graph: next } = insertSnippetIntoGraph(snippet, base, {
			targetParentId: 'day_1',
			connectFromNodeId: 'day_1'
		});
		const errors = lintWorkflowGraph(next).filter((i) => i.severity === 'error');
		assert.equal(errors.length, 0, `${snippet.id} produced lint errors: ${JSON.stringify(errors)}`);
	}
});

test('saveSelectionAsSnippet omits start and preserves dayBlock children', () => {
	const g = makeBaseDayGraph();
	g.nodes.push({
		id: 'ex_1',
		type: 'exerciseBlock',
		parentId: 'day_1',
		position: { x: 100, y: 340 },
		data: { exercise_name: 'Squat', sets: 3, reps: '5' }
	});

	const { created } = saveSelectionAsSnippet(
		'My Day',
		'Squat day',
		g,
		new Set(['start', 'day_1']),
		[]
	);
	assert.ok(created);
	assert.equal(created.payload.nodes.some((n) => n.type === 'start'), false);
	assert.equal(created.payload.nodes.some((n) => n.id === 'ex_1'), true);
});

test('insertSnippetIntoGraph twice generates unique IDs with zero collisions', () => {
	const base = makeBaseDayGraph();
	const snippet = BUILTIN_SNIPPETS[1];
	const first = insertSnippetIntoGraph(snippet, base, {
		targetParentId: 'day_1',
		connectFromNodeId: 'day_1'
	});
	const second = insertSnippetIntoGraph(snippet, first.graph, {
		targetParentId: 'day_1'
	});

	const allIds = second.graph.nodes.map((n) => n.id);
	assert.equal(new Set(allIds).size, allIds.length);
});
