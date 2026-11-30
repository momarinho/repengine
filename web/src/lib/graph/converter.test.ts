import test from 'node:test';
import assert from 'node:assert/strict';
import { convertBlocksToGraph, convertGraphToBlocks } from './converter.ts';

test('convertBlocksToGraph converts sections, supersets, and exercise blocks properly', () => {
	const blocks = [
		{
			id: 1,
			node_type_slug: 'section',
			data: { title: 'Day 1 - Push & Pull', subtitle: 'Home Gym', kind: 'day' }
		},
		{
			id: 2,
			node_type_slug: 'exercise',
			data: {
				exercise_name: 'Squat',
				sets: 3,
				reps: '5',
				target_load: 60,
				load_unit: 'kg',
				max_load: 72,
				increment: 2.5
			}
		},
		{
			id: 3,
			node_type_slug: 'superset',
			data: {
				exercise_a_name: 'Ring Push-Up',
				exercise_b_name: 'Inverted Row',
				sets: 3,
				reps_a: '8',
				reps_b: '8',
				start_load_a: 0,
				start_load_b: 0
			}
		}
	];

	const graph = convertBlocksToGraph('Test Routine', 'Description', blocks);

	assert.equal(graph.version, '2.0');
	assert.equal(graph.name, 'Test Routine');

	// Expect start, dayBlock, exerciseBlock, superset, dayEnd
	const types = graph.nodes.map((n) => n.type);
	assert.deepEqual(types, ['start', 'dayBlock', 'exerciseBlock', 'superset', 'dayEnd']);

	const squatNode = graph.nodes.find((n) => n.type === 'exerciseBlock');
	assert.equal(squatNode?.data.exercise_name, 'Squat');
	assert.equal(squatNode?.data.max_load, 72);
	assert.equal(squatNode?.data.target_load, 60);

	const superNode = graph.nodes.find((n) => n.type === 'superset');
	assert.equal(superNode?.data.exercise_a_name, 'Ring Push-Up');
	assert.equal(superNode?.data.exercise_b_name, 'Inverted Row');

	// Edges form a connected chain
	assert.equal(graph.edges.length, 4);
	assert.equal(graph.edges[0].source, 'node_start');
	assert.equal(graph.edges[0].target, 'node_day_1');
});

test('convertGraphToBlocks converts graph back to legacy blocks for bidirectional sync', () => {
	const initialBlocks = [
		{
			id: 1,
			node_type_slug: 'section',
			data: { title: 'Day 1 - Push', subtitle: 'Upper', kind: 'day' }
		},
		{
			id: 2,
			node_type_slug: 'exercise',
			data: {
				exercise_name: 'Overhead Press',
				sets: 4,
				reps: '6',
				target_load: 40,
				max_load: 60
			}
		}
	];

	const graph = convertBlocksToGraph('Upper Routine', '', initialBlocks);
	const convertedBack = convertGraphToBlocks(graph);

	assert.equal(convertedBack.length, 2);
	assert.equal(convertedBack[0].node_type_slug, 'section');
	assert.equal(convertedBack[0].data.title, 'Day 1 - Push');
	assert.equal(convertedBack[1].node_type_slug, 'exercise');
	assert.equal(convertedBack[1].data.exercise_name, 'Overhead Press');
	assert.equal(convertedBack[1].data.target_load, 40);
});

