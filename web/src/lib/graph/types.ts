// RepEngine Graph Runtime v2 TypeScript definitions

export type NodeCategory = 'structural' | 'flow' | 'progression';

export interface NodeMeta {
	type: string;
	label: string;
	description: string;
	category: NodeCategory;
	icon: string;
	defaultData: Record<string, any>;
}

export interface Position {
	x: number;
	y: number;
}

export interface GraphNode {
	id: string;
	type: string;
	parentId?: string;
	position: Position;
	data: Record<string, any>;
	style?: Record<string, any>;
}

export interface GraphEdge {
	id: string;
	source: string;
	target: string;
	sourceHandle?: string;
	targetHandle?: string;
}

export interface WorkflowGraph {
	version: string;
	name: string;
	description?: string;
	nodes: GraphNode[];
	edges: GraphEdge[];
	variables?: Record<string, any>;
}

export interface ExerciseState {
	stage?: string;
	load: number;
	max_load?: number;
	reps?: string;
	min_reps?: number;
	max_reps?: number;
	sets?: number;
	consecutive_successes: number;
	consecutive_failures: number;
	at_equipment_cap: boolean;
	custom?: Record<string, any>;
}

export interface GraphState {
	current_day_id: string;
	cycle_count: number;
	week_count: number;
	variables: Record<string, any>;
	training_maxes: Record<string, number>;
	exercise_states: Record<string, ExerciseState>;
	history: Array<Record<string, any>>;
	updated_at?: string;
}

export interface WarmupSet {
	set_number: number;
	percentage: number;
	load: number;
	reps: number;
}

export interface ResolvedWorkoutItem {
	node_id: string;
	type: 'exercise' | 'superset' | 'exercise_timed' | 'rest';
	exercise_name?: string;
	exercise_slug?: string;
	target_load?: number;
	load_unit?: string;
	sets?: number;
	target_reps?: string;
	min_reps?: number;
	max_reps?: number;
	target_rpe?: number;
	rest_seconds?: number;
	notes?: string;
	equipment_cap?: number;
	at_equipment_cap?: boolean;
	warmup_sets?: WarmupSet[];
	duration?: number;

	// Superset fields
	exercise_a_name?: string;
	exercise_a_slug?: string;
	exercise_b_name?: string;
	exercise_b_slug?: string;
	target_load_a?: number;
	target_load_b?: number;
	load_unit_a?: string;
	load_unit_b?: string;
	reps_a?: string;
	reps_b?: string;
	min_reps_a?: number;
	max_reps_a?: number;
	min_reps_b?: number;
	max_reps_b?: number;
	equipment_cap_a?: number;
	equipment_cap_b?: number;
	at_equipment_cap_a?: boolean;
	at_equipment_cap_b?: boolean;
}

export interface ResolvedWorkoutDay {
	day_id: string;
	day_name: string;
	subtitle?: string;
	estimated_minutes?: number;
	items: ResolvedWorkoutItem[];
}

export interface WorkoutSessionLog {
	exercise_node_id?: string;
	exercise_name: string;
	sets_completed: number;
	sets_prescribed?: number;
	actual_load: number;
	target_load?: number;
	failed: boolean;
	rpe?: number;
	rir?: number;
	amrap_reps?: number;
	target_reps?: number;
	min_reps?: number;
	max_reps?: number;
}

export interface TransitionRecord {
	node_id: string;
	node_type: string;
	action: string;
	rationale: string;
}

export interface EvaluationResult {
	next_state: GraphState;
	transitions: TransitionRecord[];
	milestones?: string[];
}

export interface GraphPreviewResponse {
	state: GraphState;
	days: ResolvedWorkoutDay[];
}

export interface GraphSimulateResponse {
	previous_state: GraphState;
	evaluation: EvaluationResult;
	next_days: ResolvedWorkoutDay[];
}

export const NODE_CATALOG: NodeMeta[] = [
	// Structural
	{
		type: 'start',
		label: 'Start Workflow',
		description: 'Root configuration and equipment caps',
		category: 'structural',
		icon: 'play',
		defaultData: { equipment_caps: { barbell: 72 } }
	},
	{
		type: 'dayBlock',
		label: 'Workout Day',
		description: 'A discrete workout session container',
		category: 'structural',
		icon: 'calendar',
		defaultData: { day_id: 'day_1', name: 'Day 1', subtitle: '', estimated_minutes: 60 }
	},
	{
		type: 'exerciseBlock',
		label: 'Exercise',
		description: 'Prescribes exercise sets, reps, and target load',
		category: 'structural',
		icon: 'dumbbell',
		defaultData: {
			exercise_name: '',
			exercise_slug: '',
			sets: 3,
			reps: '8-12',
			target_load: 0,
			load_unit: 'kg',
			rest_seconds: 90
		}
	},
	{
		type: 'superset',
		label: 'Superset Pair',
		description: 'Paired antagonist exercises sharing rest periods',
		category: 'structural',
		icon: 'link',
		defaultData: {
			exercise_a_name: '',
			exercise_a_slug: '',
			exercise_b_name: '',
			exercise_b_slug: '',
			sets: 3,
			reps_a: '8-12',
			reps_b: '8-12',
			start_load_a: 0,
			start_load_b: 0,
			load_unit_a: 'kg',
			load_unit_b: 'kg',
			rest_seconds: 90
		}
	},
	{
		type: 'dayEnd',
		label: 'End Workout Day',
		description: 'Completes session and advances session pointer',
		category: 'structural',
		icon: 'check-circle',
		defaultData: { advance_day: true, next_day_id: '' }
	},

	// Flow Control
	{
		type: 'ifCondition',
		label: 'If Condition',
		description: 'Branches based on numeric expression (RPE, RIR, loads)',
		category: 'flow',
		icon: 'git-branch',
		defaultData: { left_operand: 'signal.rpe', operator: '>=', right_operand: 8.5 }
	},
	{
		type: 'switchCase',
		label: 'Switch Case',
		description: 'Multi-way routing by variable or stage',
		category: 'flow',
		icon: 'shuffle',
		defaultData: { variable_key: 'stage' }
	},
	{
		type: 'ifFailed',
		label: 'If Failed Set',
		description: 'Branches based on whether user hit required reps',
		category: 'flow',
		icon: 'alert-triangle',
		defaultData: {}
	},
	{
		type: 'merge',
		label: 'Merge Branches',
		description: 'Converges multiple execution paths back together',
		category: 'flow',
		icon: 'git-merge',
		defaultData: {}
	},
	{
		type: 'milestone',
		label: 'Milestone',
		description: 'Records an achievement or phase boundary',
		category: 'flow',
		icon: 'award',
		defaultData: { title: '', description: '' }
	},

	// Progression & Autoregulation
	{
		type: 'adjustWeight',
		label: 'Adjust Weight',
		description: 'Increments or decrements target exercise load',
		category: 'progression',
		icon: 'trending-up',
		defaultData: { exercise_name: '', delta: 2.5, equipment_cap: 72 }
	},
	{
		type: 'adjustTM',
		label: 'Adjust TM',
		description: 'Adjusts Training Max for periodized wave programs',
		category: 'progression',
		icon: 'activity',
		defaultData: { lift_name: '', delta: 2.5 }
	},
	{
		type: 'changeStage',
		label: 'Change Stage',
		description: 'Transitions exercise tier (e.g. GZCLP 5x3 -> 6x2)',
		category: 'progression',
		icon: 'layers',
		defaultData: { exercise_name: '', new_stage: 'stage_2', sets: 6, reps: '2' }
	},
	{
		type: 'waveLoad',
		label: 'Wave Load',
		description: 'Calculates percentage of TM for 5/3/1 or DUP',
		category: 'progression',
		icon: 'wave',
		defaultData: { base_variable: 'Squat_TM', percentage: 85, round_to: 2.5 }
	},
	{
		type: 'deload',
		label: 'Deload',
		description: 'Reduces loads or training max by a percentage',
		category: 'progression',
		icon: 'arrow-down-circle',
		defaultData: { exercise_name: 'all', reduction_percentage: 15 }
	},
	{
		type: 'testMax',
		label: 'Test Rep Max',
		description: 'Calculates estimated 1RM from AMRAP set',
		category: 'progression',
		icon: 'crosshair',
		defaultData: { exercise_name: '', formula: 'epley' }
	},
	{
		type: 'warmupSets',
		label: 'Warmup Sets',
		description: 'Generates progressive warmup distribution sets',
		category: 'progression',
		icon: 'flame',
		defaultData: {
			sets_distribution: [
				{ pct: 50, reps: 5 },
				{ pct: 70, reps: 3 }
			]
		}
	}
];
