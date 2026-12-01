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

test('convertBlocksToGraph organizes multiple days into distinct vertical columns with containers', () => {
	const blocks = [
		{ id: 1, node_type_slug: 'section', data: { title: 'Day 1 - Push', kind: 'day' } },
		{ id: 2, node_type_slug: 'exercise', data: { exercise_name: 'Bench Press', sets: 3, reps: '5' } },
		{ id: 3, node_type_slug: 'section', data: { title: 'Day 2 - Pull', kind: 'day' } },
		{ id: 4, node_type_slug: 'exercise', data: { exercise_name: 'Deadlift', sets: 3, reps: '5' } }
	];

	const graph = convertBlocksToGraph('2-Day Routine', '', blocks);
	const day1 = graph.nodes.find((n) => n.id === 'node_day_1')!;
	const day2 = graph.nodes.find((n) => n.id === 'node_day_2')!;
	const ex1 = graph.nodes.find((n) => n.id === 'node_ex_2')!;
	const ex2 = graph.nodes.find((n) => n.id === 'node_ex_4')!;

	assert.ok(day1, 'day 1 should exist');
	assert.ok(day2, 'day 2 should exist');
	assert.ok(day2.position.x > day1.position.x, 'day 2 should be in a separate column to the right');
	assert.equal(ex1.parentId, day1.id, 'ex1 should belong to day 1');
	assert.equal(ex2.parentId, day2.id, 'ex2 should belong to day 2');
	assert.ok(ex1.position.y > day1.position.y, 'ex1 should be stacked below day 1 header');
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

