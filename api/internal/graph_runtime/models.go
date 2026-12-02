package graph_runtime

import (
	"time"
)

// WorkflowGraph represents a complete executable v2 workflow graph.
type WorkflowGraph struct {
	Version     string         `json:"version"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Nodes       []Node         `json:"nodes"`
	Edges       []Edge         `json:"edges"`
	Variables   map[string]any `json:"variables,omitempty"`
}

// Node represents a single node in the graph.
type Node struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	ParentID string         `json:"parentId,omitempty"`
	Position Position       `json:"position,omitempty"`
	Data     map[string]any `json:"data"`
}

// Position coordinates for visual canvas.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Edge represents a directed connection between two nodes.
type Edge struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle,omitempty"`
	TargetHandle string `json:"targetHandle,omitempty"`
}

// GraphState stores the persistent progression state for a user and workflow.
type GraphState struct {
	CurrentDayID   string                   `json:"current_day_id"`
	CycleCount     int                      `json:"cycle_count"`
	WeekCount      int                      `json:"week_count"`
	Variables      map[string]any           `json:"variables"`
	TrainingMaxes  map[string]float64       `json:"training_maxes"`
	ExerciseStates map[string]ExerciseState `json:"exercise_states"`
	History        []map[string]any         `json:"history"`
	UpdatedAt      time.Time                `json:"updated_at,omitempty"`
}

// ExerciseState holds active stage, load, and progression counters for an exercise.
type ExerciseState struct {
	Stage                 string         `json:"stage,omitempty"`
	Load                  float64        `json:"load"`
	MaxLoad               float64        `json:"max_load,omitempty"`
	Reps                  string         `json:"reps,omitempty"`
	MinReps               int            `json:"min_reps,omitempty"`
	MaxReps               int            `json:"max_reps,omitempty"`
	Sets                  int            `json:"sets,omitempty"`
	ConsecutiveSuccesses  int            `json:"consecutive_successes"`
	ConsecutiveFailures   int            `json:"consecutive_failures"`
	AtEquipmentCap        bool           `json:"at_equipment_cap"`
	Custom                map[string]any `json:"custom,omitempty"`
}

// WarmupSet represents an auto-generated warmup set.
type WarmupSet struct {
	SetNumber  int     `json:"set_number"`
	Percentage float64 `json:"percentage"`
	Load       float64 `json:"load"`
	Reps       int     `json:"reps"`
}

// ResolvedWorkoutItem represents a prescribed item in a resolved workout day.
type ResolvedWorkoutItem struct {
	NodeID         string      `json:"node_id"`
	Type           string      `json:"type"` // "exercise", "superset", "exercise_timed", "rest"
	ExerciseName   string      `json:"exercise_name,omitempty"`
	ExerciseSlug   string      `json:"exercise_slug,omitempty"`
	TargetLoad     float64     `json:"target_load,omitempty"`
	LoadUnit       string      `json:"load_unit,omitempty"`
	Sets           int         `json:"sets,omitempty"`
	TargetReps     string      `json:"target_reps,omitempty"`
	MinReps        int         `json:"min_reps,omitempty"`
	MaxReps        int         `json:"max_reps,omitempty"`
	TargetRPE      float64     `json:"target_rpe,omitempty"`
	RestSeconds    int         `json:"rest_seconds,omitempty"`
	Notes          string      `json:"notes,omitempty"`
	EquipmentCap   float64     `json:"equipment_cap,omitempty"`
	AtEquipmentCap bool        `json:"at_equipment_cap,omitempty"`
	WarmupSets     []WarmupSet `json:"warmup_sets,omitempty"`
	Duration       int         `json:"duration,omitempty"` // For timed exercises

	// Superset fields
	ExerciseAName   string  `json:"exercise_a_name,omitempty"`
	ExerciseASlug   string  `json:"exercise_a_slug,omitempty"`
	ExerciseBName   string  `json:"exercise_b_name,omitempty"`
	ExerciseBSlug   string  `json:"exercise_b_slug,omitempty"`
	TargetLoadA     float64 `json:"target_load_a,omitempty"`
	TargetLoadB     float64 `json:"target_load_b,omitempty"`
	LoadUnitA       string  `json:"load_unit_a,omitempty"`
	LoadUnitB       string  `json:"load_unit_b,omitempty"`
	RepsA           string  `json:"reps_a,omitempty"`
	RepsB           string  `json:"reps_b,omitempty"`
	MinRepsA        int     `json:"min_reps_a,omitempty"`
	MaxRepsA        int     `json:"max_reps_a,omitempty"`
	MinRepsB        int     `json:"min_reps_b,omitempty"`
	MaxRepsB        int     `json:"max_reps_b,omitempty"`
	EquipmentCapA   float64 `json:"equipment_cap_a,omitempty"`
	EquipmentCapB   float64 `json:"equipment_cap_b,omitempty"`
	AtEquipmentCapA bool    `json:"at_equipment_cap_a,omitempty"`
	AtEquipmentCapB bool    `json:"at_equipment_cap_b,omitempty"`
}

// ResolvedWorkoutDay represents the linearized workout prescribed for the gym player.
type ResolvedWorkoutDay struct {
	DayID            string                `json:"day_id"`
	DayName          string                `json:"day_name"`
	Subtitle         string                `json:"subtitle,omitempty"`
	EstimatedMinutes int                   `json:"estimated_minutes,omitempty"`
	Items            []ResolvedWorkoutItem `json:"items"`
}

// WorkoutSessionLog is the signal input delivered by the player when a workout/exercise concludes.
type WorkoutSessionLog struct {
	ExerciseNodeID string  `json:"exercise_node_id"`
	ExerciseName   string  `json:"exercise_name"`
	SetsCompleted  int     `json:"sets_completed"`
	SetsPrescribed int     `json:"sets_prescribed"`
	ActualLoad     float64 `json:"actual_load"`
	TargetLoad     float64 `json:"target_load"`
	Failed         bool    `json:"failed"`
	RPE            float64 `json:"rpe,omitempty"`
	RIR            float64 `json:"rir,omitempty"`
	AMRAPReps      int     `json:"amrap_reps,omitempty"`
	TargetReps     int     `json:"target_reps,omitempty"`
	MinReps        int     `json:"min_reps,omitempty"`
	MaxReps        int     `json:"max_reps,omitempty"`
}

// TransitionRecord describes an individual state mutation or routing decision.
type TransitionRecord struct {
	NodeID    string `json:"node_id"`
	NodeType  string `json:"node_type"`
	Action    string `json:"action"`
	Rationale string `json:"rationale"`
}

// EvaluationResult contains the output of post-workout graph execution.
type EvaluationResult struct {
	NextState   *GraphState        `json:"next_state"`
	Transitions []TransitionRecord `json:"transitions"`
	Milestones  []string           `json:"milestones,omitempty"`
}
