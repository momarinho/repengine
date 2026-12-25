import {
	EXERCISE_CATEGORIES,
	EXERCISE_CATALOG,
	findCatalogExerciseByNameOrAlias,
	findCatalogExerciseBySlug,
	type ExerciseCatalogItem
} from '../../graph/exercises.ts';

export function resolveCatalogExercise(
	rawName?: unknown,
	rawSlug?: unknown
): { slug: string; name: string; matched?: ExerciseCatalogItem } {
	const slugStr = typeof rawSlug === 'string' ? rawSlug.trim() : '';
	const nameStr = typeof rawName === 'string' ? rawName.trim() : '';

	if (slugStr && slugStr !== 'custom') {
		const bySlug = findCatalogExerciseBySlug(slugStr);
		if (bySlug) {
			return { slug: bySlug.slug, name: nameStr || bySlug.name, matched: bySlug };
		}
	}

	if (nameStr) {
		const matched = findCatalogExerciseByNameOrAlias(nameStr);
		if (matched) {
			return { slug: matched.slug, name: nameStr, matched };
		}
	}

	return {
		slug: 'custom',
		name: nameStr || 'Exercise'
	};
}

export function buildCatalogPromptSection(): string {
	const lines: string[] = [];
	for (const category of EXERCISE_CATEGORIES) {
		const items = EXERCISE_CATALOG.filter((e) => e.category === category).map(
			(e) => `${e.slug} ("${e.name}")`
		);
		lines.push(`- ${category}: ${items.join(', ')}`);
	}
	return lines.join('\n');
}

export const GRAPH_V2_AI_GUIDELINES = `
RepEngine Graph Studio v2 Architecture Rules:
- Keep exercise blocks clean (prescription: sets, reps, load_value/start_load, load_unit, rest_seconds) AND attach structured progression metadata so the backend automatically generates explicit Flow Control (ifFailed, ifCondition, merge, milestone) and Progression (adjustWeight, adjustTM, changeStage, waveLoad) nodes:
  1. For linear or double progression on "exercise", include a "progression" object:
     - Linear (fixed rep target like "5" or "3x5"): { "type": "linear", "increment": 2.5, "max_load": 100 }
     - Double progression (rep range like "8-12" or "5-8"): { "type": "double", "min_reps": 8, "max_reps": 12, "increment": 2.5 }
     - GZCLP style tier progression: { "type": "linear", "increment": 2.5, "fail_sequence": "5x3+ -> 6x2+ -> 10x1+" } or T3 AMRAP { "type": "linear", "increment": 2.5, "min_amrap_reps": 20 }
     - No progression (e.g., mobility/cardio/cooldown): { "type": "none" }
  2. For "superset" (two alternating exercises A and B):
     - Populate exercise_a_name, exercise_a_slug, reps_a, start_load_a, increment_a, and exercise_b_name, exercise_b_slug, reps_b, start_load_b, increment_b (plus optional max_load_a / max_load_b).
  3. For 5/3/1 periodized main lifts, use node_type_slug: "wave" with exercise_name, exercise_slug, week_1_reps ("5/5/5+"), week_1_intensity ("65/75/85"), week_2_reps ("3/3/3+"), week_2_intensity ("70/80/90"), week_3_reps ("5/3/1+"), week_3_intensity ("75/85/95"), tm_increment (2.5 or 5).
  4. Always match exercises to the curated English catalog below whenever appropriate and populate "exercise_slug" (or "exercise_a_slug" / "exercise_b_slug"). Use "custom" only when the movement is not in the catalog.

Curated Exercise Catalog (slug ("Canonical Name")):
${buildCatalogPromptSection()}
`.trim();

export function enrichAiRoutineWithCatalog<T>(routine: T): T {
	if (!routine || typeof routine !== 'object') return routine;
	const doc = routine as Record<string, any>;
	const lists: any[][] = [];
	if (Array.isArray(doc.sections)) {
		for (const sec of doc.sections) {
			if (sec && Array.isArray(sec.blocks)) lists.push(sec.blocks);
			if (sec && Array.isArray(sec.exercises)) lists.push(sec.exercises);
		}
	}
	if (Array.isArray(doc.days)) {
		for (const day of doc.days) {
			if (day && Array.isArray(day.blocks)) lists.push(day.blocks);
			if (day && Array.isArray(day.exercises)) lists.push(day.exercises);
		}
	}

	for (const blocks of lists) {
		for (const block of blocks) {
			if (!block || typeof block !== 'object') continue;
			const slug = String(block.node_type_slug || block.type || 'exercise');
			if (slug === 'superset') {
				const resA = resolveCatalogExercise(block.exercise_a_name, block.exercise_a_slug);
				const resB = resolveCatalogExercise(block.exercise_b_name, block.exercise_b_slug);
				block.exercise_a_name = resA.name;
				block.exercise_a_slug = resA.slug;
				block.exercise_b_name = resB.name;
				block.exercise_b_slug = resB.slug;
			} else if (slug !== 'rest' && slug !== 'section') {
				const res = resolveCatalogExercise(block.exercise_name ?? block.name, block.exercise_slug);
				block.exercise_name = res.name;
				block.exercise_slug = res.slug;
			}
		}
	}

	return routine;
}
