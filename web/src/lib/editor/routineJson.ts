import type { DraftBlock, Workflow, WorkflowBlockApi } from './types';
import { findCatalogExerciseByName, findCatalogExerciseBySlug } from '../graph/exercises';

function resolveCatalogSlug(name: unknown, explicitSlug: unknown): string | undefined {
	if (typeof explicitSlug === 'string' && explicitSlug.trim()) {
		const clean = explicitSlug.trim();
		if (clean === 'custom' || findCatalogExerciseBySlug(clean)) {
			return clean;
		}
	}
	if (typeof name === 'string' && name.trim()) {
		const matched = findCatalogExerciseByName(name.trim());
		if (matched) return matched.slug;
	}
	return undefined;
}

export type CanonicalProgressionJson = {
	type: 'none' | 'linear' | 'double' | 'rpe' | 'wave';
	increment?: number;
	rule?: string;
	min_reps?: number;
	max_reps?: number;
	target_rpe?: number;
	target_rir?: number;
	deload_percent?: number;
	max_load?: number | null;
	on_max_load?: string;
	notes?: string;
};

export type CanonicalBlockJson = {
	type?: string;
	node_type_slug?: string;
	exercise_name?: string;
	name?: string;
	sets?: number;
	reps?: string | number;
	target_load?: number | string | null;
	load_value?: number | string | null;
	start_load?: number | string | null;
	load_unit?: string;
	rest_seconds?: number;
	duration?: number;
	max_load?: number | null;
	on_max_load?: string;
	notes?: string;
	progression?: CanonicalProgressionJson;
	[key: string]: unknown;
};

export type CanonicalSectionJson = {
	title: string;
	subtitle?: string;
	kind?: string;
	blocks: CanonicalBlockJson[];
};

export type CanonicalRoutineJson = {
	$schema?: string;
	version: '1.0';
	name: string;
	description?: string;
	is_public?: boolean;
	tags?: string[];
	sections: CanonicalSectionJson[];
};

export type ParseRoutineResult = {
	success: boolean;
	data?: CanonicalRoutineJson;
	draftBlocks?: DraftBlock[];
	error?: string;
	summary?: {
		name: string;
		description: string;
		sectionsCount: number;
		exercisesCount: number;
		totalBlocksCount: number;
	};
};

function cryptoLikeRandom(): string {
	return Math.random().toString(36).slice(2, 10);
}

/**
 * Serializes a Workflow and its DraftBlocks into the canonical RepEngine Routine JSON v1 format.
 */
export function exportWorkflowToCanonicalJson(
	workflow: { name: string; description?: string; is_public?: boolean },
	blocks: DraftBlock[]
): CanonicalRoutineJson {
	const sections: CanonicalSectionJson[] = [];
	let currentSection: CanonicalSectionJson = {
		title: 'Main Workout',
		blocks: []
	};
	let hasEncounteredSection = false;

	for (const block of blocks) {
		if (block.node_type_slug === 'section') {
			if (hasEncounteredSection || currentSection.blocks.length > 0) {
				sections.push(currentSection);
			}
			hasEncounteredSection = true;
			currentSection = {
				title: (block.data.title as string) || `Day ${sections.length + 1}`,
				subtitle: (block.data.subtitle as string) || undefined,
				kind: (block.data.kind as string) || 'day',
				blocks: []
			};
		} else {
			const bData = block.data || {};
			const blockJson: CanonicalBlockJson = {
				type: block.node_type_slug,
				node_type_slug: block.node_type_slug,
				...bData
			};

			// Normalize exercise name
			if (bData.exercise_name) {
				blockJson.exercise_name = bData.exercise_name as string;
			}

			if (block.node_type_slug === 'exercise') {
				if (bData.load_value !== undefined && bData.load_value !== null) {
					blockJson.target_load = bData.load_value as number;
				}
				delete (blockJson as Record<string, any>).load_value;
				delete (blockJson as Record<string, any>).load;
				delete (blockJson as Record<string, any>).start_load;
			} else if (block.node_type_slug === 'linear_progression') {
				if (bData.start_load !== undefined && bData.start_load !== null) {
					blockJson.target_load = bData.start_load as number;
				}
				delete (blockJson as Record<string, any>).start_load;
				delete (blockJson as Record<string, any>).load_value;
				delete (blockJson as Record<string, any>).load;
			} else if (block.node_type_slug === 'superset') {
				delete (blockJson as Record<string, any>).load_value_a;
				delete (blockJson as Record<string, any>).load_value_b;
				delete (blockJson as Record<string, any>).load_a;
				delete (blockJson as Record<string, any>).load_b;
				delete (blockJson as Record<string, any>).target_load;
				if (typeof bData.max_load_a === 'number') {
					(blockJson as Record<string, any>).max_load_a = bData.max_load_a;
				}
				if (typeof bData.on_max_load_a === 'string' && bData.on_max_load_a.trim()) {
					(blockJson as Record<string, any>).on_max_load_a = bData.on_max_load_a.trim();
				}
				if (typeof bData.max_load_b === 'number') {
					(blockJson as Record<string, any>).max_load_b = bData.max_load_b;
				}
				if (typeof bData.on_max_load_b === 'string' && bData.on_max_load_b.trim()) {
					(blockJson as Record<string, any>).on_max_load_b = bData.on_max_load_b.trim();
				}
			}

			if (typeof bData.max_load === 'number') {
				blockJson.max_load = bData.max_load;
			}
			if (typeof bData.on_max_load === 'string' && bData.on_max_load.trim()) {
				blockJson.on_max_load = bData.on_max_load.trim();
			}

			// Normalize progression
			if (bData.progression && typeof bData.progression === 'object') {
				const prog = { ...(bData.progression as CanonicalProgressionJson) };
				if (prog.type === 'double' && (!prog.min_reps || !prog.max_reps)) {
					const rangeMatch = String(bData.reps || '').match(/(\d+)\s*[-–]\s*(\d+)/);
					if (rangeMatch) {
						prog.min_reps = Number(rangeMatch[1]);
						prog.max_reps = Number(rangeMatch[2]);
					}
				}
				blockJson.progression = prog;
			} else if (block.node_type_slug === 'linear_progression') {
				blockJson.progression = {
					type: 'linear',
					increment: typeof bData.increment === 'number' ? bData.increment : 2.5,
					rule: (bData.progression_rule as string) || 'add_each_session',
					notes: (bData.notes as string) || undefined
				};
			}

			currentSection.blocks.push(blockJson);
		}
	}

	if (hasEncounteredSection || currentSection.blocks.length > 0) {
		sections.push(currentSection);
	}

	return {
		$schema: 'https://repengine.app/schemas/routine-v1.json',
		version: '1.0',
		name: workflow.name || 'Untitled Routine',
		description: workflow.description || '',
		is_public: workflow.is_public ?? false,
		sections
	};
}

/**
 * Defensively parses and validates arbitrary JSON (canonical or flat),
 * returning normalized CanonicalRoutineJson and ready-to-use DraftBlocks.
 */
export function parseAndValidateRoutineJson(jsonInput: string): ParseRoutineResult {
	if (!jsonInput || !jsonInput.trim()) {
		return { success: false, error: 'JSON content is empty.' };
	}

	let parsed: any;
	try {
		parsed = JSON.parse(jsonInput.trim());
	} catch (e: any) {
		return { success: false, error: `Invalid JSON syntax: ${e?.message || 'Parse error'}` };
	}

	if (!parsed || typeof parsed !== 'object') {
		return { success: false, error: 'JSON root must be an object or list.' };
	}

	let routineName = 'Imported Routine';
	let routineDescription = '';
	let sections: CanonicalSectionJson[] = [];

	if (Array.isArray(parsed)) {
		// Array of blocks
		sections = [
			{
				title: 'Workout Day',
				blocks: parsed
			}
		];
	} else {
		routineName = parsed.name || parsed.title || parsed.routine_name || 'Imported Routine';
		routineDescription = parsed.description || parsed.notes || '';

		if (Array.isArray(parsed.sections)) {
			// Canonical format with sections
			sections = parsed.sections.map((s: any, idx: number) => ({
				title: s.title || `Day ${idx + 1}`,
				subtitle: s.subtitle || '',
				kind: s.kind || 'day',
				blocks: Array.isArray(s.blocks) ? s.blocks : Array.isArray(s.exercises) ? s.exercises : []
			}));
		} else if (Array.isArray(parsed.days)) {
			// Genkit / AI output format with days
			sections = parsed.days.map((d: any, idx: number) => ({
				title: d.title || d.day || `Day ${idx + 1}`,
				subtitle: d.focus || d.subtitle || '',
				kind: 'day',
				blocks: Array.isArray(d.exercises) ? d.exercises : Array.isArray(d.blocks) ? d.blocks : []
			}));
		} else if (Array.isArray(parsed.blocks)) {
			// Flat blocks format
			let currentSec: CanonicalSectionJson = { title: 'Day 1', blocks: [] };
			for (const b of parsed.blocks) {
				const slug = b.node_type_slug || b.type;
				if (slug === 'section') {
					if (currentSec.blocks.length > 0) sections.push(currentSec);
					currentSec = {
						title: b.data?.title || b.title || 'Day',
						subtitle: b.data?.subtitle || b.subtitle || '',
						kind: 'day',
						blocks: []
					};
				} else {
					currentSec.blocks.push(b);
				}
			}
			sections.push(currentSec);
		} else {
			return {
				success: false,
				error: 'JSON must contain either a "sections", "days", or "blocks" array.'
			};
		}
	}

	// Transform into DraftBlocks for the RepEngine editor & database
	const draftBlocks: DraftBlock[] = [];
	let position = 0;
	let exerciseCount = 0;

	for (const section of sections) {
		// Insert section block
		draftBlocks.push({
			client_id: `sec-${position}-${cryptoLikeRandom()}`,
			node_type_slug: 'section',
			position: position++,
			data: {
				title: section.title,
				subtitle: section.subtitle || '',
				kind: section.kind || 'day',
				collapsed: false
			}
		});

		for (const rawItem of section.blocks) {
			const rawBlock = rawItem as Record<string, any>;
			const rawBlockData = (rawBlock.data && typeof rawBlock.data === 'object') ? rawBlock.data : null;
			let slug = String(rawBlock.node_type_slug || rawBlock.type || 'exercise');

			// Check if linear progression is configured
			const prog = (rawBlock.progression && typeof rawBlock.progression === 'object')
				? rawBlock.progression
				: (rawBlockData?.progression && typeof rawBlockData.progression === 'object')
					? rawBlockData.progression
					: null;

			if (slug === 'linear_progression' || (slug === 'exercise' && prog?.type === 'linear')) {
				slug = 'linear_progression';
			}

			const exerciseName =
				rawBlock.exercise_name ||
				rawBlock.name ||
				(rawBlockData && typeof rawBlockData.exercise_name === 'string' ? rawBlockData.exercise_name : '') ||
				'Exercise';

			const rawLoad = rawBlock.target_load ?? rawBlock.load_value ?? rawBlock.start_load ?? rawBlockData?.load_value ?? rawBlockData?.start_load ?? rawBlockData?.target_load;
			const loadNum = (rawLoad !== undefined && rawLoad !== null && rawLoad !== '') ? Number(rawLoad) : null;
			const loadUnit = String(rawBlock.load_unit || rawBlockData?.load_unit || 'kg');
			const sets = Number(rawBlock.sets || rawBlockData?.sets || 3);
			const reps = String(rawBlock.reps || rawBlockData?.reps || '5');
			const restSeconds = Number(rawBlock.rest_seconds || rawBlockData?.rest_seconds || 90);
			const notes = String(rawBlock.notes || rawBlockData?.notes || '');
			const rawMaxLoad =
				rawBlock.max_load ??
				rawBlockData?.max_load ??
				prog?.max_load ??
				rawBlock.equipment_cap ??
				rawBlockData?.equipment_cap;
			const maxLoad = (rawMaxLoad !== undefined && rawMaxLoad !== null && rawMaxLoad !== '') ? Number(rawMaxLoad) : null;
			const rawOnMaxLoad = rawBlock.on_max_load ?? rawBlockData?.on_max_load ?? prog?.on_max_load;
			const onMaxLoad = typeof rawOnMaxLoad === 'string' && rawOnMaxLoad.trim() ? rawOnMaxLoad.trim() : (maxLoad !== null ? 'expand_reps' : undefined);

			let cleanData: Record<string, any> = {};

			const exSlug = resolveCatalogSlug(
				exerciseName,
				rawBlock.exercise_slug ?? rawBlockData?.exercise_slug
			);

			if (slug === 'linear_progression') {
				exerciseCount++;
				const increment = Number(prog?.increment ?? rawBlock.increment ?? rawBlockData?.increment ?? 2.5);
				const rule = String(prog?.rule ?? rawBlock.progression_rule ?? rawBlockData?.progression_rule ?? 'add_each_session');
				const deloadPercent = (prog?.deload_percent ?? rawBlock.deload_percent ?? rawBlockData?.deload_percent);
				const failSequence = prog?.fail_sequence ?? rawBlock.fail_sequence ?? rawBlockData?.fail_sequence;
				const minAmrap = prog?.min_amrap_reps ?? rawBlock.min_amrap_reps ?? rawBlockData?.min_amrap_reps;

				cleanData = {
					exercise_name: exerciseName,
					sets,
					reps,
					start_load: loadNum,
					load_unit: loadUnit,
					increment,
					progression_rule: rule,
					rest_seconds: restSeconds,
					notes
				};
				if (exSlug) cleanData.exercise_slug = exSlug;
				if (typeof failSequence === 'string' && failSequence.trim()) {
					cleanData.fail_sequence = failSequence.trim();
				}
				if (typeof minAmrap === 'number' && minAmrap > 0) {
					cleanData.min_amrap_reps = minAmrap;
				}
				if (deloadPercent !== undefined && deloadPercent !== null) {
					cleanData.deload_percent = Number(deloadPercent);
				}
				if (maxLoad !== null && !isNaN(maxLoad)) {
					cleanData.max_load = maxLoad;
					cleanData.on_max_load = onMaxLoad || 'expand_reps';
				}
			} else if (slug === 'exercise') {
				exerciseCount++;
				cleanData = {
					exercise_name: exerciseName,
					sets,
					reps,
					load_value: loadNum,
					load_unit: loadUnit,
					rest_seconds: restSeconds,
					notes
				};
				if (exSlug) cleanData.exercise_slug = exSlug;
				if (maxLoad !== null && !isNaN(maxLoad)) {
					cleanData.max_load = maxLoad;
					cleanData.on_max_load = onMaxLoad || 'expand_reps';
				}
				if (prog && prog.type !== 'none') {
					if (prog.type === 'double') {
						if (!prog.min_reps || !prog.max_reps) {
							const rangeMatch = String(reps).match(/(\d+)\s*[-–]\s*(\d+)/);
							if (rangeMatch) {
								prog.min_reps = Number(rangeMatch[1]);
								prog.max_reps = Number(rangeMatch[2]);
							}
						}
					}
					cleanData.progression = prog;
				}
			} else if (slug === 'rest') {
				const duration = Number(rawBlock.duration || rawBlock.seconds || rawBlock.rest_seconds || rawBlockData?.duration || 60);
				cleanData = { duration };
			} else if (slug === 'exercise_timed') {
				exerciseCount++;
				const duration = Number(rawBlock.duration || rawBlockData?.duration || 30);
				cleanData = {
					exercise_name: exerciseName,
					duration
				};
				if (exSlug) cleanData.exercise_slug = exSlug;
			} else if (slug === 'superset') {
				exerciseCount += 2;
				const exAName = String(rawBlock.exercise_a_name ?? rawBlockData?.exercise_a_name ?? '');
				const exBName = String(rawBlock.exercise_b_name ?? rawBlockData?.exercise_b_name ?? '');
				const exASlug = resolveCatalogSlug(exAName, rawBlock.exercise_a_slug ?? rawBlockData?.exercise_a_slug);
				const exBSlug = resolveCatalogSlug(exBName, rawBlock.exercise_b_slug ?? rawBlockData?.exercise_b_slug);
				const startLoadA =
					rawBlock.start_load_a ??
					rawBlock.load_value_a ??
					rawBlock.load_a ??
					rawBlock.target_load_a ??
					rawBlockData?.start_load_a ??
					rawBlockData?.load_value_a ??
					null;
				const startLoadB =
					rawBlock.start_load_b ??
					rawBlock.load_value_b ??
					rawBlock.load_b ??
					rawBlock.target_load_b ??
					rawBlockData?.start_load_b ??
					rawBlockData?.load_value_b ??
					null;

				const repsAStr = String(rawBlock.reps_a ?? rawBlockData?.reps_a ?? '5-8');
				const repsBStr = String(rawBlock.reps_b ?? rawBlockData?.reps_b ?? '5-8');
				const matchA = repsAStr.match(/(\d+)\s*[-–]\s*(\d+)/);
				const matchB = repsBStr.match(/(\d+)\s*[-–]\s*(\d+)/);

				const minA = Number(rawBlock.min_reps_a ?? rawBlockData?.min_reps_a ?? (matchA ? matchA[1] : 5));
				const maxA = Number(rawBlock.max_reps_a ?? rawBlockData?.max_reps_a ?? (matchA ? matchA[2] : 8));
				const minB = Number(rawBlock.min_reps_b ?? rawBlockData?.min_reps_b ?? (matchB ? matchB[1] : 5));
				const maxB = Number(rawBlock.max_reps_b ?? rawBlockData?.max_reps_b ?? (matchB ? matchB[2] : 8));

				const progTypeA = String(
					rawBlock.progression_type_a ??
						rawBlockData?.progression_type_a ??
						(matchA || (minA !== maxA && minA > 0 && maxA > 0) ? 'double' : 'none')
				);
				const progTypeB = String(
					rawBlock.progression_type_b ??
						rawBlockData?.progression_type_b ??
						(matchB || (minB !== maxB && minB > 0 && maxB > 0) ? 'double' : 'none')
				);

				const rawMaxLoadA = rawBlock.max_load_a ?? rawBlockData?.max_load_a ?? rawBlock.max_load ?? rawBlockData?.max_load;
				const maxLoadA =
					rawMaxLoadA !== undefined && rawMaxLoadA !== null && rawMaxLoadA !== '' ? Number(rawMaxLoadA) : null;
				const rawOnMaxLoadA =
					rawBlock.on_max_load_a ?? rawBlockData?.on_max_load_a ?? rawBlock.on_max_load ?? rawBlockData?.on_max_load;
				const onMaxLoadA =
					typeof rawOnMaxLoadA === 'string' && rawOnMaxLoadA.trim()
						? rawOnMaxLoadA.trim()
						: maxLoadA !== null && !isNaN(maxLoadA)
							? 'expand_reps'
							: undefined;

				const rawMaxLoadB = rawBlock.max_load_b ?? rawBlockData?.max_load_b ?? rawBlock.max_load ?? rawBlockData?.max_load;
				const maxLoadB =
					rawMaxLoadB !== undefined && rawMaxLoadB !== null && rawMaxLoadB !== '' ? Number(rawMaxLoadB) : null;
				const rawOnMaxLoadB =
					rawBlock.on_max_load_b ?? rawBlockData?.on_max_load_b ?? rawBlock.on_max_load ?? rawBlockData?.on_max_load;
				const onMaxLoadB =
					typeof rawOnMaxLoadB === 'string' && rawOnMaxLoadB.trim()
						? rawOnMaxLoadB.trim()
						: maxLoadB !== null && !isNaN(maxLoadB)
							? 'expand_reps'
							: undefined;

				cleanData = {
					exercise_a_name: exAName,
					exercise_b_name: exBName,
					sets: Number(rawBlock.sets || rawBlockData?.sets || 3),
					reps_a: repsAStr,
					reps_b: repsBStr,
					progression_type_a: progTypeA,
					progression_type_b: progTypeB,
					start_load_a: startLoadA !== null && startLoadA !== '' ? Number(startLoadA) : null,
					start_load_b: startLoadB !== null && startLoadB !== '' ? Number(startLoadB) : null,
					increment_a: Number(rawBlock.increment_a ?? rawBlockData?.increment_a ?? 2.5),
					increment_b: Number(rawBlock.increment_b ?? rawBlockData?.increment_b ?? 2.5),
					load_unit_a: String(rawBlock.load_unit_a ?? rawBlockData?.load_unit_a ?? 'kg'),
					load_unit_b: String(rawBlock.load_unit_b ?? rawBlockData?.load_unit_b ?? 'kg'),
					min_reps_a: minA,
					max_reps_a: maxA,
					min_reps_b: minB,
					max_reps_b: maxB,
					progression_rule_a: String(rawBlock.progression_rule_a ?? rawBlockData?.progression_rule_a ?? 'add_each_session'),
					progression_rule_b: String(rawBlock.progression_rule_b ?? rawBlockData?.progression_rule_b ?? 'add_each_session'),
					rest_seconds: Number(rawBlock.rest_seconds ?? rawBlockData?.rest_seconds ?? 120),
					notes: String(rawBlock.notes ?? rawBlockData?.notes ?? '')
				};
				if (exASlug) cleanData.exercise_a_slug = exASlug;
				if (exBSlug) cleanData.exercise_b_slug = exBSlug;
				if (maxLoadA !== null && !isNaN(maxLoadA)) {
					cleanData.max_load_a = maxLoadA;
					cleanData.on_max_load_a = onMaxLoadA || 'expand_reps';
				}
				if (maxLoadB !== null && !isNaN(maxLoadB)) {
					cleanData.max_load_b = maxLoadB;
					cleanData.on_max_load_b = onMaxLoadB || 'expand_reps';
				}
			} else {
				if (slug === 'wave') exerciseCount++;
				cleanData = { ...(rawBlockData || rawBlock) };
				if (exSlug && slug !== 'rest' && slug !== 'section') {
					cleanData.exercise_slug = exSlug;
				}
				delete cleanData.type;
				delete cleanData.node_type_slug;
				delete cleanData.target_load;
				delete cleanData.start_load;
			}

			draftBlocks.push({
				client_id: `blk-${position}-${cryptoLikeRandom()}`,
				node_type_slug: slug,
				position: position++,
				data: cleanData
			});
		}
	}

	const canonical: CanonicalRoutineJson = {
		$schema: 'https://repengine.app/schemas/routine-v1.json',
		version: '1.0',
		name: routineName,
		description: routineDescription,
		sections
	};

	return {
		success: true,
		data: canonical,
		draftBlocks,
		summary: {
			name: routineName,
			description: routineDescription,
			sectionsCount: sections.length,
			exercisesCount: exerciseCount,
			totalBlocksCount: draftBlocks.length
		}
	};
}

/**
 * Returns a high-quality copy-paste prompt template for external LLMs (ChatGPT, Claude, Gemini)
 * instructed to output JSON strictly matching the RepEngine schema.
 */
export function generateAiPromptTemplate(): string {
	return `You are an elite strength & conditioning coach and sports scientist.
Generate a structured workout routine strictly matching the RepEngine JSON schema below (compatible with Graph Studio v2 progression & flow-control compilation).

MANDATORY RULES:
1. Return ONLY the raw valid JSON code block (no markdown explanations before or after).
2. Organize the routine into days/sections using the "sections" array.
3. Use standardized English exercise names and include "exercise_slug" (or "exercise_a_slug" / "exercise_b_slug" for supersets) when matching standard movements (e.g. "barbell_squat", "barbell_deadlift", "barbell_bench_press", "barbell_overhead_press", "barbell_bent_over_row", "pull_up", "ring_push_up", "inverted_row", "plank").
4. For each exercise, provide clean prescription ("sets", "reps", "target_load", "rest_seconds") AND a "progression" rule so RepEngine compiles explicit progression nodes in the graph:
   - "linear": adds weight each session (e.g. +2.5 kg), optionally with "max_load", "fail_sequence" (GZCLP), or "min_amrap_reps" (GZCLP T3).
   - "double": keeps weight fixed and progresses reps from min_reps to max_reps before increasing weight.
   - "rpe": autoregulated target effort based on RPE or RIR.
   - "none": fixed load without automatic progression (mobility/cardio).
5. For "superset", populate exercise_a_name/slug, reps_a, start_load_a, increment_a, and exercise_b_name/slug, reps_b, start_load_b, increment_b (plus optional max_load_a / max_load_b).
6. For 5/3/1 periodized lifts, use "type": "wave" with week_1..week_3 reps/intensity and tm_increment.

VALID SCHEMA EXAMPLE:
{
  "$schema": "https://repengine.app/schemas/routine-v1.json",
  "version": "1.0",
  "name": "Upper / Lower Strength & Hypertrophy",
  "description": "4-day periodized upper/lower split focusing on compound progression and hypertrophy.",
  "sections": [
    {
      "title": "Day 1 - Upper Power",
      "subtitle": "Chest, Back, Shoulders & Arms",
      "blocks": [
        {
          "type": "exercise",
          "exercise_name": "Bench Press",
          "exercise_slug": "barbell_bench_press",
          "sets": 3,
          "reps": "5",
          "target_load": 80,
          "load_unit": "kg",
          "rest_seconds": 180,
          "notes": "1-second pause on chest. RIR 2.",
          "progression": {
            "type": "linear",
            "increment": 2.5,
            "rule": "add_each_session"
          }
        },
        {
          "type": "superset",
          "exercise_a_name": "Pull-Up (Pronated Grip)",
          "exercise_a_slug": "pull_up",
          "exercise_b_name": "Overhead Press (OHP)",
          "exercise_b_slug": "barbell_overhead_press",
          "sets": 3,
          "reps_a": "5-8",
          "reps_b": "6-8",
          "start_load_a": 0,
          "start_load_b": 40,
          "increment_a": 2.5,
          "increment_b": 2.5,
          "rest_seconds": 90
        },
        {
          "type": "rest",
          "duration": 90
        }
      ]
    }
  ]
}

Desired parameters for my routine:
- Goal: [Hypertrophy / Strength / Calisthenics / Powerbuilding]
- Weekly Split: [e.g. Upper / Lower 4 days, PPL 6 days, Full Body 3 days]
- Experience Level: [Beginner / Intermediate / Advanced]
- Equipment Available: [Commercial gym / Barbell & Dumbbells / Home Gym Barbell + Rings]
- Constraints / Injuries: [e.g. Barbell cap 72kg, avoid heavy behind-neck pressing]
`;
}
