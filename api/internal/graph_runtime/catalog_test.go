package graph_runtime

import "testing"

func TestResolveExerciseSlugAndGraphParity(t *testing.T) {
	cases := map[string]string{
		"Pull-Up (Pronated Grip)":         "pull_up",
		"Pull-Up Progression":             "pull_up",
		"Bodyweight Squat":                "bodyweight_squat",
		"Barbell Bench Press (BBB 5x10)":  "barbell_bench_press",
		"Kneeling Cable Crunch":           "cable_crunch",
		"Incline Treadmill Walk (Zone 2)": "treadmill_walk",
	}
	for name, want := range cases {
		if got := ResolveExerciseSlug(name); got != want {
			t.Errorf("ResolveExerciseSlug(%q) = %q, want %q", name, got, want)
		}
	}

	for _, graph := range []*WorkflowGraph{RecommendedHomeGymGraph(), GzclpHomeGymGraph(), GentleKneeFriendlyPTBRGraph()} {
		for _, node := range graph.Nodes {
			switch node.Type {
			case NodeExerciseBlock, NodeExercise, NodeExerciseTimed:
				if ToString(node.Data["exercise_slug"]) == "" {
					t.Errorf("graph %q node %s (%s) missing exercise_slug for %q", graph.Name, node.ID, node.Type, ToString(node.Data["exercise_name"]))
				}
			case NodeSuperset:
				if ToString(node.Data["exercise_a_slug"]) == "" || ToString(node.Data["exercise_b_slug"]) == "" {
					t.Errorf("graph %q superset node %s missing exercise_a_slug or exercise_b_slug", graph.Name, node.ID)
				}
			}
		}
	}

	converted := ConvertBlocksToGraph("Test", "", []LegacyBlock{
		{ID: 1, NodeTypeSlug: "exercise", Position: 0, Data: map[string]any{"exercise_name": "Pull-Up Progression", "sets": 3, "reps": "8"}},
		{ID: 2, NodeTypeSlug: "exercise_timed", Position: 1, Data: map[string]any{"exercise_name": "Plank", "duration": 45}},
	})
	var sawPullUp, sawPlank bool
	for _, n := range converted.Nodes {
		if n.Type == NodeExerciseBlock && ToString(n.Data["exercise_slug"]) == "pull_up" {
			sawPullUp = true
		}
		if n.Type == NodeExerciseTimed && ToString(n.Data["exercise_slug"]) == "plank" {
			sawPlank = true
		}
	}
	if !sawPullUp || !sawPlank {
		t.Fatalf("expected converted graph to retain exercise_slugs (pull_up=%v, plank=%v)", sawPullUp, sawPlank)
	}

	resolved, err := ResolveDay(RecommendedHomeGymGraph(), nil, "day_a")
	if err != nil {
		t.Fatalf("ResolveDay failed: %v", err)
	}
	if len(resolved.Items) == 0 {
		t.Fatalf("expected resolved items for day_a")
	}
	var foundSingleSlug, foundSupersetSlugs bool
	for _, item := range resolved.Items {
		if item.Type == "exercise" && item.ExerciseSlug != "" {
			foundSingleSlug = true
		}
		if item.Type == "superset" && item.ExerciseASlug != "" && item.ExerciseBSlug != "" {
			foundSupersetSlugs = true
		}
	}
	if !foundSingleSlug && !foundSupersetSlugs {
		t.Fatalf("expected resolved items to expose exercise slugs")
	}
}
