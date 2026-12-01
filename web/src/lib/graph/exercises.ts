export type ExerciseCategory =
	| 'Barbell & Lower Body'
	| 'Barbell & Upper Body'
	| 'Rings & Bodyweight'
	| 'Dumbbell & Isolation'
	| 'Core & Conditioning'
	| 'Warm-up & Mobility';

export interface ExerciseCatalogItem {
	slug: string;
	name: string;
	category: ExerciseCategory;
	equipment: 'barbell' | 'dumbbell' | 'rings' | 'bodyweight' | 'cable_band' | 'machine';
	defaultDuration?: number;
}

export const EXERCISE_CATEGORIES: ExerciseCategory[] = [
	'Barbell & Lower Body',
	'Barbell & Upper Body',
	'Rings & Bodyweight',
	'Dumbbell & Isolation',
	'Core & Conditioning',
	'Warm-up & Mobility'
];

export const EXERCISE_CATALOG: ExerciseCatalogItem[] = [
	// Barbell & Lower Body
	{ slug: 'barbell_squat', name: 'Squat', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'barbell_front_squat', name: 'Front Squat', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'barbell_deadlift', name: 'Deadlift', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'barbell_romanian_deadlift', name: 'Romanian Deadlift (RDL)', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'barbell_hip_thrust', name: 'Barbell Hip Thrust / Glute Bridge', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'barbell_lunge', name: 'Lunges', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'bulgarian_split_squat', name: 'Bulgarian Split Squat', category: 'Barbell & Lower Body', equipment: 'dumbbell' },
	{ slug: 'leg_press', name: 'Leg Press', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'leg_curl', name: 'Leg Curl', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'standing_calf_raise', name: 'Standing Calf Raise', category: 'Barbell & Lower Body', equipment: 'machine' },

	// Barbell & Upper Body
	{ slug: 'barbell_bench_press', name: 'Bench Press', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'barbell_floor_press', name: 'Barbell Floor Press', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'barbell_incline_bench_press', name: 'Incline Bench Press', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'barbell_overhead_press', name: 'Overhead Press (OHP)', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'barbell_bent_over_row', name: 'Barbell Bent-Over Row', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'pendlay_row', name: 'Pendlay Row', category: 'Barbell & Upper Body', equipment: 'barbell' },
	{ slug: 'close_grip_bench_press', name: 'Close-Grip Bench Press', category: 'Barbell & Upper Body', equipment: 'barbell' },

	// Rings & Bodyweight
	{ slug: 'ring_push_up', name: 'Ring Push-Up (Controlled Depth)', category: 'Rings & Bodyweight', equipment: 'rings' },
	{ slug: 'push_up', name: 'Push-Up', category: 'Rings & Bodyweight', equipment: 'bodyweight' },
	{ slug: 'pull_up', name: 'Pull-Up (Pronated Grip)', category: 'Rings & Bodyweight', equipment: 'bodyweight' },
	{ slug: 'chin_up', name: 'Chin-Up (Supinated Grip)', category: 'Rings & Bodyweight', equipment: 'bodyweight' },
	{ slug: 'inverted_row', name: 'Inverted Row (Rings)', category: 'Rings & Bodyweight', equipment: 'rings' },
	{ slug: 'ring_dips', name: 'Ring Dips', category: 'Rings & Bodyweight', equipment: 'rings' },
	{ slug: 'parallel_bar_dips', name: 'Parallel Bar Dips', category: 'Rings & Bodyweight', equipment: 'bodyweight' },
	{ slug: 'pike_push_up', name: 'Pike Push-Up', category: 'Rings & Bodyweight', equipment: 'bodyweight' },

	// Dumbbell & Isolation
	{ slug: 'dumbbell_bench_press', name: 'Dumbbell Bench Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_incline_press', name: 'Incline Dumbbell Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_shoulder_press', name: 'Dumbbell Shoulder Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_row', name: 'Single-Arm Dumbbell Row', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_lateral_raise', name: 'Lateral Raise', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'face_pull', name: 'Face Pull', category: 'Dumbbell & Isolation', equipment: 'cable_band' },
	{ slug: 'bicep_curl', name: 'Bicep Curl', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'hammer_curl', name: 'Hammer Curl', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'tricep_pushdown', name: 'Tricep Pushdown', category: 'Dumbbell & Isolation', equipment: 'cable_band' },
	{ slug: 'overhead_tricep_extension', name: 'Overhead Tricep Extension', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },

	// Core & Conditioning
	{ slug: 'ab_wheel_rollout', name: 'Ab Wheel Rollout / RKC Plank', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'banded_pallof_press', name: 'Banded Pallof Press', category: 'Core & Conditioning', equipment: 'cable_band' },
	{ slug: 'reverse_hyperextension', name: 'Reverse Hyperextension / Arch Body Hold', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'hanging_leg_raise', name: 'Hanging Leg Raise', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'plank', name: 'Plank', category: 'Core & Conditioning', equipment: 'bodyweight', defaultDuration: 60 },

	// Warm-up & Mobility
	{ slug: 'dynamic_warmup_mobility', name: 'Dynamic Warm-up & Joint Mobility', category: 'Warm-up & Mobility', equipment: 'bodyweight', defaultDuration: 300 },
	{ slug: 'shoulder_dislocates_prep', name: 'Shoulder Dislocates & Wrist Prep', category: 'Warm-up & Mobility', equipment: 'cable_band', defaultDuration: 180 },
	{ slug: 'jump_rope_warmup', name: 'Jump Rope / Light Cardio Warm-up', category: 'Warm-up & Mobility', equipment: 'bodyweight', defaultDuration: 300 }
];

export const CUSTOM_EXERCISE_VALUE = '__custom__';

const bySlug = new Map<string, ExerciseCatalogItem>(EXERCISE_CATALOG.map((e) => [e.slug, e]));
const byLowerName = new Map<string, ExerciseCatalogItem>(EXERCISE_CATALOG.map((e) => [e.name.toLowerCase(), e]));

export function findCatalogExerciseBySlug(slug: string | undefined): ExerciseCatalogItem | undefined {
	if (!slug) return undefined;
	return bySlug.get(slug);
}

export function findCatalogExerciseByName(name: string | undefined): ExerciseCatalogItem | undefined {
	if (!name) return undefined;
	return byLowerName.get(name.trim().toLowerCase());
}

/**
 * Resolves the dropdown value ('', catalog slug, or CUSTOM_EXERCISE_VALUE)
 * for an exercise node given its persisted name and optional slug.
 */
export function resolveExerciseSelectValue(name?: string, slug?: string): string {
	if (slug === 'custom') return CUSTOM_EXERCISE_VALUE;
	if (slug && bySlug.has(slug)) return slug;
	const cleanName = (name || '').trim();
	if (!cleanName) return '';
	const matched = byLowerName.get(cleanName.toLowerCase());
	return matched ? matched.slug : CUSTOM_EXERCISE_VALUE;
}
