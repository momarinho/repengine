package workflows

import (
	"context"
	"testing"
)

func TestNodeTypesAcceptLoadAliases(t *testing.T) {
	schemas := map[string]map[string]any{
		"exercise": {
			"exercise_name": "", "exercise_slug": nil, "sets": 3.0, "reps": "", "rest_seconds": 90.0, "notes": "",
			"load_value": nil, "load_unit": "kg", "progression": nil, "load": nil, "target_load": nil,
			"max_load": nil, "on_max_load": nil,
		},
		"linear_progression": {
			"exercise_name": "", "exercise_slug": nil, "sets": 3.0, "reps": "5+", "start_load": nil, "load_unit": "kg",
			"increment": 2.5, "progression_rule": "add_each_session", "rest_seconds": 180.0, "fail_sequence": "",
			"reset_percent": 0.85, "rounding_precision": 2.5, "notes": "", "deload_weeks": nil, "deload_percent": nil,
			"progression": nil, "load": nil, "load_value": nil, "target_load": nil, "max_load": nil, "on_max_load": nil,
			"min_amrap_reps": nil,
		},
		"superset": {
			"exercise_a_name": "", "exercise_b_name": "", "exercise_a_slug": nil, "exercise_b_slug": nil, "sets": 3.0, "reps_a": "5-8", "reps_b": "5-8",
			"progression_type_a": "none", "progression_type_b": "none", "start_load_a": nil, "start_load_b": nil,
			"increment_a": 2.5, "increment_b": 2.5, "load_unit_a": "kg", "load_unit_b": "kg",
			"min_reps_a": 5.0, "max_reps_a": 8.0, "min_reps_b": 5.0, "max_reps_b": 8.0,
			"progression_rule_a": "add_each_session", "progression_rule_b": "add_each_session",
			"rest_seconds": 120.0, "notes": "",
			"load_value_a": nil, "load_value_b": nil, "load_a": nil, "load_b": nil,
			"target_load_a": nil, "target_load_b": nil,
			"max_load_a": nil, "on_max_load_a": nil, "max_load_b": nil, "on_max_load_b": nil,
			"max_load": nil, "on_max_load": nil,
		},
	}

	repo := &fakeRepo{
		getNodeTypeSchemaFunc: func(ctx context.Context, slug string) (map[string]any, error) {
			return schemas[slug], nil
		},
	}
	svc := NewService(repo)

	supersetBlock := WorkflowBlock{
		NodeTypeSlug: "superset",
		Data: map[string]any{
			"exercise_a_name": "Pull-Up",
			"exercise_b_name": "Deadlift",
			"exercise_a_slug": "pull_up",
			"exercise_b_slug": "barbell_deadlift",
			"sets":            3.0,
			"reps_a":          "5-8",
			"reps_b":          "3-5",
			"start_load_b":    72.0,
			"load_value_b":    72.0,
			"load_unit_b":     "kg",
			"max_load_b":      72.0,
			"on_max_load_b":   "expand_reps",
		},
	}
	if err := svc.validateBlock(context.Background(), supersetBlock); err != nil {
		t.Fatalf("superset block failed validation with load_value_b: %v", err)
	}

	exerciseBlock := WorkflowBlock{
		NodeTypeSlug: "exercise",
		Data: map[string]any{
			"exercise_name": "Ab Wheel",
			"exercise_slug": "barbell_floor_press",
			"sets":          3.0,
			"reps":          "8-12",
			"load_value":    0.0,
			"target_load":   0.0,
			"load_unit":     "kg",
			"max_load":      72.0,
			"on_max_load":   "expand_reps",
		},
	}
	if err := svc.validateBlock(context.Background(), exerciseBlock); err != nil {
		t.Fatalf("exercise block failed validation with exercise_slug/target_load: %v", err)
	}

	lpBlock := WorkflowBlock{
		NodeTypeSlug: "linear_progression",
		Data: map[string]any{
			"exercise_name":  "Overhead Press",
			"exercise_slug":  "barbell_overhead_press",
			"sets":           3.0,
			"reps":           "5+",
			"start_load":     40.0,
			"load_unit":      "kg",
			"min_amrap_reps": 5.0,
		},
	}
	if err := svc.validateBlock(context.Background(), lpBlock); err != nil {
		t.Fatalf("linear_progression block failed validation with exercise_slug/min_amrap_reps: %v", err)
	}
}
