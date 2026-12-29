package graph_runtime

import (
	"testing"
)

// TestResolveDay_BasicAndSuperset tests linearized workout resolution including supersets and equipment limits.
func TestResolveDay_BasicAndSuperset(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Full Body with Superset",
		Nodes: []Node{
			{
				ID:   "start",
				Type: NodeStart,
				Data: map[string]any{
					"equipment_caps": map[string]any{
						"barbell": 72.0,
					},
				},
			},
			{
				ID:   "day_1",
				Type: NodeDayBlock,
				Data: map[string]any{
					"day_id":            "day_1",
					"name":              "Day 1 - Push & Pull",
					"subtitle":          "Rings & Barbell",
					"estimated_minutes": 60,
				},
			},
			{
				ID:   "warmup_squat",
				Type: NodeWarmupSets,
				Data: map[string]any{
					"sets_distribution": []any{
						map[string]any{"pct": 50.0, "reps": 5},
						map[string]any{"pct": 70.0, "reps": 3},
					},
				},
			},
			{
				ID:   "ex_squat",
				Type: NodeExerciseBlock,
				Data: map[string]any{
					"exercise_name": "Squat",
					"target_load":   60.0,
					"sets":          3,
					"reps":          "5",
					"min_reps":      5,
					"max_reps":      8,
					"max_load":      72.0,
				},
			},
			{
				ID:   "super_rings",
				Type: NodeSuperset,
				Data: map[string]any{
					"exercise_a_name": "Ring Push-Up",
					"exercise_b_name": "Inverted Row",
					"sets":            3,
					"reps_a":          "8",
					"reps_b":          "8",
					"start_load_a":    0.0,
					"start_load_b":    0.0,
					"rest_seconds":    90,
				},
			},
			{
				ID:   "day_1_end",
				Type: NodeDayEnd,
				Data: map[string]any{
					"advance_day": true,
					"next_day_id": "day_2",
				},
			},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "warmup_squat"},
			{ID: "e3", Source: "warmup_squat", Target: "ex_squat"},
			{ID: "e4", Source: "ex_squat", Target: "super_rings"},
			{ID: "e5", Source: "super_rings", Target: "day_1_end"},
		},
	}

	state := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Squat": {Load: 75.0}, // User progressed to 75kg, but equipment cap is 72kg!
		},
	}

	resolved, err := ResolveDay(graph, state, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay failed: %v", err)
	}

	if resolved.DayID != "day_1" {
		t.Errorf("expected day_id day_1, got %s", resolved.DayID)
	}
	if len(resolved.Items) != 2 {
		t.Fatalf("expected 2 items (1 exercise + 1 superset), got %d", len(resolved.Items))
	}

	// 1. Squat should be capped at 72kg
	squatItem := resolved.Items[0]
	if squatItem.ExerciseName != "Squat" {
		t.Errorf("expected first item Squat, got %s", squatItem.ExerciseName)
	}
	if squatItem.TargetLoad != 72.0 {
		t.Errorf("expected Squat load capped at 72.0 kg, got %.1f", squatItem.TargetLoad)
	}
	if !squatItem.AtEquipmentCap {
		t.Errorf("expected AtEquipmentCap to be true for Squat")
	}
	if len(squatItem.WarmupSets) != 2 {
		t.Fatalf("expected 2 warmup sets, got %d", len(squatItem.WarmupSets))
	}
	// 50% of 72 = 36 -> rounded to 2.5 is 35 or 37.5
	if squatItem.WarmupSets[0].Percentage != 50.0 {
		t.Errorf("expected 50%% warmup, got %.1f", squatItem.WarmupSets[0].Percentage)
	}

	// 2. Superset
	superItem := resolved.Items[1]
	if superItem.Type != "superset" {
		t.Errorf("expected item type superset, got %s", superItem.Type)
	}
	if superItem.ExerciseAName != "Ring Push-Up" || superItem.ExerciseBName != "Inverted Row" {
		t.Errorf("unexpected superset exercises: %s + %s", superItem.ExerciseAName, superItem.ExerciseBName)
	}
}

// TestGZCLP_Complete3TierFailureProgression tests full GZCLP:
// Stage 1 (5x3+) -> fail -> Stage 2 (6x2+) -> fail -> Stage 3 (10x1+) -> fail -> test 5RM & reset 85% to Stage 1.
func TestGZCLP_Complete3TierFailureProgression(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "GZCLP Tier 1 Squat Progression",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1", "name": "Day 1"}},
			{
				ID:   "ex_squat",
				Type: NodeExerciseBlock,
				Data: map[string]any{
					"exercise_name": "Squat",
					"sets":          5,
					"reps":          "3",
					"min_reps":      3,
				},
			},
			{ID: "check_failed", Type: NodeIfFailed, Data: map[string]any{}},
			// Success branch: add 2.5 kg
			{
				ID:   "add_weight",
				Type: NodeAdjustWeight,
				Data: map[string]any{
					"exercise_name": "Squat",
					"delta":         2.5,
				},
			},
			// Failure branch: switch based on current stage
			{
				ID:   "switch_stage",
				Type: NodeSwitchCase,
				Data: map[string]any{
					"variable_key": "squat_stage",
				},
			},
			// Stage 1 -> Stage 2 (6x2+)
			{
				ID:   "to_stage_2",
				Type: NodeChangeStage,
				Data: map[string]any{
					"exercise_name": "Squat",
					"new_stage":     "stage_2",
					"sets":          6,
					"reps":          "2",
				},
			},
			{
				ID:   "set_stage_2_var",
				Type: NodeAdjustState,
				Data: map[string]any{
					"variable_name": "squat_stage",
					"operation":     "set",
					"value":         "stage_2",
				},
			},
			// Stage 2 -> Stage 3 (10x1+)
			{
				ID:   "to_stage_3",
				Type: NodeChangeStage,
				Data: map[string]any{
					"exercise_name": "Squat",
					"new_stage":     "stage_3",
					"sets":          10,
					"reps":          "1",
				},
			},
			{
				ID:   "set_stage_3_var",
				Type: NodeAdjustState,
				Data: map[string]any{
					"variable_name": "squat_stage",
					"operation":     "set",
					"value":         "stage_3",
				},
			},
			// Stage 3 -> Test 5RM & Reset 85% back to Stage 1
			{
				ID:   "test_5rm",
				Type: NodeTestMax,
				Data: map[string]any{
					"exercise_name": "Squat",
					"formula":       "epley",
				},
			},
			{
				ID:   "deload_85pct",
				Type: NodeDeload,
				Data: map[string]any{
					"exercise_name":        "Squat",
					"reduction_percentage": 15.0, // 85% reset
				},
			},
			{
				ID:   "reset_to_stage_1",
				Type: NodeChangeStage,
				Data: map[string]any{
					"exercise_name": "Squat",
					"new_stage":     "stage_1",
					"sets":          5,
					"reps":          "3",
				},
			},
			{
				ID:   "set_stage_1_var",
				Type: NodeAdjustState,
				Data: map[string]any{
					"variable_name": "squat_stage",
					"operation":     "set",
					"value":         "stage_1",
				},
			},
			{ID: "day_end", Type: NodeDayEnd, Data: map[string]any{}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "ex_squat"},
			{ID: "e3", Source: "ex_squat", Target: "check_failed"},
			// Success: add weight and end
			{ID: "e4", Source: "check_failed", Target: "add_weight", SourceHandle: "success"},
			{ID: "e5", Source: "add_weight", Target: "day_end"},
			// Failure: switch stage
			{ID: "e6", Source: "check_failed", Target: "switch_stage", SourceHandle: "failed"},
			// If in stage_1 -> to_stage_2
			{ID: "e7", Source: "switch_stage", Target: "to_stage_2", SourceHandle: "stage_1"},
			{ID: "e8", Source: "to_stage_2", Target: "set_stage_2_var"},
			{ID: "e9", Source: "set_stage_2_var", Target: "day_end"},
			// If in stage_2 -> to_stage_3
			{ID: "e10", Source: "switch_stage", Target: "to_stage_3", SourceHandle: "stage_2"},
			{ID: "e11", Source: "to_stage_3", Target: "set_stage_3_var"},
			{ID: "e12", Source: "set_stage_3_var", Target: "day_end"},
			// If in stage_3 -> test_5rm -> deload -> reset to stage_1
			{ID: "e13", Source: "switch_stage", Target: "test_5rm", SourceHandle: "stage_3"},
			{ID: "e14", Source: "test_5rm", Target: "deload_85pct"},
			{ID: "e15", Source: "deload_85pct", Target: "reset_to_stage_1"},
			{ID: "e16", Source: "reset_to_stage_1", Target: "set_stage_1_var"},
			{ID: "e17", Source: "set_stage_1_var", Target: "day_end"},
		},
	}

	initialState := &GraphState{
		CurrentDayID: "day_1",
		Variables: map[string]any{
			"squat_stage": "stage_1",
		},
		ExerciseStates: map[string]ExerciseState{
			"Squat": {
				Stage: "stage_1",
				Load:  60.0,
				Sets:  5,
				Reps:  "3",
			},
		},
		TrainingMaxes: make(map[string]float64),
	}

	// Step 1: User succeeds at 60kg in Stage 1 -> Load increases to 62.5kg
	successLog := []WorkoutSessionLog{
		{
			ExerciseName:  "Squat",
			ActualLoad:    60.0,
			SetsCompleted: 5,
			Failed:        false,
		},
	}
	res1, err := EvaluateSession(graph, initialState, successLog)
	if err != nil {
		t.Fatalf("Session 1 evaluation failed: %v", err)
	}
	if res1.NextState.ExerciseStates["Squat"].Load != 62.5 {
		t.Fatalf("expected Squat load 62.5 kg, got %.1f", res1.NextState.ExerciseStates["Squat"].Load)
	}
	if res1.NextState.ExerciseStates["Squat"].Stage != "stage_1" {
		t.Fatalf("expected stage_1, got %s", res1.NextState.ExerciseStates["Squat"].Stage)
	}

	// Step 2: User fails at 62.5kg in Stage 1 -> Transitions to Stage 2 (6x2+)
	failLog1 := []WorkoutSessionLog{
		{
			ExerciseName:  "Squat",
			ActualLoad:    62.5,
			SetsCompleted: 4, // failed to complete 5 sets
			Failed:        true,
		},
	}
	res2, err := EvaluateSession(graph, res1.NextState, failLog1)
	if err != nil {
		t.Fatalf("Session 2 evaluation failed: %v", err)
	}
	st2 := res2.NextState.ExerciseStates["Squat"]
	if st2.Stage != "stage_2" {
		t.Fatalf("expected Squat stage_2 after fail in stage_1, got %s", st2.Stage)
	}
	if st2.Sets != 6 || st2.Reps != "2" {
		t.Fatalf("expected Squat 6x2 in stage_2, got %dx%s", st2.Sets, st2.Reps)
	}
	if res2.NextState.Variables["squat_stage"] != "stage_2" {
		t.Fatalf("expected squat_stage variable stage_2, got %v", res2.NextState.Variables["squat_stage"])
	}

	// Step 3: User fails in Stage 2 -> Transitions to Stage 3 (10x1+)
	failLog2 := []WorkoutSessionLog{
		{
			ExerciseName:  "Squat",
			ActualLoad:    62.5,
			SetsCompleted: 5,
			Failed:        true,
		},
	}
	res3, err := EvaluateSession(graph, res2.NextState, failLog2)
	if err != nil {
		t.Fatalf("Session 3 evaluation failed: %v", err)
	}
	st3 := res3.NextState.ExerciseStates["Squat"]
	if st3.Stage != "stage_3" {
		t.Fatalf("expected Squat stage_3 after fail in stage_2, got %s", st3.Stage)
	}
	if st3.Sets != 10 || st3.Reps != "1" {
		t.Fatalf("expected Squat 10x1 in stage_3, got %dx%s", st3.Sets, st3.Reps)
	}

	// Step 4: User fails in Stage 3 -> AMRAP test max & 85% reset back to Stage 1!
	failLog3 := []WorkoutSessionLog{
		{
			ExerciseName:  "Squat",
			ActualLoad:    62.5,
			AMRAPReps:     5, // AMRAP 5 reps at 62.5kg
			SetsCompleted: 8,
			Failed:        true,
		},
	}
	res4, err := EvaluateSession(graph, res3.NextState, failLog3)
	if err != nil {
		t.Fatalf("Session 4 evaluation failed: %v", err)
	}
	stReset := res4.NextState.ExerciseStates["Squat"]
	if stReset.Stage != "stage_1" {
		t.Fatalf("expected Squat to reset to stage_1, got %s", stReset.Stage)
	}
	if stReset.Sets != 5 || stReset.Reps != "3" {
		t.Fatalf("expected Squat 5x3 after reset, got %dx%s", stReset.Sets, stReset.Reps)
	}
	// 62.5 * (1 + 5/30) = 72.91 -> rounded 72.5 kg estimated 1RM
	// 62.5 * 0.85 = 53.125 -> rounded to 2.5kg is 52.5 kg
	if stReset.Load != 52.5 {
		t.Fatalf("expected 85%% deloaded load 52.5 kg, got %.1f kg", stReset.Load)
	}
}

// TestAutoregulation_RPEFloatPrecision verifies that float RPE comparisons (e.g. 8.5)
// are accurately evaluated without integer truncation bugs.
func TestAutoregulation_RPEFloatPrecision(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "RPE Autoregulation",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1"}},
			{ID: "ex_bench", Type: NodeExerciseBlock, Data: map[string]any{"exercise_name": "Bench Press"}},
			// Condition: if RPE >= 8.5
			{
				ID:   "check_rpe_heavy",
				Type: NodeIfCondition,
				Data: map[string]any{
					"left_operand":  "signal.rpe",
					"operator":      ">=",
					"right_operand": 8.5,
				},
			},
			// High exertion (RPE >= 8.5): hold weight (delta 0)
			{
				ID:   "hold_weight",
				Type: NodeAdjustWeight,
				Data: map[string]any{"exercise_name": "Bench Press", "delta": 0.0},
			},
			// Moderate/low exertion (RPE < 8.5): increase by 2.5 kg
			{
				ID:   "add_weight",
				Type: NodeAdjustWeight,
				Data: map[string]any{"exercise_name": "Bench Press", "delta": 2.5},
			},
			{ID: "day_end", Type: NodeDayEnd, Data: map[string]any{}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "ex_bench"},
			{ID: "e3", Source: "ex_bench", Target: "check_rpe_heavy"},
			{ID: "e4", Source: "check_rpe_heavy", Target: "hold_weight", SourceHandle: "true"},
			{ID: "e5", Source: "check_rpe_heavy", Target: "add_weight", SourceHandle: "false"},
			{ID: "e6", Source: "hold_weight", Target: "day_end"},
			{ID: "e7", Source: "add_weight", Target: "day_end"},
		},
	}

	state := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Bench Press": {Load: 80.0},
		},
	}

	// Case A: RPE = 8.5 -> Exactly hits >= 8.5 condition! Should hold at 80.0kg
	logA := []WorkoutSessionLog{
		{
			ExerciseName: "Bench Press",
			ActualLoad:   80.0,
			RPE:          8.5,
		},
	}
	resA, err := EvaluateSession(graph, state, logA)
	if err != nil {
		t.Fatalf("EvaluateSession A failed: %v", err)
	}
	if resA.NextState.ExerciseStates["Bench Press"].Load != 80.0 {
		t.Fatalf("expected load to hold at 80.0kg for RPE 8.5, got %.1f", resA.NextState.ExerciseStates["Bench Press"].Load)
	}

	// Case B: RPE = 8.0 -> Below 8.5 (even though both have int part 8). Should add 2.5kg!
	logB := []WorkoutSessionLog{
		{
			ExerciseName: "Bench Press",
			ActualLoad:   80.0,
			RPE:          8.0,
		},
	}
	resB, err := EvaluateSession(graph, state, logB)
	if err != nil {
		t.Fatalf("EvaluateSession B failed: %v", err)
	}
	if resB.NextState.ExerciseStates["Bench Press"].Load != 82.5 {
		t.Fatalf("expected load to increase to 82.5kg for RPE 8.0, got %.1f", resB.NextState.ExerciseStates["Bench Press"].Load)
	}
}

// TestEquipmentCap_PlateLimit72kg verifies plate caps are respected during progression.
func TestEquipmentCap_PlateLimit72kg(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Home Gym 72kg Cap",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1"}},
			{ID: "ex_deadlift", Type: NodeExerciseBlock, Data: map[string]any{"exercise_name": "Deadlift"}},
			{
				ID:   "add_deadlift_weight",
				Type: NodeAdjustWeight,
				Data: map[string]any{
					"exercise_name": "Deadlift",
					"delta":         5.0,
					"equipment_cap": 72.0, // Cap at 72 kg
				},
			},
			{ID: "day_end", Type: NodeDayEnd, Data: map[string]any{}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "ex_deadlift"},
			{ID: "e3", Source: "ex_deadlift", Target: "add_deadlift_weight"},
			{ID: "e4", Source: "add_deadlift_weight", Target: "day_end"},
		},
	}

	// Deadlift is at 70kg; +5kg would be 75kg, but must clamp at 72kg
	state := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Deadlift": {Load: 70.0},
		},
	}

	logs := []WorkoutSessionLog{
		{
			ExerciseName:  "Deadlift",
			ActualLoad:    70.0,
			SetsCompleted: 3,
			Failed:        false,
		},
	}

	res, err := EvaluateSession(graph, state, logs)
	if err != nil {
		t.Fatalf("EvaluateSession failed: %v", err)
	}

	dlState := res.NextState.ExerciseStates["Deadlift"]
	if dlState.Load != 72.0 {
		t.Fatalf("expected Deadlift capped at 72.0 kg, got %.1f", dlState.Load)
	}
	if !dlState.AtEquipmentCap {
		t.Fatalf("expected AtEquipmentCap to be true")
	}
}

func TestEquipmentCap_ExpandsRepsThenSetsUpToCeiling(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Home Gym Cap Volume Progression",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1"}},
			{
				ID:   "ex_deadlift",
				Type: NodeExerciseBlock,
				Data: map[string]any{
					"exercise_name": "Deadlift",
					"sets":          3,
					"reps":          "5-8",
					"min_reps":      5,
					"max_reps":      8,
					"target_load":   70.0,
					"equipment_cap": 72.0,
				},
			},
			{
				ID:   "add_deadlift_weight",
				Type: NodeAdjustWeight,
				Data: map[string]any{
					"exercise_name": "Deadlift",
					"delta":         2.5,
					"equipment_cap": 72.0,
				},
			},
			{ID: "day_end", Type: NodeDayEnd, Data: map[string]any{}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "ex_deadlift"},
			{ID: "e3", Source: "ex_deadlift", Target: "add_deadlift_weight"},
			{ID: "e4", Source: "add_deadlift_weight", Target: "day_end"},
		},
	}

	step := func(st *GraphState) *EvaluationResult {
		t.Helper()
		res, err := EvaluateSession(graph, st, []WorkoutSessionLog{
			{ExerciseName: "Deadlift", ActualLoad: st.ExerciseStates["Deadlift"].Load, SetsCompleted: 3, Failed: false},
		})
		if err != nil {
			t.Fatalf("EvaluateSession failed: %v", err)
		}
		return res
	}

	expected := []struct {
		sets int
		reps string
		mile bool
	}{
		{3, "5-10", false},
		{3, "5-12", false},
		{4, "5-8", false},
		{4, "5-10", false},
		{4, "5-12", false},
		{5, "5-8", false},
		{5, "5-10", false},
		{5, "5-12", false},
		{5, "5-12", true},
	}

	state := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Deadlift": {Load: 70.0},
		},
	}

	// Step 0: 70 -> 72kg clamps first without expanding reps/sets yet.
	res := step(state)
	dl := res.NextState.ExerciseStates["Deadlift"]
	if dl.Load != 72.0 || !dl.AtEquipmentCap || dl.Sets != 0 || dl.Reps != "" {
		t.Fatalf("initial cap step unexpected: %+v", dl)
	}
	state = res.NextState

	for i, want := range expected {
		res = step(state)
		dl = res.NextState.ExerciseStates["Deadlift"]
		if dl.Load != 72.0 || !dl.AtEquipmentCap || dl.Sets != want.sets || dl.Reps != want.reps {
			t.Fatalf("step %d: got %d×%s (load %.1f), want %d×%s", i+1, dl.Sets, dl.Reps, dl.Load, want.sets, want.reps)
		}
		hasMile := len(res.Milestones) > 0
		if hasMile != want.mile {
			t.Fatalf("step %d: hasMilestone=%v, want %v (%v)", i+1, hasMile, want.mile, res.Milestones)
		}
		state = res.NextState
	}

	// Verify resolver exposes the escalated sets/reps and cap flag.
	day, err := ResolveDay(graph, state, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay failed: %v", err)
	}
	if len(day.Items) == 0 || day.Items[0].Sets != 5 || day.Items[0].TargetReps != "5-12" || !day.Items[0].AtEquipmentCap {
		t.Fatalf("resolved item unexpected: %+v", day.Items)
	}
}

// TestInfiniteLoopDetection tests that uncontrolled graph cycles are rejected.
func TestInfiniteLoopDetection(t *testing.T) {
	// Circular graph without loop bounds: A -> B -> A
	badGraph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Uncontrolled Loop",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1"}},
			{ID: "node_a", Type: NodeAdjustState, Data: map[string]any{"variable_name": "counter", "operation": "increment", "value": 1}},
			{ID: "node_b", Type: NodeAdjustState, Data: map[string]any{"variable_name": "counter", "operation": "increment", "value": 1}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "node_a"},
			{ID: "e3", Source: "node_a", Target: "node_b"},
			{ID: "e4", Source: "node_b", Target: "node_a"}, // Illegal cycle!
		},
	}

	err := ValidateGraph(badGraph)
	if err == nil {
		t.Fatalf("expected ValidateGraph to reject uncontrolled circular graph, but got nil")
	}
}

// Test531_WaveLoadProgressionAndDeload tests percentage-based wave loads, TM adjustments, and deloading.
func Test531_WaveLoadProgressionAndDeload(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "5/3/1 Squat Cycle",
		Nodes: []Node{
			{ID: "start", Type: NodeStart, Data: map[string]any{}},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1", "name": "Week 3 1+ Day"}},
			{
				ID:   "wave_squat",
				Type: NodeWaveLoad,
				Data: map[string]any{
					"base_variable": "Squat_TM",
					"percentage":    95.0, // Week 3 1+ top set: 95% of TM
					"round_to":      2.5,
				},
			},
			{
				ID:   "ex_squat",
				Type: NodeExerciseBlock,
				Data: map[string]any{
					"exercise_name": "Squat",
					"sets":          3,
					"reps":          "1+",
				},
			},
			{
				ID:   "adjust_tm_squat",
				Type: NodeAdjustTM,
				Data: map[string]any{
					"lift_name": "Squat_TM",
					"delta":     5.0, // +5kg for lower body lifts
				},
			},
			{ID: "day_end", Type: NodeDayEnd, Data: map[string]any{}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "start", Target: "day_1"},
			{ID: "e2", Source: "day_1", Target: "wave_squat"},
			{ID: "e3", Source: "wave_squat", Target: "ex_squat"},
			{ID: "e4", Source: "ex_squat", Target: "adjust_tm_squat"},
			{ID: "e5", Source: "adjust_tm_squat", Target: "day_end"},
		},
	}

	state := &GraphState{
		CurrentDayID: "day_1",
		TrainingMaxes: map[string]float64{
			"Squat_TM": 100.0,
		},
		Variables: make(map[string]any),
	}

	// 1. Resolve Day: 95% of 100kg = 95.0 kg
	resolved, err := ResolveDay(graph, state, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay failed: %v", err)
	}
	if len(resolved.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resolved.Items))
	}
	if resolved.Items[0].TargetLoad != 95.0 {
		t.Fatalf("expected wave load 95.0 kg, got %.1f", resolved.Items[0].TargetLoad)
	}

	// 2. Evaluate Session: user completes 1+ set with 5 reps.
	// TM should advance from 100.0 to 105.0 kg.
	logs := []WorkoutSessionLog{
		{
			ExerciseName:  "Squat",
			ActualLoad:    95.0,
			AMRAPReps:     5,
			SetsCompleted: 3,
			Failed:        false,
		},
	}
	evalRes, err := EvaluateSession(graph, state, logs)
	if err != nil {
		t.Fatalf("EvaluateSession failed: %v", err)
	}
	newTM := evalRes.NextState.TrainingMaxes["Squat_TM"]
	if newTM != 105.0 {
		t.Fatalf("expected Squat_TM to increase to 105.0 kg, got %.1f", newTM)
	}
}

// TestBidirectionalConversion_BlocksToGraphAndBack tests that blocks convert to graph and back losslessly.
func TestBidirectionalConversion_BlocksToGraphAndBack(t *testing.T) {
	originalBlocks := []LegacyBlock{
		{
			NodeTypeSlug: "section",
			Position:     0,
			Data: map[string]any{
				"kind":     "day",
				"title":    "Day 1 - Push",
				"subtitle": "Chest & Shoulders",
			},
		},
		{
			NodeTypeSlug: "exercise",
			Position:     1,
			Data: map[string]any{
				"exercise_name": "Bench Press",
				"sets":          3,
				"reps":          "5",
				"target_load":   80.0,
				"max_load":      100.0,
			},
		},
		{
			NodeTypeSlug: "superset",
			Position:     2,
			Data: map[string]any{
				"exercise_a_name": "Incline DB Press",
				"exercise_b_name": "Lateral Raise",
				"sets":            3,
				"reps_a":          "10",
				"reps_b":          "15",
			},
		},
	}

	graph := ConvertBlocksToGraph("Push Day", "Description", originalBlocks)
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("ValidateGraph failed on converted graph: %v", err)
	}

	convertedBack := ConvertGraphToBlocks(graph)
	if len(convertedBack) != 3 {
		t.Fatalf("expected 3 blocks back, got %d", len(convertedBack))
	}

	if convertedBack[0].NodeTypeSlug != "section" || convertedBack[0].Data["title"] != "Day 1 - Push" {
		t.Errorf("unexpected section block: %+v", convertedBack[0])
	}
	if convertedBack[1].NodeTypeSlug != "exercise" || convertedBack[1].Data["exercise_name"] != "Bench Press" {
		t.Errorf("unexpected exercise block: %+v", convertedBack[1])
	}
	if convertedBack[2].NodeTypeSlug != "superset" || convertedBack[2].Data["exercise_a_name"] != "Incline DB Press" {
		t.Errorf("unexpected superset block: %+v", convertedBack[2])
	}
}

// TestConvertBlocksToGraph_MultiDayColumns tests that multiple days are converted into side-by-side vertical columns
func TestConvertBlocksToGraph_MultiDayColumns(t *testing.T) {
	blocks := []LegacyBlock{
		{ID: 1, NodeTypeSlug: "section", Position: 0, Data: map[string]any{"title": "Day 1 - Push", "kind": "day"}},
		{ID: 2, NodeTypeSlug: "exercise", Position: 1, Data: map[string]any{"exercise_name": "Bench Press", "sets": 3, "reps": "5"}},
		{ID: 3, NodeTypeSlug: "section", Position: 2, Data: map[string]any{"title": "Day 2 - Pull", "kind": "day"}},
		{ID: 4, NodeTypeSlug: "exercise", Position: 3, Data: map[string]any{"exercise_name": "Deadlift", "sets": 3, "reps": "5"}},
	}

	graph := ConvertBlocksToGraph("2-Day Split", "Desc", blocks)
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	var day1, day2, ex1, ex2 *Node
	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		switch n.ID {
		case "node_day_1":
			day1 = n
		case "node_day_2":
			day2 = n
		case "node_ex_2":
			ex1 = n
		case "node_ex_4":
			ex2 = n
		}
	}

	if day1 == nil || day2 == nil || ex1 == nil || ex2 == nil {
		t.Fatalf("missing expected nodes: day1=%v, day2=%v, ex1=%v, ex2=%v", day1, day2, ex1, ex2)
	}

	// Day 2 must be in a distinct column to the right of Day 1
	if day2.Position.X <= day1.Position.X {
		t.Errorf("expected day2 X (%f) > day1 X (%f)", day2.Position.X, day1.Position.X)
	}

	// Exercises must have ParentID set to their day container
	if ex1.ParentID != day1.ID {
		t.Errorf("expected ex1 ParentID=%s, got %s", day1.ID, ex1.ParentID)
	}
	if ex2.ParentID != day2.ID {
		t.Errorf("expected ex2 ParentID=%s, got %s", day2.ID, ex2.ParentID)
	}

	// Exercises must be positioned vertically inside their day column
	if ex1.Position.Y <= day1.Position.Y {
		t.Errorf("expected ex1 Y (%f) > day1 Y (%f)", ex1.Position.Y, day1.Position.Y)
	}
	if ex2.Position.Y <= day2.Position.Y {
		t.Errorf("expected ex2 Y (%f) > day2 Y (%f)", ex2.Position.Y, day2.Position.Y)
	}
}

func TestRecommendedHomeGymGraph_ValidationAndBranching(t *testing.T) {
	graph := RecommendedHomeGymGraph()

	// 1. Validation
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("RecommendedHomeGymGraph validation failed: %v", err)
	}

	// 2. Day 1 Resolution
	day1, err := ResolveDay(graph, nil, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay day_1 failed: %v", err)
	}
	if len(day1.Items) == 0 {
		t.Fatal("expected resolved items for Day 1")
	}

	// 3. Evaluation on hit reps (progression: +5kg on Deadlift)
	state := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Deadlift": {Load: 45.0},
		},
	}
	evalRes, err := EvaluateSession(graph, state, []WorkoutSessionLog{
		{
			ExerciseName:   "Deadlift",
			ActualLoad:     45.0,
			SetsCompleted:  3,
			SetsPrescribed: 3,
			Failed:         false,
		},
	})
	if err != nil {
		t.Fatalf("EvaluateSession failed: %v", err)
	}
	if evalRes.NextState.ExerciseStates["Deadlift"].Load != 50.0 {
		t.Errorf("expected Deadlift load 50.0, got %f", evalRes.NextState.ExerciseStates["Deadlift"].Load)
	}

	// 4. Evaluation on mixed superset outcome (Ring Push-Up passes +2.5kg while Deadlift fails and repeats 45.0kg)
	mixedState := &GraphState{
		CurrentDayID: "day_1",
		ExerciseStates: map[string]ExerciseState{
			"Ring Push-Up (Controlled Depth)": {Load: 10.0},
			"Deadlift":                        {Load: 45.0},
		},
	}
	failRes, err := EvaluateSession(graph, mixedState, []WorkoutSessionLog{
		{
			ExerciseName:   "Ring Push-Up (Controlled Depth)",
			ActualLoad:     10.0,
			SetsCompleted:  3,
			SetsPrescribed: 3,
			Failed:         false,
		},
		{
			ExerciseName:   "Deadlift",
			ActualLoad:     45.0,
			SetsCompleted:  2,
			SetsPrescribed: 3,
			Failed:         true,
		},
	})
	if err != nil {
		t.Fatalf("EvaluateSession on mixed superset outcome failed: %v", err)
	}
	if failRes.NextState.ExerciseStates["day_1::Ring Push-Up (Controlled Depth)"].Load != 12.5 {
		t.Errorf("expected Ring Push-Up load on day_1 to progress to 12.5, got %f", failRes.NextState.ExerciseStates["day_1::Ring Push-Up (Controlled Depth)"].Load)
	}
	if failRes.NextState.ExerciseStates["Deadlift"].Load != 45.0 {
		t.Errorf("expected Deadlift load to repeat at 45.0, got %f", failRes.NextState.ExerciseStates["Deadlift"].Load)
	}
	if _, mutated := failRes.NextState.ExerciseStates["Barbell Floor Press"]; mutated {
		t.Errorf("expected unlogged Barbell Floor Press not to be created/mutated in ExerciseStates, got %+v", failRes.NextState.ExerciseStates["Barbell Floor Press"])
	}
	if _, mutated := failRes.NextState.ExerciseStates["Lunges"]; mutated {
		t.Errorf("expected unlogged Lunges not to be created/mutated in ExerciseStates, got %+v", failRes.NextState.ExerciseStates["Lunges"])
	}

	// 5. Bidirectional conversion to blocks preserves all 35 blocks across all 3 days
	blocks := ConvertGraphToBlocks(graph)
	if len(blocks) < 35 {
		t.Fatalf("expected at least 35 blocks from ConvertGraphToBlocks, got %d", len(blocks))
	}

	// Verify d1_super_1 keeps A/B increments distinct and does not leak Deadlift 72kg cap onto Ring Push-Up
	for _, b := range blocks {
		if b.NodeTypeSlug == "superset" && b.Data["node_id"] == "d1_super_1" {
			if maxA, ok := ToFloat64(b.Data["max_load_a"]); ok && maxA > 0 {
				t.Errorf("expected Ring Push-Up max_load_a not to inherit Deadlift cap, got %f", maxA)
			}
			if maxB, ok := ToFloat64(b.Data["max_load_b"]); !ok || maxB != 72.0 {
				t.Errorf("expected Deadlift max_load_b=72.0, got %v", b.Data["max_load_b"])
			}
		}
	}

	// Count sections and exercises in Day 1
	var day1Blocks []LegacyBlock
	currentDay := 0
	for _, b := range blocks {
		if b.NodeTypeSlug == "section" {
			currentDay++
		}
		if currentDay == 1 {
			day1Blocks = append(day1Blocks, b)
		}
	}
	if len(day1Blocks) < 11 {
		t.Fatalf("expected at least 11 blocks in Day 1, got %d", len(day1Blocks))
	}
}

func TestConvertGraphToBlocks_SynthesizesProgressionFromDownstreamNodes(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Pure Exercise Nodes Test",
		Nodes: []Node{
			{ID: "start", Type: NodeStart},
			{ID: "d1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1", "name": "Day 1"}},
			{
				ID:       "ex_dl",
				Type:     NodeExerciseBlock,
				ParentID: "d1",
				Data: map[string]any{
					"exercise_name": "Deadlift",
					"sets":          3,
					"reps":          "3-5",
					"target_load":   50.0,
				},
			},
			{ID: "chk_dl", Type: NodeIfFailed, ParentID: "d1", Data: map[string]any{"exercise_name": "Deadlift"}},
			{ID: "adj_dl", Type: NodeAdjustWeight, ParentID: "d1", Data: map[string]any{"exercise_name": "Deadlift", "delta": 5.0, "equipment_cap": 72.0}},
			{
				ID:       "ex_core",
				Type:     NodeExerciseBlock,
				ParentID: "d1",
				Data: map[string]any{
					"exercise_name": "Plank",
					"sets":          3,
					"reps":          "60",
					"target_load":   0.0,
				},
			},
		},
		Edges: []Edge{
			{ID: "e0", Source: "start", Target: "d1"},
			{ID: "e1", Source: "d1", Target: "ex_dl"},
			{ID: "e2", Source: "ex_dl", Target: "chk_dl"},
			{ID: "e3", Source: "chk_dl", Target: "adj_dl", SourceHandle: "success"},
			{ID: "e4", Source: "adj_dl", Target: "ex_core"},
		},
	}

	blocks := ConvertGraphToBlocks(graph)
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks (section + 2 exercises), got %d", len(blocks))
	}

	dlBlock := blocks[1]
	if inc, ok := ToFloat64(dlBlock.Data["increment"]); !ok || inc != 5.0 {
		t.Errorf("expected Deadlift increment 5.0 synthesized from adjustWeight, got %v", dlBlock.Data["increment"])
	}
	if capVal, ok := ToFloat64(dlBlock.Data["max_load"]); !ok || capVal != 72.0 {
		t.Errorf("expected Deadlift max_load 72.0 synthesized from adjustWeight, got %v", dlBlock.Data["max_load"])
	}
	prog, ok := dlBlock.Data["progression"].(map[string]any)
	if !ok || prog["type"] != "double" {
		t.Errorf("expected synthesized double progression map, got %v", dlBlock.Data["progression"])
	}

	coreBlock := blocks[2]
	if _, hasProg := coreBlock.Data["progression"]; hasProg {
		t.Errorf("expected standalone exercise with no downstream adjustWeight not to synthesize hidden progression, got %v", coreBlock.Data["progression"])
	}
}

func TestConvertBlocksToGraph_GeneratesProgressionAndWaveNodes(t *testing.T) {
	blocks := []LegacyBlock{
		{
			ID:           1,
			NodeTypeSlug: "section",
			Position:     0,
			Data:         map[string]any{"kind": "day", "title": "Day 1 - Full Template Coverage"},
		},
		{
			ID:           2,
			NodeTypeSlug: "exercise",
			Position:     1,
			Data: map[string]any{
				"exercise_name": "Goblet Squat",
				"sets":          3,
				"reps":          "8-12",
				"load_value":    16.0,
				"progression": map[string]any{
					"type":      "double",
					"increment": 2.5,
				},
			},
		},
		{
			ID:           3,
			NodeTypeSlug: "exercise",
			Position:     2,
			Data: map[string]any{
				"exercise_name": "Barbell Squat",
				"sets":          5,
				"reps":          "3+",
				"load_value":    60.0,
				"progression": map[string]any{
					"rule":          "gzclp_hypertrophy_t1",
					"type":          "linear",
					"increment":     2.5,
					"fail_sequence": "5x3+ -> 6x2+",
				},
			},
		},
		{
			ID:           4,
			NodeTypeSlug: "exercise",
			Position:     3,
			Data: map[string]any{
				"exercise_name": "Lat Pulldown",
				"sets":          3,
				"reps":          "15+",
				"load_value":    40.0,
				"progression": map[string]any{
					"rule":           "gzclp_hypertrophy_t3",
					"type":           "linear",
					"increment":      2.5,
					"min_amrap_reps": 20,
				},
			},
		},
		{
			ID:           5,
			NodeTypeSlug: "superset",
			Position:     4,
			Data: map[string]any{
				"name":            "Superset: Pull-Up & Squat",
				"exercise_a_name": "Pull-Up",
				"exercise_a_slug": "pull_up",
				"exercise_b_name": "Squat",
				"exercise_b_slug": "barbell_squat",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_b":    40.0,
				"increment_b":     5.0,
			},
		},
		{
			ID:           6,
			NodeTypeSlug: "wave",
			Position:     5,
			Data: map[string]any{
				"exercise_name": "Overhead Press",
				"tm_increment":  2.5,
			},
		},
	}

	graph := ConvertBlocksToGraph("Full Coverage", "", blocks)
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("generated graph failed validation: %v", err)
	}

	typeCounts := make(map[string]int)
	hasAmrapCondition := false
	for _, n := range graph.Nodes {
		typeCounts[n.Type]++
		if n.Type == NodeIfCondition {
			left, _ := n.Data["left_operand"].(string)
			op, _ := n.Data["operator"].(string)
			right, ok := ToInt(n.Data["right_operand"])
			if left == "signal.amrap_reps" && op == ">=" && ok && right == 20 {
				hasAmrapCondition = true
			}
		}
	}

	if typeCounts[NodeIfFailed] < 4 {
		t.Errorf("expected at least 4 ifFailed nodes across double/t1/superset/wave, got %d", typeCounts[NodeIfFailed])
	}
	if typeCounts[NodeAdjustWeight] < 5 {
		t.Errorf("expected adjustWeight nodes for progression blocks, got %d", typeCounts[NodeAdjustWeight])
	}
	if typeCounts[NodeChangeStage] < 1 {
		t.Errorf("expected changeStage node for gzclp fail_sequence, got %d", typeCounts[NodeChangeStage])
	}
	if !hasAmrapCondition {
		t.Errorf("expected ifCondition node with signal.amrap_reps >= 20 for GZCLP T3 block")
	}
	if typeCounts[NodeWaveLoad] < 1 || typeCounts[NodeAdjustTM] < 1 {
		t.Errorf("expected waveLoad and adjustTM nodes for wave block, got waveLoad=%d adjustTM=%d", typeCounts[NodeWaveLoad], typeCounts[NodeAdjustTM])
	}
	if typeCounts[NodeMerge] < 5 {
		t.Errorf("expected merge nodes closing progression branches, got %d", typeCounts[NodeMerge])
	}

	roundTrip := ConvertGraphToBlocks(graph)
	if len(roundTrip) < len(blocks) {
		t.Fatalf("expected round-trip blocks >= %d, got %d", len(blocks), len(roundTrip))
	}

	foundSupersetSlugs := false
	for _, b := range roundTrip {
		if b.NodeTypeSlug == "superset" && b.Data["exercise_a_slug"] == "pull_up" && b.Data["exercise_b_slug"] == "barbell_squat" {
			foundSupersetSlugs = true
		}
	}
	if !foundSupersetSlugs {
		t.Errorf("expected exercise_a_slug and exercise_b_slug to survive ConvertBlocksToGraph -> ConvertGraphToBlocks round-trip")
	}
}

func TestEvaluateAndResolve_IsolatesSameExerciseAcrossDifferentDays(t *testing.T) {
	graph := &WorkflowGraph{
		Version: "2.0",
		Name:    "Multi-Day Shared Exercise Split",
		Nodes: []Node{
			{ID: "start", Type: NodeStart},
			{ID: "day_1", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_1", "name": "Day 1 - Heavy"}},
			{ID: "d1_sq", Type: NodeExercise, ParentID: "day_1", Data: map[string]any{"exercise_name": "Barbell Squat", "target_load": 100.0, "sets": 3, "reps": "5"}},
			{ID: "d1_adj", Type: NodeAdjustWeight, ParentID: "day_1", Data: map[string]any{"exercise_name": "Barbell Squat", "delta": 2.5}},
			{ID: "day_3", Type: NodeDayBlock, Data: map[string]any{"day_id": "day_3", "name": "Day 3 - Volume"}},
			{ID: "d3_sq", Type: NodeExercise, ParentID: "day_3", Data: map[string]any{"exercise_name": "Barbell Squat", "target_load": 60.0, "sets": 3, "reps": "10"}},
			{ID: "d3_adj", Type: NodeAdjustWeight, ParentID: "day_3", Data: map[string]any{"exercise_name": "Barbell Squat", "delta": 2.5}},
		},
		Edges: []Edge{
			{ID: "e1", Source: "day_1", Target: "d1_sq"},
			{ID: "e2", Source: "d1_sq", Target: "d1_adj"},
			{ID: "e3", Source: "day_3", Target: "d3_sq"},
			{ID: "e4", Source: "d3_sq", Target: "d3_adj"},
		},
	}

	// Simulate legacy state that already had an unscoped "Barbell Squat" = 65kg from Day 3.
	// Day 1 must NOT inherit Day 3's 65kg — it must resolve its own 100kg!
	state := &GraphState{
		CurrentDayID: "day_3",
		ExerciseStates: map[string]ExerciseState{
			"Barbell Squat": {Load: 65.0},
		},
	}

	resolvedDay1Initial, err := ResolveDay(graph, state, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay(day_1) failed: %v", err)
	}
	if resolvedDay1Initial.Items[0].TargetLoad != 100.0 {
		t.Fatalf("expected Day 1 Barbell Squat to resolve 100.0 kg (not Day 3 legacy 65.0), got %.1f", resolvedDay1Initial.Items[0].TargetLoad)
	}

	// Complete Day 3 at 60kg -> progresses day_3::Barbell Squat to 62.5kg
	evalD3, err := EvaluateSession(graph, state, []WorkoutSessionLog{
		{ExerciseName: "Barbell Squat", ActualLoad: 60.0, SetsCompleted: 3, SetsPrescribed: 3, Failed: false},
	})
	if err != nil {
		t.Fatalf("EvaluateSession(day_3) failed: %v", err)
	}

	// Complete Day 1 at 100kg -> progresses day_1::Barbell Squat to 102.5kg without touching Day 3
	evalD3.NextState.CurrentDayID = "day_1"
	evalD1, err := EvaluateSession(graph, evalD3.NextState, []WorkoutSessionLog{
		{ExerciseName: "Barbell Squat", ActualLoad: 100.0, SetsCompleted: 3, SetsPrescribed: 3, Failed: false},
	})
	if err != nil {
		t.Fatalf("EvaluateSession(day_1) failed: %v", err)
	}

	resD1, err := ResolveDay(graph, evalD1.NextState, "day_1")
	if err != nil {
		t.Fatalf("ResolveDay(day_1 after eval) failed: %v", err)
	}
	resD3, err := ResolveDay(graph, evalD1.NextState, "day_3")
	if err != nil {
		t.Fatalf("ResolveDay(day_3 after eval) failed: %v", err)
	}

	if resD1.Items[0].TargetLoad != 102.5 {
		t.Fatalf("expected Day 1 Barbell Squat = 102.5 kg, got %.1f", resD1.Items[0].TargetLoad)
	}
	if resD3.Items[0].TargetLoad != 62.5 {
		t.Fatalf("expected Day 3 Barbell Squat = 62.5 kg, got %.1f", resD3.Items[0].TargetLoad)
	}
}

func TestGzclpHomeGymGraph_ValidationResolutionAndDayIsolation(t *testing.T) {
	graph := GzclpHomeGymGraph()
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("GzclpHomeGymGraph validation failed: %v", err)
	}

	expectedDays := []struct {
		dayID string
		ex0   string
		ex1   string
		ex2   string
		ex3   string
	}{
		{"day_1", "Barbell Squat", "Dips", "Inverted Row (Rings)", "Lunges"},
		{"day_2", "Overhead Press (OHP)", "Romanian Deadlift (RDL)", "Chin-Up (Supinated Grip)", "Lateral Raise"},
		{"day_3", "Barbell Floor Press", "Barbell Squat", "Inverted Row (Rings)", "Ring Push-Up"},
		{"day_4", "Deadlift", "Overhead Press (OHP)", "Pull-Up (Pronated Grip)", "Ab Wheel Rollout"},
	}

	for _, exp := range expectedDays {
		res, err := ResolveDay(graph, nil, exp.dayID)
		if err != nil {
			t.Fatalf("ResolveDay(%s) failed: %v", exp.dayID, err)
		}
		if len(res.Items) != 7 {
			t.Fatalf("%s expected 7 items (4 exercises + 3 inter-exercise rests), got %d", exp.dayID, len(res.Items))
		}
		if res.Items[0].ExerciseName != exp.ex0 || res.Items[0].RestSeconds != 120 || res.Items[0].TargetReps != "5+" {
			t.Fatalf("%s T1 mismatch: %+v", exp.dayID, res.Items[0])
		}
		if res.Items[1].Type != "rest" || res.Items[1].RestSeconds != 120 {
			t.Fatalf("%s rest after T1 mismatch: %+v", exp.dayID, res.Items[1])
		}
		if res.Items[2].ExerciseName != exp.ex1 || res.Items[2].RestSeconds != 90 || res.Items[2].TargetReps != "8-10" {
			t.Fatalf("%s T2 mismatch: %+v", exp.dayID, res.Items[2])
		}
		if res.Items[3].Type != "rest" || res.Items[3].RestSeconds != 90 {
			t.Fatalf("%s rest after T2 mismatch: %+v", exp.dayID, res.Items[3])
		}
		if res.Items[4].ExerciseName != exp.ex2 || res.Items[4].RestSeconds != 60 || res.Items[4].TargetReps != "12+" {
			t.Fatalf("%s T3a mismatch: %+v", exp.dayID, res.Items[4])
		}
		if res.Items[5].Type != "rest" || res.Items[5].RestSeconds != 60 {
			t.Fatalf("%s rest after T3a mismatch: %+v", exp.dayID, res.Items[5])
		}
		if res.Items[6].ExerciseName != exp.ex3 || res.Items[6].RestSeconds != 60 || res.Items[6].TargetReps != "12+" {
			t.Fatalf("%s T3b mismatch: %+v", exp.dayID, res.Items[6])
		}
	}

	// Verify Day 1 Squat progression does not overwrite Day 3 Squat
	evalD1, err := EvaluateSession(graph, &GraphState{CurrentDayID: "day_1"}, []WorkoutSessionLog{
		{ExerciseName: "Barbell Squat", ActualLoad: 40.0, SetsCompleted: 3, SetsPrescribed: 3, Failed: false},
	})
	if err != nil {
		t.Fatalf("EvaluateSession(day_1) failed: %v", err)
	}
	resD1, _ := ResolveDay(graph, evalD1.NextState, "day_1")
	resD3, _ := ResolveDay(graph, evalD1.NextState, "day_3")
	if resD1.Items[0].TargetLoad != 42.5 {
		t.Fatalf("expected Day 1 Squat progressed to 42.5 kg, got %.1f", resD1.Items[0].TargetLoad)
	}
	if resD3.Items[2].TargetLoad != 30.0 {
		t.Fatalf("expected Day 3 T2 Squat to stay isolated at 30.0 kg, got %.1f", resD3.Items[2].TargetLoad)
	}
}

func TestGentleKneeFriendlyPTBRGraph_ValidationAndResolution(t *testing.T) {
	graph := GentleKneeFriendlyPTBRGraph()
	if err := ValidateGraph(graph); err != nil {
		t.Fatalf("GentleKneeFriendlyPTBRGraph validation failed: %v", err)
	}

	dayA, err := ResolveDay(graph, nil, "day_a")
	if err != nil {
		t.Fatalf("ResolveDay(day_a) failed: %v", err)
	}
	if len(dayA.Items) != 7 {
		t.Fatalf("day_a expected 7 items (4 exercises + 3 rests), got %d", len(dayA.Items))
	}
	if dayA.Items[0].ExerciseSlug != "push_up" || dayA.Items[1].Type != "rest" || dayA.Items[1].RestSeconds != 90 {
		t.Fatalf("day_a first pair unexpected: %+v / %+v", dayA.Items[0], dayA.Items[1])
	}
	if dayA.Items[2].ExerciseSlug != "dead_bug" || dayA.Items[4].ExerciseSlug != "reverse_hyperextension" || dayA.Items[6].ExerciseSlug != "russian_twist" {
		t.Fatalf("day_a exercise slugs unexpected: %+v", dayA.Items)
	}

	dayB, err := ResolveDay(graph, nil, "day_b")
	if err != nil {
		t.Fatalf("ResolveDay(day_b) failed: %v", err)
	}
	if len(dayB.Items) != 7 {
		t.Fatalf("day_b expected 7 items (4 exercises + 3 rests), got %d", len(dayB.Items))
	}
	if dayB.Items[0].ExerciseSlug != "bodyweight_squat" || dayB.Items[1].Type != "rest" || dayB.Items[1].RestSeconds != 90 {
		t.Fatalf("day_b first pair unexpected: %+v / %+v", dayB.Items[0], dayB.Items[1])
	}
	if dayB.Items[2].ExerciseSlug != "lying_leg_raise" || dayB.Items[4].Type != "exercise_timed" || dayB.Items[4].ExerciseSlug != "hollow_body_hold" || dayB.Items[4].Duration != 15 {
		t.Fatalf("day_b middle items unexpected: %+v", dayB.Items)
	}
	if dayB.Items[6].Type != "exercise_timed" || dayB.Items[6].ExerciseSlug != "plank" || dayB.Items[6].Duration != 20 {
		t.Fatalf("day_b timed plank unexpected: %+v", dayB.Items[6])
	}
}

func TestResolveAllDays_MultiDayGraph(t *testing.T) {
	graph := GzclpHomeGymGraph()
	days, err := ResolveAllDays(graph, nil, "")
	if err != nil {
		t.Fatalf("ResolveAllDays failed: %v", err)
	}
	if len(days) != 4 {
		t.Fatalf("expected 4 resolved days, got %d", len(days))
	}
	if days[0].DayID != "day_1" || days[3].DayID != "day_4" {
		t.Fatalf("unexpected day order: first=%s last=%s", days[0].DayID, days[3].DayID)
	}

	single, err := ResolveAllDays(graph, nil, "day_2")
	if err != nil {
		t.Fatalf("ResolveAllDays(day_2) failed: %v", err)
	}
	if len(single) != 1 || single[0].DayID != "day_2" {
		t.Fatalf("expected only day_2, got %+v", single)
	}
}
