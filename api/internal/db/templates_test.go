package db

import (
	"testing"

	"github.com/momarinho/rep_engine/internal/graph_runtime"
)

func TestOfficialTemplateSeedsHaveValidExerciseSlugs(t *testing.T) {
	seeds := officialTemplateSeeds()
	if len(seeds) < 5 {
		t.Fatalf("expected at least 5 official templates, got %d", len(seeds))
	}

	for _, seed := range seeds {
		for idx, block := range seed.Blocks {
			switch block.NodeTypeSlug {
			case "exercise", "linear_progression", "wave", "exercise_timed":
				name := graph_runtime.ToString(block.Data["exercise_name"])
				if slug := graph_runtime.ResolveExerciseSlug(name); slug == "" {
					t.Errorf("template %q block %d (%s) exercise_name %q has no catalog slug", seed.Name, idx, block.NodeTypeSlug, name)
				}
			case "superset":
				exA := graph_runtime.ToString(block.Data["exercise_a_name"])
				exB := graph_runtime.ToString(block.Data["exercise_b_name"])
				if slugA := graph_runtime.ResolveExerciseSlug(exA); slugA == "" {
					t.Errorf("template %q block %d superset exercise_a_name %q has no catalog slug", seed.Name, idx, exA)
				}
				if slugB := graph_runtime.ResolveExerciseSlug(exB); slugB == "" {
					t.Errorf("template %q block %d superset exercise_b_name %q has no catalog slug", seed.Name, idx, exB)
				}
			}
		}
	}
}
