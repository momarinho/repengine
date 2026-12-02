import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { EXERCISE_CATALOG } from './exercises';
import {
	EXERCISE_DEMO_BY_SLUG,
	buildYoutubeSearchUrl,
	formatMuscleLabel,
	resolveExerciseDemo
} from './exerciseDemos';
import { EXERCISE_DEMO_PT, formatMuscleLabelPt } from './exerciseDemosPt';

test('every EXERCISE_CATALOG item has a RepDB demo entry and valid static WebP files', () => {
	const staticRoot = path.resolve(process.cwd(), 'static');

	for (const item of EXERCISE_CATALOG) {
		const demo = EXERCISE_DEMO_BY_SLUG[item.slug];
		assert.ok(demo, `missing RepDB demo mapping for catalog slug: ${item.slug}`);
		assert.ok(demo.images.length >= 1, `expected at least 1 image for ${item.slug}`);
		assert.ok(demo.instructions.length >= 1, `expected instructions for ${item.slug}`);

		const pt = EXERCISE_DEMO_PT[item.slug];
		assert.ok(pt, `missing PT-BR translation for catalog slug: ${item.slug}`);
		assert.ok(pt.instructionsPt.length >= 1, `expected PT-BR instructions for ${item.slug}`);

		for (const frame of demo.images) {
			assert.ok(frame.src.startsWith('/demos/repdb/'), `unexpected src path: ${frame.src}`);
			const diskPath = path.join(staticRoot, frame.src.replace(/^\//, ''));
			assert.ok(fs.existsSync(diskPath), `missing image file on disk: ${diskPath}`);
			assert.ok(fs.statSync(diskPath).size > 500, `image file unexpectedly small: ${diskPath}`);
		}
	}
});

test('resolveExerciseDemo resolves by slug, falls back to name, and respects custom slug', () => {
	const bySlug = resolveExerciseDemo('ring_push_up', 'Ring Push-Up (Controlled Depth)');
	assert.ok(bySlug.demo);
	assert.equal(bySlug.demo.repdbId, 'ring-push-up');
	assert.equal(bySlug.displayName, 'Ring Push-Up (Controlled Depth)');
	assert.equal(bySlug.demo.images.length, 2);

	const byName = resolveExerciseDemo(undefined, 'Squat');
	assert.ok(byName.demo);
	assert.equal(byName.slug, 'barbell_squat');
	assert.equal(byName.demo.repdbId, 'squat');

	const byLegacyReddit = resolveExerciseDemo(undefined, 'Pull-Up Progression');
	assert.ok(byLegacyReddit.demo);
	assert.equal(byLegacyReddit.slug, 'pull_up');

	const byBbb = resolveExerciseDemo(undefined, 'Barbell Bench Press (BBB 5x10)');
	assert.ok(byBbb.demo);
	assert.equal(byBbb.slug, 'barbell_bench_press');

	const slashPullUp = resolveExerciseDemo('custom', 'Bodyweight Pull-Up / Chin-Up');
	assert.ok(slashPullUp.demo);
	assert.equal(slashPullUp.slug, 'pull_up');
	assert.equal(slashPullUp.displayName, 'Bodyweight Pull-Up / Chin-Up');

	const pluralLegRaises = resolveExerciseDemo('custom', 'Leg raises');
	assert.ok(pluralLegRaises.demo);
	assert.equal(pluralLegRaises.slug, 'lying_leg_raise');

	const bodyweightSquats = resolveExerciseDemo(undefined, 'Bodyweight Squats');
	assert.ok(bodyweightSquats.demo);
	assert.equal(bodyweightSquats.slug, 'bodyweight_squat');

	const custom = resolveExerciseDemo('custom', 'Zercher Squat');
	assert.equal(custom.slug, 'custom');
	assert.equal(custom.demo, null);
	assert.equal(custom.displayName, 'Zercher Squat');
	assert.match(custom.youtubeSearchUrl, /Zercher%20Squat%20exercise%20form/);
});

test('formatMuscleLabel and buildYoutubeSearchUrl format cleanly', () => {
	assert.equal(formatMuscleLabel('gluteus_maximus'), 'Gluteus Maximus');
	assert.equal(formatMuscleLabelPt('gluteus_maximus'), 'Glúteo Máximo');
	assert.equal(
		buildYoutubeSearchUrl('Ring Dips'),
		'https://www.youtube.com/results?search_query=Ring%20Dips%20exercise%20form'
	);
});
