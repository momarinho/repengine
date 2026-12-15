package graph_runtime

import (
	"strings"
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

// PreviewGraphResult contains resolved workout days for an unsaved or saved graph without mutating state.
type PreviewGraphResult struct {
	State *GraphState           `json:"state"`
	Days  []*ResolvedWorkoutDay `json:"days"`
}

// SimulateSessionResult contains a dry-run post-workout evaluation and the resulting next prescriptions.
type SimulateSessionResult struct {
	PreviousState *GraphState           `json:"previous_state"`
	Evaluation    *EvaluationResult     `json:"evaluation"`
	NextDays      []*ResolvedWorkoutDay `json:"next_days"`
}

// ScopedExerciseStateKey returns the day-isolated key for an exercise's progression state.
func ScopedExerciseStateKey(dayID, exName string) string {
	cleanDay := strings.TrimSpace(dayID)
	cleanEx := strings.TrimSpace(exName)
	if cleanDay != "" && cleanEx != "" {
		return cleanDay + "::" + cleanEx
	}
	return cleanEx
}

// SharedExerciseNamesInGraph returns lowercased exercise names that appear in more than one workout day.
func SharedExerciseNamesInGraph(graph *WorkflowGraph) map[string]bool {
	shared := make(map[string]bool)
	if graph == nil {
		return shared
	}

	nodeMap := make(map[string]*Node, len(graph.Nodes))
	outgoing := make(map[string][]string)
	dayNodes := make([]Node, 0)
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		nodeMap[n.ID] = n
		if n.Type == NodeDayBlock {
			dayNodes = append(dayNodes, *n)
		}
	}
	for _, e := range graph.Edges {
		outgoing[e.Source] = append(outgoing[e.Source], e.Target)
	}

	daysByExercise := make(map[string]map[string]struct{})
	recordExercise := func(dayKey, exName string) {
		clean := strings.ToLower(strings.TrimSpace(exName))
		if clean == "" {
			return
		}
		if daysByExercise[clean] == nil {
			daysByExercise[clean] = make(map[string]struct{})
		}
		daysByExercise[clean][dayKey] = struct{}{}
	}

	for _, day := range dayNodes {
		dayKey := ToString(day.Data["day_id"])
		if dayKey == "" {
			dayKey = day.ID
		}

		// Collect nodes reachable via edges OR nested under day.ID via ParentID
		visited := make(map[string]bool)
		queue := []string{day.ID}
		for _, n := range graph.Nodes {
			if n.ParentID == day.ID && !visited[n.ID] {
				queue = append(queue, n.ID)
			}
		}

		for len(queue) > 0 {
			currID := queue[0]
			queue = queue[1:]
			if visited[currID] {
				continue
			}
			visited[currID] = true

			n := nodeMap[currID]
			if n == nil {
				continue
			}
			if currID != day.ID && n.Type == NodeDayBlock {
				continue
			}

			switch n.Type {
			case NodeExercise, NodeExerciseBlock, "linear_progression":
				recordExercise(dayKey, ToString(n.Data["exercise_name"]))
			case NodeSuperset:
				recordExercise(dayKey, ToString(n.Data["exercise_a_name"]))
				recordExercise(dayKey, ToString(n.Data["exercise_b_name"]))
			case NodeExerciseTimed:
				recordExercise(dayKey, ToString(n.Data["exercise_name"]))
			}

			for _, nextID := range outgoing[currID] {
				if !visited[nextID] {
					queue = append(queue, nextID)
				}
			}
		}
	}

	for ex, daySet := range daysByExercise {
		if len(daySet) > 1 {
			shared[ex] = true
		}
	}
	return shared
}

// GetDayExerciseState resolves the day-scoped ExerciseState first, falling back to the
// legacy unscoped name key only when the exercise is not shared across multiple workout days.
func GetDayExerciseState(state *GraphState, dayID, exName string, shared map[string]bool) (ExerciseState, bool) {
	if state == nil || exName == "" {
		return ExerciseState{}, false
	}
	scopedKey := ScopedExerciseStateKey(dayID, exName)
	if scopedKey != "" {
		if st, ok := state.ExerciseStates[scopedKey]; ok {
			return st, true
		}
	}
	if shared != nil && shared[strings.ToLower(strings.TrimSpace(exName))] {
		return ExerciseState{}, false
	}
	st, ok := state.ExerciseStates[exName]
	return st, ok
}

// SetDayExerciseState persists the progression state under the day-scoped key, and also
// keeps the legacy unscoped key updated when the exercise is unique to a single day.
func SetDayExerciseState(state *GraphState, dayID, exName string, exState ExerciseState, shared map[string]bool) {
	if state == nil || exName == "" {
		return
	}
	if state.ExerciseStates == nil {
		state.ExerciseStates = make(map[string]ExerciseState)
	}
	scopedKey := ScopedExerciseStateKey(dayID, exName)
	if scopedKey != "" {
		state.ExerciseStates[scopedKey] = exState
	}
	if shared == nil || !shared[strings.ToLower(strings.TrimSpace(exName))] {
		state.ExerciseStates[exName] = exState
	}
}
