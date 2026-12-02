import assert from 'node:assert/strict';
import test from 'node:test';
import {
	buildCatalogPromptSection,
	enrichAiRoutineWithCatalog,
	GRAPH_V2_AI_GUIDELINES,
	resolveCatalogExercise
} from './catalogPrompt.ts';

test('buildCatalogPromptSection and GRAPH_V2_AI_GUIDELINES expose catalog slugs and progression rules', () => {
	const catalogText = buildCatalogPromptSection();
	assert.ok(catalogText.includes('barbell_squat ("Squat")'));
	assert.ok(catalogText.includes('ring_push_up ("Ring Push-Up (Controlled Depth)")'));
	assert.ok(GRAPH_V2_AI_GUIDELINES.includes('ifFailed'));
	assert.ok(GRAPH_V2_AI_GUIDELINES.includes('adjustWeight'));
	assert.ok(GRAPH_V2_AI_GUIDELINES.includes('exercise_slug'));
});

test('resolveCatalogExercise matches exact names, aliases, and falls back to custom', () => {
	const bench = resolveCatalogExercise('Barbell Bench Press');
	assert.equal(bench.slug, 'barbell_bench_press');

	const pullup = resolveCatalogExercise('Pull-Up');
	assert.equal(pullup.slug, 'pull_up');

	const slashPullup = resolveCatalogExercise('Bodyweight Pull-Up / Chin-Up');
	assert.equal(slashPullup.slug, 'pull_up');

	const legRaises = resolveCatalogExercise('Leg raises');
	assert.equal(legRaises.slug, 'lying_leg_raise');

	const custom = resolveCatalogExercise('Jefferson Curl');
	assert.equal(custom.slug, 'custom');
	assert.equal(custom.name, 'Jefferson Curl');
});

test('enrichAiRoutineWithCatalog attaches slugs across exercise, superset, wave, and timed blocks', () => {
	const enriched = enrichAiRoutineWithCatalog({
		name: 'AI Home Gym',
		sections: [
			{
				title: 'Day 1',
				blocks: [
					{
						node_type_slug: 'exercise',
						exercise_name: 'Barbell Squat',
						sets: 3,
						reps: '5-8',
						load_value: 60
					},
					{
						node_type_slug: 'superset',
						exercise_a_name: 'Ring Push-Up',
						exercise_b_name: 'Barbell Deadlift',
						sets: 3,
						reps_a: '5-8',
						reps_b: '3-5',
						increment_a: 2.5,
						increment_b: 5
					},
					{
						node_type_slug: 'exercise_timed',
						exercise_name: 'Plank Hold',
						duration: 60
					},
					{
						node_type_slug: 'exercise',
						exercise_name: 'Zercher Carry',
						sets: 3,
						reps: '30m'
					}
				]
			}
		]
	});

	const blocks = enriched.sections[0].blocks as Array<Record<string, any>>;
	assert.equal(blocks[0].exercise_slug, 'barbell_squat');
	assert.equal(blocks[1].exercise_a_slug, 'ring_push_up');
	assert.equal(blocks[1].exercise_b_slug, 'barbell_deadlift');
	assert.equal(blocks[2].exercise_slug, 'plank');
	assert.equal(blocks[3].exercise_slug, 'custom');
	assert.equal(blocks[3].exercise_name, 'Zercher Carry');
});
