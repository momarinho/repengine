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
	{ slug: 'dumbbell_romanian_deadlift', name: 'Dumbbell Romanian Deadlift', category: 'Barbell & Lower Body', equipment: 'dumbbell' },
	{ slug: 'single_leg_rdl', name: 'Dumbbell Single-Leg RDL', category: 'Barbell & Lower Body', equipment: 'dumbbell' },
	{ slug: 'barbell_hip_thrust', name: 'Barbell Hip Thrust / Glute Bridge', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'machine_hip_thrust', name: 'Machine Hip Thrust', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'barbell_lunge', name: 'Lunges', category: 'Barbell & Lower Body', equipment: 'barbell' },
	{ slug: 'bulgarian_split_squat', name: 'Bulgarian Split Squat', category: 'Barbell & Lower Body', equipment: 'dumbbell' },
	{ slug: 'smith_machine_squat', name: 'Smith Machine Squat', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'leg_press', name: 'Leg Press', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'leg_extension', name: 'Leg Extension', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'leg_curl', name: 'Leg Curl', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'seated_leg_curl', name: 'Seated Leg Curl', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'hip_abduction', name: 'Machine Hip Abduction', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'standing_calf_raise', name: 'Standing Calf Raise', category: 'Barbell & Lower Body', equipment: 'machine' },
	{ slug: 'seated_calf_raise', name: 'Seated Calf Raise', category: 'Barbell & Lower Body', equipment: 'machine' },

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
	{ slug: 'bodyweight_squat', name: 'Bodyweight Squat', category: 'Rings & Bodyweight', equipment: 'bodyweight' },

	// Dumbbell & Isolation
	{ slug: 'dumbbell_bench_press', name: 'Dumbbell Bench Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_incline_press', name: 'Incline Dumbbell Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'incline_chest_press_machine', name: 'Incline Chest Press Machine', category: 'Dumbbell & Isolation', equipment: 'machine' },
	{ slug: 'dumbbell_shoulder_press', name: 'Dumbbell Shoulder Press', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'dumbbell_row', name: 'Single-Arm Dumbbell Row', category: 'Dumbbell & Isolation', equipment: 'dumbbell' },
	{ slug: 'lat_pulldown', name: 'Lat Pulldown', category: 'Dumbbell & Isolation', equipment: 'cable_band' },
	{ slug: 'seated_cable_row', name: 'Seated Cable Row', category: 'Dumbbell & Isolation', equipment: 'cable_band' },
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
	{ slug: 'lying_leg_raise', name: 'Lying Leg Raise', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'captains_chair_knee_raise', name: "Captain's Chair Knee Raise", category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'cable_crunch', name: 'Kneeling Cable Crunch', category: 'Core & Conditioning', equipment: 'cable_band' },
	{ slug: 'machine_crunch', name: 'Machine Crunch', category: 'Core & Conditioning', equipment: 'machine' },
	{ slug: 'dead_bug', name: 'Dead Bug', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'russian_twist', name: 'Russian Twist', category: 'Core & Conditioning', equipment: 'bodyweight' },
	{ slug: 'hollow_body_hold', name: 'Hollow Body Hold', category: 'Core & Conditioning', equipment: 'bodyweight', defaultDuration: 20 },
	{ slug: 'plank', name: 'Plank', category: 'Core & Conditioning', equipment: 'bodyweight', defaultDuration: 60 },
	{ slug: 'treadmill_walk', name: 'Incline Treadmill Walk (Zone 2)', category: 'Core & Conditioning', equipment: 'machine', defaultDuration: 900 },
	{ slug: 'elliptical_cardio', name: 'Elliptical Cardio (Zone 2)', category: 'Core & Conditioning', equipment: 'machine', defaultDuration: 900 },
	{ slug: 'stationary_bike', name: 'Stationary Bike (Zone 2)', category: 'Core & Conditioning', equipment: 'machine', defaultDuration: 900 },

	// Warm-up & Mobility
	{ slug: 'dynamic_warmup_mobility', name: 'Dynamic Warm-up & Joint Mobility', category: 'Warm-up & Mobility', equipment: 'bodyweight', defaultDuration: 300 },
	{ slug: 'shoulder_dislocates_prep', name: 'Shoulder Dislocates & Wrist Prep', category: 'Warm-up & Mobility', equipment: 'cable_band', defaultDuration: 180 },
	{ slug: 'jump_rope_warmup', name: 'Jump Rope / Light Cardio Warm-up', category: 'Warm-up & Mobility', equipment: 'bodyweight', defaultDuration: 300 }
];

export const EXERCISE_ALIASES: Record<string, string> = {
	'back squat': 'barbell_squat',
	'barbell squat': 'barbell_squat',
	'barbell squat (bbb 5x10)': 'barbell_squat',
	'barbell back squat': 'barbell_squat',
	'barbell front squat': 'barbell_front_squat',
	'conventional deadlift': 'barbell_deadlift',
	'barbell deadlift': 'barbell_deadlift',
	'barbell deadlift (bbb 5x10)': 'barbell_deadlift',
	'romanian deadlift': 'barbell_romanian_deadlift',
	rdl: 'barbell_romanian_deadlift',
	'barbell rdl': 'barbell_romanian_deadlift',
	'hinge progression': 'single_leg_rdl',
	'hip thrust': 'barbell_hip_thrust',
	'barbell hip thrust': 'barbell_hip_thrust',
	'glute bridge': 'barbell_hip_thrust',
	lunge: 'barbell_lunge',
	'barbell lunge': 'barbell_lunge',
	'walking lunges': 'barbell_lunge',
	'squat progression': 'bodyweight_squat',
	'lying or seated leg curl': 'leg_curl',
	'lying or seated leg curl machine': 'seated_leg_curl',
	'seated hip abduction machine': 'hip_abduction',
	'leg extension machine': 'leg_extension',
	'standing or seated calf raise': 'standing_calf_raise',
	'barbell bench press': 'barbell_bench_press',
	'barbell bench press (bbb 5x10)': 'barbell_bench_press',
	'flat barbell bench press': 'barbell_bench_press',
	'floor press': 'barbell_floor_press',
	'incline barbell bench press': 'barbell_incline_bench_press',
	'overhead press': 'barbell_overhead_press',
	'barbell overhead press': 'barbell_overhead_press',
	'overhead press (bbb 5x10)': 'barbell_overhead_press',
	ohp: 'barbell_overhead_press',
	'military press': 'barbell_overhead_press',
	'barbell row': 'barbell_bent_over_row',
	'bent-over row': 'barbell_bent_over_row',
	'bent over row': 'barbell_bent_over_row',
	'dumbbell / barbell row': 'barbell_bent_over_row',
	'ring push-up': 'ring_push_up',
	'ring pushup': 'ring_push_up',
	'push up': 'push_up',
	'push-ups': 'push_up',
	'push-up progression': 'push_up',
	'pull-up': 'pull_up',
	'pull up': 'pull_up',
	'pull-ups': 'pull_up',
	'pull-up progression': 'pull_up',
	'chin-up': 'chin_up',
	'chin up': 'chin_up',
	'chin-ups': 'chin_up',
	'inverted row': 'inverted_row',
	'inverted row progression': 'inverted_row',
	'ring row': 'inverted_row',
	dips: 'parallel_bar_dips',
	'parallel dips': 'parallel_bar_dips',
	'dip progression': 'parallel_bar_dips',
	'lat pulldown machine': 'lat_pulldown',
	'lat pulldown (or chin-up)': 'lat_pulldown',
	'dumbbell lateral raise': 'dumbbell_lateral_raise',
	'lateral raises': 'dumbbell_lateral_raise',
	'face pulls': 'face_pull',
	'cable face pull': 'face_pull',
	'bicep curls': 'bicep_curl',
	'dumbbell bicep curl': 'bicep_curl',
	'dumbbell biceps curl': 'bicep_curl',
	'dumbbell curl': 'bicep_curl',
	'hammer curls': 'hammer_curl',
	'triceps pushdown': 'tricep_pushdown',
	'cable triceps pushdown (rope or bar)': 'tricep_pushdown',
	'rope tricep pushdown': 'tricep_pushdown',
	'ab wheel': 'ab_wheel_rollout',
	'ab wheel rollout': 'ab_wheel_rollout',
	'anti-extension (ring rollout / plank)': 'ab_wheel_rollout',
	'pallof press': 'banded_pallof_press',
	'anti-rotation (pallof press / band rotation)': 'banded_pallof_press',
	'extension (reverse hyperextension / arch body)': 'reverse_hyperextension',
	'hanging knee raise': 'hanging_leg_raise',
	'hanging knee / leg raise': 'hanging_leg_raise',
	'leg raise': 'lying_leg_raise',
	'leg raises': 'lying_leg_raise',
	'lying leg raises': 'lying_leg_raise',
	'abdominal machine crunch': 'machine_crunch',
	'dead bug (controlled bracing)': 'dead_bug',
	'russian twists': 'russian_twist',
	'isometric hold: hollow body (set 1: 20s)': 'hollow_body_hold',
	'isometric hold: hollow body (set 2: 20s)': 'hollow_body_hold',
	'isometric hold: hollow body (set 3: 20s)': 'hollow_body_hold',
	'plank hold': 'plank',
	'plank hold (set 1: 45s)': 'plank',
	'plank hold (set 2: 45s)': 'plank',
	'plank hold (set 3: 45s)': 'plank',
	'elliptical or incline walk (zone 2)': 'elliptical_cardio',
	'cardio: light jogging / elliptical (20 min)': 'elliptical_cardio',
	'stationary bike or incline walk (zone 2)': 'stationary_bike',
	'cardio: steady-state brisk walking / cycling (15 min)': 'stationary_bike',
	'dynamic warm-up': 'dynamic_warmup_mobility',
	'dynamic warmup': 'dynamic_warmup_mobility',
	'dynamic warm-up & joint prep': 'dynamic_warmup_mobility'
};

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

const STRIP_QUALIFIERS_RE =
	/\b(bodyweight|weighted|strict|assisted|paused|tempo|negative|eccentric|explosive|heavy|light|band-assisted|machine-assisted|progression)\b/gi;

function lookupExactOrAlias(phrase: string): ExerciseCatalogItem | undefined {
	if (!phrase) return undefined;
	const exact = byLowerName.get(phrase);
	if (exact) return exact;
	const aliasSlug = EXERCISE_ALIASES[phrase];
	return aliasSlug ? bySlug.get(aliasSlug) : undefined;
}

function lookupWithPlurals(phrase: string): ExerciseCatalogItem | undefined {
	if (!phrase) return undefined;
	const direct = lookupExactOrAlias(phrase);
	if (direct) return direct;
	if (phrase.endsWith('es') && phrase.length > 4) {
		const hit = lookupExactOrAlias(phrase.slice(0, -1)) ?? lookupExactOrAlias(phrase.slice(0, -2));
		if (hit) return hit;
	} else if (phrase.endsWith('s') && phrase.length > 3) {
		const hit = lookupExactOrAlias(phrase.slice(0, -1));
		if (hit) return hit;
	}
	return undefined;
}

function matchSingleCatalogPhrase(raw: string): ExerciseCatalogItem | undefined {
	const clean = raw.trim().toLowerCase();
	if (!clean) return undefined;

	const direct = lookupWithPlurals(clean);
	if (direct) return direct;

	const withoutParens = clean.replace(/\([^)]*\)/g, ' ').replace(/\s+/g, ' ').trim();
	if (withoutParens && withoutParens !== clean) {
		const hit = lookupWithPlurals(withoutParens);
		if (hit) return hit;
	}

	const base = (withoutParens || clean)
		.replace(STRIP_QUALIFIERS_RE, ' ')
		.replace(/\s+/g, ' ')
		.trim();
	if (base && base !== withoutParens && base !== clean) {
		return lookupWithPlurals(base);
	}
	return undefined;
}

/**
 * Matches either an exact catalog display name, a normalized alias (including plurals/qualifiers),
 * or either side of a slash/alternative label such as "Bodyweight Pull-Up / Chin-Up".
 */
export function findCatalogExerciseByNameOrAlias(name: string | undefined): ExerciseCatalogItem | undefined {
	if (!name) return undefined;
	const direct = matchSingleCatalogPhrase(name);
	if (direct) return direct;

	if (/[/|]|\bor\b/i.test(name)) {
		const parts = name.split(/[/|]|\bor\b/i);
		for (const part of parts) {
			const hit = matchSingleCatalogPhrase(part);
			if (hit) return hit;
		}
	}
	return undefined;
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
