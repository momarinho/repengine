import test from 'node:test';
import assert from 'node:assert/strict';
import {
	CUSTOM_EXERCISE_VALUE,
	EXERCISE_CATALOG,
	findCatalogExerciseBySlug,
	resolveExerciseSelectValue
} from './exercises.ts';

test('EXERCISE_CATALOG has unique slugs and names', () => {
	const slugs = new Set<string>();
	const names = new Set<string>();
	for (const item of EXERCISE_CATALOG) {
		assert.ok(item.slug.length > 0);
		assert.ok(item.name.length > 0);
		assert.equal(slugs.has(item.slug), false, `Duplicate slug: ${item.slug}`);
		assert.equal(names.has(item.name.toLowerCase()), false, `Duplicate name: ${item.name}`);
		slugs.add(item.slug);
		names.add(item.name.toLowerCase());
	}
});

test('resolveExerciseSelectValue handles catalog slugs, template names, custom names, and blank nodes', () => {
	assert.equal(resolveExerciseSelectValue('', undefined), '');
	assert.equal(resolveExerciseSelectValue('Deadlift', undefined), 'barbell_deadlift');
	assert.equal(resolveExerciseSelectValue('overhead press (ohp)', undefined), 'barbell_overhead_press');
	assert.equal(resolveExerciseSelectValue('Custom Barbell Row', 'barbell_bent_over_row'), 'barbell_bent_over_row');
	assert.equal(resolveExerciseSelectValue('Zercher Squat', undefined), CUSTOM_EXERCISE_VALUE);
	assert.equal(resolveExerciseSelectValue('Deadlift', 'custom'), CUSTOM_EXERCISE_VALUE);
	assert.equal(findCatalogExerciseBySlug('ring_push_up')?.equipment, 'rings');
});
