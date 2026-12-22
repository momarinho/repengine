package db

import (
	"encoding/json"
	"testing"
)

func TestOfficialTemplateSeeds_AreValidAgainstNodeTypeSchemas(t *testing.T) {
	schemas := make(map[string]map[string]any)
	for _, nt := range nodeTypeSeedData() {
		var s map[string]any
		if err := json.Unmarshal([]byte(nt.schema), &s); err != nil {
			t.Fatalf("failed to unmarshal schema for %q: %v", nt.slug, err)
		}
		schemas[nt.slug] = s
	}

	seeds := officialTemplateSeeds()
	if len(seeds) == 0 {
		t.Fatal("expected official template seeds")
	}

	var foundHomeGym bool
	var foundGzclpHomeGym bool
	var foundGentlePTBR bool
	for _, tpl := range seeds {
		if tpl.Name != "The Recommended Routine (Home Gym Barbell + Rings)" &&
			tpl.Name != "GZCLP Home Gym (4-Day 3x5+ / 3x12+)" &&
			tpl.Name != "Rotina Leve Sem Equipamento (Joelho Sensível)" {
			continue
		}
		if tpl.Name == "The Recommended Routine (Home Gym Barbell + Rings)" {
			foundHomeGym = true
			if tpl.Category != "hybrid" {
				t.Fatalf("expected category 'hybrid', got %q", tpl.Category)
			}
		}
		if tpl.Name == "GZCLP Home Gym (4-Day 3x5+ / 3x12+)" {
			foundGzclpHomeGym = true
			if tpl.Category != "hybrid" {
				t.Fatalf("expected category 'hybrid', got %q", tpl.Category)
			}
		}
		if tpl.Name == "Rotina Leve Sem Equipamento (Joelho Sensível)" {
			foundGentlePTBR = true
			if tpl.Category != "calisthenics" {
				t.Fatalf("expected category 'calisthenics', got %q", tpl.Category)
			}
		}
		if !tpl.IsOfficial {
			t.Fatal("expected IsOfficial=true")
		}

		for i, blk := range tpl.Blocks {
			schema, ok := schemas[blk.NodeTypeSlug]
			if !ok {
				t.Fatalf("template %q block %d references unknown node_type_slug %q", tpl.Name, i, blk.NodeTypeSlug)
			}
			for key := range blk.Data {
				if _, exists := schema[key]; !exists {
					t.Fatalf("template %q block %d (%s) uses unknown field %q", tpl.Name, i, blk.NodeTypeSlug, key)
				}
			}
		}
	}

	if !foundHomeGym {
		t.Fatal("expected 'The Recommended Routine (Home Gym Barbell + Rings)' in officialTemplateSeeds")
	}
	if !foundGzclpHomeGym {
		t.Fatal("expected 'GZCLP Home Gym (4-Day 3x5+ / 3x12+)' in officialTemplateSeeds")
	}
	if !foundGentlePTBR {
		t.Fatal("expected 'Rotina Leve Sem Equipamento (Joelho Sensível)' in officialTemplateSeeds")
	}
}
