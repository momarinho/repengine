package graph_runtime

import (
	"fmt"
)

// RecommendedHomeGymGraph returns the complete graph v2 representation for
// "The Recommended Routine (Home Gym Barbell + Rings)".
// It incorporates explicit equipment caps (72kg barbell limit), conditional branching
// (ifCondition), hit/miss rep progression (ifFailed), weight adjustments (adjustWeight),
// and branch merges (merge).
func RecommendedHomeGymGraph() *WorkflowGraph {
	g := &WorkflowGraph{
		Version:     "2.0",
		Name:        "The Recommended Routine (Home Gym Barbell + Rings)",
		Description: "3-day full-body home-gym routine (barbell up to 72kg + rings + dip belt) with conditional autoregulation, progression branching and 72kg barbell cap handling.",
		Variables: map[string]any{
			"barbell_cap": 72.0,
		},
		Nodes: make([]Node, 0),
		Edges: make([]Edge, 0),
	}

	edgeCount := 1
	addEdge := func(src, tgt, srcHandle string) {
		g.Edges = append(g.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCount),
			Source:       src,
			Target:       tgt,
			SourceHandle: srcHandle,
			TargetHandle: "input",
		})
		edgeCount++
	}

	addProgressionChain := func(prefix, dayNodeID, checkName, mergeName, exName string, delta, mainX, y float64) (firstID, lastID string) {
		chkID := prefix + "_check_failed"
		succID := prefix + "_adj_success"
		failID := prefix + "_adj_failed"
		mergeID := prefix + "_merge"
		g.Nodes = append(g.Nodes,
			Node{
				ID:       chkID,
				Type:     NodeIfFailed,
				ParentID: dayNodeID,
				Position: Position{X: mainX, Y: y},
				Data: map[string]any{
					"name":          checkName,
					"exercise_name": exName,
				},
			},
			Node{
				ID:       succID,
				Type:     NodeAdjustWeight,
				ParentID: dayNodeID,
				Position: Position{X: mainX, Y: y + 116},
				Data: map[string]any{
					"exercise_name": exName,
					"delta":         delta,
				},
			},
			Node{
				ID:       failID,
				Type:     NodeAdjustWeight,
				ParentID: dayNodeID,
				Position: Position{X: mainX + 360, Y: y + 116},
				Data: map[string]any{
					"exercise_name": exName,
					"delta":         0.0,
					"notes":         "Repeat load",
				},
			},
			Node{
				ID:       mergeID,
				Type:     NodeMerge,
				ParentID: dayNodeID,
				Position: Position{X: mainX, Y: y + 242},
				Data: map[string]any{
					"name": mergeName,
				},
			},
		)
		addEdge(chkID, succID, "success")
		addEdge(chkID, failID, "failed")
		addEdge(succID, mergeID, "output")
		addEdge(failID, mergeID, "output")
		return chkID, mergeID
	}

	// 1. Start Node
	g.Nodes = append(g.Nodes, Node{
		ID:   "start",
		Type: NodeStart,
		Position: Position{
			X: 170,
			Y: 35,
		},
		Data: map[string]any{
			"equipment_caps": map[string]any{
				"barbell": 72.0,
			},
		},
	})

	// ==========================================
	// DAY 1 - Full Body (Deadlift, Lunges & Floor Press)
	// ==========================================
	g.Nodes = append(g.Nodes, Node{
		ID:       "node_day_1",
		Type:     NodeDayBlock,
		Position: Position{X: 80, Y: 140},
		Data: map[string]any{
			"day_id":            "day_1",
			"name":              "Day 1 - Full Body (Deadlift, Lunges & Floor Press)",
			"subtitle":          "Ring Push-Up & Deadlift, Pull-Up & Lunges, Inverted Row & Floor Press + Core Triplet",
			"width":             740.0,
			"height":            1900.0,
			"estimated_minutes": 65,
		},
	})
	addEdge("start", "node_day_1", "output")

	g.Nodes = append(g.Nodes,
		Node{
			ID:       "d1_warmup",
			Type:     NodeExerciseTimed,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 225},
			Data: map[string]any{
				"exercise_name": "Dynamic Warm-up & Joint Mobility",
				"duration":     300,
				"notes":        "Joint mobility, wrist prep, shoulder dislocates, and light dynamic movement.",
			},
		},
		Node{
			ID:       "d1_super_1",
			Type:     NodeSuperset,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 366},
			Data: map[string]any{
				"name":             "Superset: Ring Push-Up & Deadlift",
				"exercise_a_name":  "Ring Push-Up (Controlled Depth)",
				"exercise_b_name":  "Deadlift",
				"sets":             3,
				"reps_a":           "5-8",
				"reps_b":           "3-5",
				"min_reps_a":       5,
				"max_reps_a":       8,
				"min_reps_b":       3,
				"max_reps_b":       5,
				"start_load_a":     0.0,
				"start_load_b":     45.0,
				"load_unit_a":      "kg",
				"load_unit_b":      "kg",
				"increment_a":      2.5,
				"increment_b":      5.0,
				"max_load_a":       0.0,
				"max_load_b":       72.0,
				"equipment_cap_b":  72.0,
				"rest_seconds":     90,
				"notes":            "Pair 1: Ring push-ups (stop descent at chest level) paired with heavy Deadlift (3x3-5). At the 72kg plate limit, switch to Paused DL or rep-expansion.",
			},
		},
		// Deadlift 72kg plate limit check
		Node{
			ID:       "d1_dl_cap_check",
			Type:     NodeIfCondition,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 532},
			Data: map[string]any{
				"name":          "Deadlift >= 72kg?",
				"left_operand":  "Deadlift.load",
				"operator":      ">=",
				"right_operand": 72.0,
			},
		},
		// True branch: milestone for barbell plate cap reached
		Node{
			ID:       "d1_dl_cap_milestone",
			Type:     NodeMilestone,
			ParentID: "node_day_1",
			Position: Position{X: 470, Y: 653},
			Data: map[string]any{
				"title":       "Deadlift 72kg Barbell Cap Reached!",
				"description": "Plate limit reached. Autoregulate with 5-8 rep expansion or paused deadlifts.",
			},
		},
		// False branch: check if reps completed
		Node{
			ID:       "d1_dl_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 653},
			Data: map[string]any{
				"name":          "Hit 3x3-5 Deadlift Reps?",
				"exercise_name": "Deadlift",
			},
		},
		// Success branch: +5kg
		Node{
			ID:       "d1_dl_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 769},
			Data: map[string]any{
				"exercise_name": "Deadlift",
				"delta":         5.0,
				"equipment_cap": 72.0,
			},
		},
		// Failed branch: repeat load
		Node{
			ID:       "d1_dl_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 470, Y: 769},
			Data: map[string]any{
				"exercise_name": "Deadlift",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load next session",
			},
		},
		// Convergence node
		Node{
			ID:       "d1_dl_merge",
			Type:     NodeMerge,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 895},
			Data: map[string]any{
				"name": "Deadlift Progression Done",
			},
		},
		Node{
			ID:       "d1_rest_1",
			Type:     NodeRest,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1021},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d1_super_2",
			Type:     NodeSuperset,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1109},
			Data: map[string]any{
				"name":            "Superset: Pull-Up & Lunges",
				"exercise_a_name": "Pull-Up (Pronated Grip)",
				"exercise_b_name": "Lunges",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    0.0,
				"start_load_b":    30.0,
				"load_unit_a":     "kg",
				"load_unit_b":     "kg",
				"increment_a":     2.5,
				"increment_b":     5.0,
				"max_load_b":      72.0,
				"rest_seconds":    90,
				"notes":           "Pair 2: Pronated pull-ups paired with lunges (5-8 reps per leg). Double progression (3x5-8).",
			},
		},
		Node{
			ID:       "d1_lunges_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1275},
			Data: map[string]any{
				"name":          "Hit Lunges 3x5-8?",
				"exercise_name": "Lunges",
			},
		},
		Node{
			ID:       "d1_lunges_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1391},
			Data: map[string]any{
				"exercise_name": "Lunges",
				"delta":         5.0,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d1_lunges_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 470, Y: 1391},
			Data: map[string]any{
				"exercise_name": "Lunges",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d1_lunges_merge",
			Type:     NodeMerge,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1517},
			Data: map[string]any{
				"name": "Lunges Done",
			},
		},
		Node{
			ID:       "d1_rest_2",
			Type:     NodeRest,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1643},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d1_super_3",
			Type:     NodeSuperset,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1363},
			Data: map[string]any{
				"name":            "Superset: Inverted Row & Floor Press",
				"exercise_a_name": "Inverted Row (Rings)",
				"exercise_b_name": "Barbell Floor Press",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    0.0,
				"start_load_b":    35.0,
				"increment_a":     2.5,
				"increment_b":     2.5,
				"max_load_b":      72.0,
				"rest_seconds":    90,
				"notes":           "Pair 3: Inverted rows paired with Barbell Floor Press (45 deg elbow tuck, 1-2s floor pause).",
			},
		},
		Node{
			ID:       "d1_fp_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1529},
			Data: map[string]any{
				"name":          "Hit Floor Press 3x5-8?",
				"exercise_name": "Barbell Floor Press",
			},
		},
		Node{
			ID:       "d1_fp_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1645},
			Data: map[string]any{
				"exercise_name": "Barbell Floor Press",
				"delta":         2.5,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d1_fp_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_1",
			Position: Position{X: 470, Y: 1645},
			Data: map[string]any{
				"exercise_name": "Barbell Floor Press",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d1_fp_merge",
			Type:     NodeMerge,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1771},
			Data: map[string]any{
				"name": "Floor Press Done",
			},
		},
		Node{
			ID:       "d1_rest_3",
			Type:     NodeRest,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1897},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d1_core_1",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 1985},
			Data: map[string]any{
				"exercise_name": "Ab Wheel Rollout / RKC Plank",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d1_core_2",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 2146},
			Data: map[string]any{
				"exercise_name": "Banded Pallof Press",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d1_core_3",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 2307},
			Data: map[string]any{
				"exercise_name": "Reverse Hyperextension / Arch Body Hold",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d1_end",
			Type:     NodeDayEnd,
			ParentID: "node_day_1",
			Position: Position{X: 110, Y: 2468},
			Data: map[string]any{
				"label":       "Day 1 Complete",
				"advance_day": true,
			},
		},
	)

	// Day 1 Edges
	d1RpuIn, d1RpuOut := addProgressionChain("d1_rpu", "node_day_1", "Hit Ring Push-Up 3x5-8?", "Ring Push-Up Done", "Ring Push-Up (Controlled Depth)", 2.5, 110, 500)
	d1PuIn, d1PuOut := addProgressionChain("d1_pu", "node_day_1", "Hit Pull-Up 3x5-8?", "Pull-Up Done", "Pull-Up (Pronated Grip)", 2.5, 110, 1240)
	d1RowIn, d1RowOut := addProgressionChain("d1_row", "node_day_1", "Hit Inverted Row 3x5-8?", "Inverted Row Done", "Inverted Row (Rings)", 2.5, 110, 1495)

	addEdge("node_day_1", "d1_warmup", "output")
	addEdge("d1_warmup", "d1_super_1", "output")
	addEdge("d1_super_1", d1RpuIn, "output")
	addEdge(d1RpuOut, "d1_dl_cap_check", "output")

	// Branching from cap check
	addEdge("d1_dl_cap_check", "d1_dl_cap_milestone", "true")
	addEdge("d1_dl_cap_check", "d1_dl_check_failed", "false")
	addEdge("d1_dl_cap_milestone", "d1_dl_merge", "output")

	// Branching from hit/fail
	addEdge("d1_dl_check_failed", "d1_dl_adj_success", "success")
	addEdge("d1_dl_check_failed", "d1_dl_adj_failed", "failed")
	addEdge("d1_dl_adj_success", "d1_dl_merge", "output")
	addEdge("d1_dl_adj_failed", "d1_dl_merge", "output")

	addEdge("d1_dl_merge", "d1_rest_1", "output")
	addEdge("d1_rest_1", "d1_super_2", "output")
	addEdge("d1_super_2", d1PuIn, "output")
	addEdge(d1PuOut, "d1_lunges_check_failed", "output")

	addEdge("d1_lunges_check_failed", "d1_lunges_adj_success", "success")
	addEdge("d1_lunges_check_failed", "d1_lunges_adj_failed", "failed")
	addEdge("d1_lunges_adj_success", "d1_lunges_merge", "output")
	addEdge("d1_lunges_adj_failed", "d1_lunges_merge", "output")

	addEdge("d1_lunges_merge", "d1_rest_2", "output")
	addEdge("d1_rest_2", "d1_super_3", "output")
	addEdge("d1_super_3", d1RowIn, "output")
	addEdge(d1RowOut, "d1_fp_check_failed", "output")

	addEdge("d1_fp_check_failed", "d1_fp_adj_success", "success")
	addEdge("d1_fp_check_failed", "d1_fp_adj_failed", "failed")
	addEdge("d1_fp_adj_success", "d1_fp_merge", "output")
	addEdge("d1_fp_adj_failed", "d1_fp_merge", "output")

	addEdge("d1_fp_merge", "d1_rest_3", "output")
	addEdge("d1_rest_3", "d1_core_1", "output")
	addEdge("d1_core_1", "d1_core_2", "output")
	addEdge("d1_core_2", "d1_core_3", "output")
	addEdge("d1_core_3", "d1_end", "output")

	// ==========================================
	// DAY 2 - Full Body (Squat, OHP & Hip Thrust)
	// ==========================================
	g.Nodes = append(g.Nodes, Node{
		ID:       "node_day_2",
		Type:     NodeDayBlock,
		Position: Position{X: 900, Y: 140},
		Data: map[string]any{
			"day_id":            "day_2",
			"name":              "Day 2 - Full Body (Squat, OHP & Hip Thrust)",
			"subtitle":          "Chin-Up & Squat, OHP, Hip Thrust, Barbell Row & Ring Push-Up + Core Triplet",
			"width":             740.0,
			"height":            2100.0,
			"estimated_minutes": 65,
		},
	})
	addEdge("d1_end", "node_day_2", "output")

	g.Nodes = append(g.Nodes,
		Node{
			ID:       "d2_warmup",
			Type:     NodeExerciseTimed,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 225},
			Data: map[string]any{
				"exercise_name": "Dynamic Warm-up & Joint Mobility",
				"duration":     300,
			},
		},
		Node{
			ID:       "d2_super_1",
			Type:     NodeSuperset,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 366},
			Data: map[string]any{
				"name":            "Superset: Chin-Up & Squat",
				"exercise_a_name": "Chin-Up (Supinated Grip)",
				"exercise_b_name": "Squat",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    0.0,
				"start_load_b":    30.0,
				"increment_b":     5.0,
				"max_load_b":      72.0,
				"rest_seconds":    90,
			},
		},
		Node{
			ID:       "d2_sq_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 532},
			Data: map[string]any{
				"name":          "Hit Squat 3x5-8 Reps?",
				"exercise_name": "Squat",
			},
		},
		Node{
			ID:       "d2_sq_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 648},
			Data: map[string]any{
				"exercise_name": "Squat",
				"delta":         5.0,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d2_sq_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 1290, Y: 648},
			Data: map[string]any{
				"exercise_name": "Squat",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d2_sq_merge",
			Type:     NodeMerge,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 774},
			Data: map[string]any{
				"name": "Squat Done",
			},
		},
		Node{
			ID:       "d2_rest_1",
			Type:     NodeRest,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 900},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d2_ex_ohp",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 988},
			Data: map[string]any{
				"exercise_name": "Overhead Press (OHP)",
				"sets":          3,
				"reps":          "5-8",
				"target_load":   30.0,
				"increment":     2.5,
				"max_load":      72.0,
				"rest_seconds":  90,
			},
		},
		Node{
			ID:       "d2_ohp_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1149},
			Data: map[string]any{
				"name":          "Hit OHP 3x5-8 Reps?",
				"exercise_name": "Overhead Press (OHP)",
			},
		},
		Node{
			ID:       "d2_ohp_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1265},
			Data: map[string]any{
				"exercise_name": "Overhead Press (OHP)",
				"delta":         2.5,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d2_ohp_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 1290, Y: 1265},
			Data: map[string]any{
				"exercise_name": "Overhead Press (OHP)",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d2_ohp_merge",
			Type:     NodeMerge,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1391},
			Data: map[string]any{
				"name": "OHP Done",
			},
		},
		Node{
			ID:       "d2_rest_2",
			Type:     NodeRest,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1517},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d2_ex_hip_thrust",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1605},
			Data: map[string]any{
				"exercise_name": "Barbell Hip Thrust / Glute Bridge",
				"sets":          3,
				"reps":          "8-12",
				"target_load":   40.0,
				"increment":     5.0,
				"max_load":      72.0,
				"rest_seconds":  90,
			},
		},
		Node{
			ID:       "d2_ht_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1766},
			Data: map[string]any{
				"name":          "Hit Hip Thrust Reps?",
				"exercise_name": "Barbell Hip Thrust / Glute Bridge",
			},
		},
		Node{
			ID:       "d2_ht_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 1882},
			Data: map[string]any{
				"exercise_name": "Barbell Hip Thrust / Glute Bridge",
				"delta":         5.0,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d2_ht_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 1290, Y: 1882},
			Data: map[string]any{
				"exercise_name": "Barbell Hip Thrust / Glute Bridge",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d2_ht_merge",
			Type:     NodeMerge,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2008},
			Data: map[string]any{
				"name": "Hip Thrust Done",
			},
		},
		Node{
			ID:       "d2_rest_3",
			Type:     NodeRest,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2134},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d2_super_3",
			Type:     NodeSuperset,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2222},
			Data: map[string]any{
				"name":            "Superset: Barbell Row & Push-Up",
				"exercise_a_name": "Barbell Bent-Over Row",
				"exercise_b_name": "Ring Push-Up (Controlled Depth)",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    30.0,
				"increment_a":     2.5,
				"max_load_a":      72.0,
				"rest_seconds":    90,
			},
		},
		Node{
			ID:       "d2_row_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2388},
			Data: map[string]any{
				"name":          "Hit Barbell Row 3x5-8?",
				"exercise_name": "Barbell Bent-Over Row",
			},
		},
		Node{
			ID:       "d2_row_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2504},
			Data: map[string]any{
				"exercise_name": "Barbell Bent-Over Row",
				"delta":         2.5,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d2_row_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_2",
			Position: Position{X: 1290, Y: 2504},
			Data: map[string]any{
				"exercise_name": "Barbell Bent-Over Row",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d2_row_merge",
			Type:     NodeMerge,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2630},
			Data: map[string]any{
				"name": "Barbell Row Done",
			},
		},
		Node{
			ID:       "d2_rest_4",
			Type:     NodeRest,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2756},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d2_core_1",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2476},
			Data: map[string]any{
				"exercise_name": "Ab Wheel Rollout / RKC Plank",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d2_core_2",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2637},
			Data: map[string]any{
				"exercise_name": "Banded Pallof Press",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d2_core_3",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2798},
			Data: map[string]any{
				"exercise_name": "Reverse Hyperextension / Arch Body Hold",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d2_end",
			Type:     NodeDayEnd,
			ParentID: "node_day_2",
			Position: Position{X: 930, Y: 2959},
			Data: map[string]any{
				"label":       "Day 2 Complete",
				"advance_day": true,
			},
		},
	)

	// Day 2 Edges
	d2CuIn, d2CuOut := addProgressionChain("d2_cu", "node_day_2", "Hit Chin-Up 3x5-8?", "Chin-Up Done", "Chin-Up (Supinated Grip)", 2.5, 930, 500)
	d2RpuIn, d2RpuOut := addProgressionChain("d2_rpu", "node_day_2", "Hit Ring Push-Up 3x5-8?", "Ring Push-Up Done", "Ring Push-Up (Controlled Depth)", 2.5, 930, 2750)

	addEdge("node_day_2", "d2_warmup", "output")
	addEdge("d2_warmup", "d2_super_1", "output")
	addEdge("d2_super_1", d2CuIn, "output")
	addEdge(d2CuOut, "d2_sq_check_failed", "output")

	addEdge("d2_sq_check_failed", "d2_sq_adj_success", "success")
	addEdge("d2_sq_check_failed", "d2_sq_adj_failed", "failed")
	addEdge("d2_sq_adj_success", "d2_sq_merge", "output")
	addEdge("d2_sq_adj_failed", "d2_sq_merge", "output")

	addEdge("d2_sq_merge", "d2_rest_1", "output")
	addEdge("d2_rest_1", "d2_ex_ohp", "output")
	addEdge("d2_ex_ohp", "d2_ohp_check_failed", "output")

	addEdge("d2_ohp_check_failed", "d2_ohp_adj_success", "success")
	addEdge("d2_ohp_check_failed", "d2_ohp_adj_failed", "failed")
	addEdge("d2_ohp_adj_success", "d2_ohp_merge", "output")
	addEdge("d2_ohp_adj_failed", "d2_ohp_merge", "output")

	addEdge("d2_ohp_merge", "d2_rest_2", "output")
	addEdge("d2_rest_2", "d2_ex_hip_thrust", "output")
	addEdge("d2_ex_hip_thrust", "d2_ht_check_failed", "output")

	addEdge("d2_ht_check_failed", "d2_ht_adj_success", "success")
	addEdge("d2_ht_check_failed", "d2_ht_adj_failed", "failed")
	addEdge("d2_ht_adj_success", "d2_ht_merge", "output")
	addEdge("d2_ht_adj_failed", "d2_ht_merge", "output")

	addEdge("d2_ht_merge", "d2_rest_3", "output")
	addEdge("d2_rest_3", "d2_super_3", "output")
	addEdge("d2_super_3", "d2_row_check_failed", "output")

	addEdge("d2_row_check_failed", "d2_row_adj_success", "success")
	addEdge("d2_row_check_failed", "d2_row_adj_failed", "failed")
	addEdge("d2_row_adj_success", "d2_row_merge", "output")
	addEdge("d2_row_adj_failed", "d2_row_merge", "output")

	addEdge("d2_row_merge", d2RpuIn, "output")
	addEdge(d2RpuOut, "d2_rest_4", "output")
	addEdge("d2_rest_4", "d2_core_1", "output")
	addEdge("d2_core_1", "d2_core_2", "output")
	addEdge("d2_core_2", "d2_core_3", "output")
	addEdge("d2_core_3", "d2_end", "output")

	// ==========================================
	// DAY 3 - Full Body (Squat, RDL & Floor Press)
	// ==========================================
	g.Nodes = append(g.Nodes, Node{
		ID:       "node_day_3",
		Type:     NodeDayBlock,
		Position: Position{X: 1720, Y: 140},
		Data: map[string]any{
			"day_id":            "day_3",
			"name":              "Day 3 - Full Body (Squat, RDL & Floor Press)",
			"subtitle":          "Pull-Up & Squat, Ring Push-Up & RDL, Inverted Row & Floor Press + Core Triplet",
			"width":             740.0,
			"height":            1800.0,
			"estimated_minutes": 65,
		},
	})
	addEdge("d2_end", "node_day_3", "output")

	g.Nodes = append(g.Nodes,
		Node{
			ID:       "d3_warmup",
			Type:     NodeExerciseTimed,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 225},
			Data: map[string]any{
				"exercise_name": "Dynamic Warm-up & Joint Mobility",
				"duration":     300,
			},
		},
		Node{
			ID:       "d3_super_1",
			Type:     NodeSuperset,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 366},
			Data: map[string]any{
				"name":            "Superset: Pull-Up & Squat",
				"exercise_a_name": "Pull-Up (Pronated Grip)",
				"exercise_b_name": "Squat",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    0.0,
				"start_load_b":    30.0,
				"increment_b":     5.0,
				"max_load_b":      72.0,
				"rest_seconds":    90,
			},
		},
		Node{
			ID:       "d3_sq_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 532},
			Data: map[string]any{
				"name":          "Hit Squat 3x5-8 Reps?",
				"exercise_name": "Squat",
			},
		},
		Node{
			ID:       "d3_sq_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 648},
			Data: map[string]any{
				"exercise_name": "Squat",
				"delta":         5.0,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d3_sq_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 2110, Y: 648},
			Data: map[string]any{
				"exercise_name": "Squat",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d3_sq_merge",
			Type:     NodeMerge,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 774},
			Data: map[string]any{
				"name": "Squat Done",
			},
		},
		Node{
			ID:       "d3_rest_1",
			Type:     NodeRest,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 900},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d3_super_2",
			Type:     NodeSuperset,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 620},
			Data: map[string]any{
				"name":            "Superset: Ring Push-Up & RDL",
				"exercise_a_name": "Ring Push-Up (Controlled Depth)",
				"exercise_b_name": "Romanian Deadlift (RDL)",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "6-8",
				"start_load_a":    0.0,
				"start_load_b":    30.0,
				"increment_b":     2.5,
				"max_load_b":      72.0,
				"rest_seconds":    90,
			},
		},
		Node{
			ID:       "d3_rdl_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 786},
			Data: map[string]any{
				"name":          "Hit RDL 3x6-8 Reps?",
				"exercise_name": "Romanian Deadlift (RDL)",
			},
		},
		Node{
			ID:       "d3_rdl_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 902},
			Data: map[string]any{
				"exercise_name": "Romanian Deadlift (RDL)",
				"delta":         2.5,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d3_rdl_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 2110, Y: 902},
			Data: map[string]any{
				"exercise_name": "Romanian Deadlift (RDL)",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d3_rdl_merge",
			Type:     NodeMerge,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1028},
			Data: map[string]any{
				"name": "RDL Done",
			},
		},
		Node{
			ID:       "d3_rest_2",
			Type:     NodeRest,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1154},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d3_super_3",
			Type:     NodeSuperset,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1242},
			Data: map[string]any{
				"name":            "Superset: Inverted Row & Floor Press",
				"exercise_a_name": "Inverted Row (Rings)",
				"exercise_b_name": "Barbell Floor Press",
				"sets":            3,
				"reps_a":          "5-8",
				"reps_b":          "5-8",
				"start_load_a":    0.0,
				"start_load_b":    35.0,
				"increment_b":     2.5,
				"max_load_b":      72.0,
				"rest_seconds":    90,
			},
		},
		Node{
			ID:       "d3_fp_check_failed",
			Type:     NodeIfFailed,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1408},
			Data: map[string]any{
				"name":          "Hit Floor Press 3x5-8?",
				"exercise_name": "Barbell Floor Press",
			},
		},
		Node{
			ID:       "d3_fp_adj_success",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1524},
			Data: map[string]any{
				"exercise_name": "Barbell Floor Press",
				"delta":         2.5,
				"equipment_cap": 72.0,
			},
		},
		Node{
			ID:       "d3_fp_adj_failed",
			Type:     NodeAdjustWeight,
			ParentID: "node_day_3",
			Position: Position{X: 2110, Y: 1524},
			Data: map[string]any{
				"exercise_name": "Barbell Floor Press",
				"delta":         0.0,
				"equipment_cap": 72.0,
				"notes":         "Repeat load",
			},
		},
		Node{
			ID:       "d3_fp_merge",
			Type:     NodeMerge,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1650},
			Data: map[string]any{
				"name": "Floor Press Done",
			},
		},
		Node{
			ID:       "d3_rest_3",
			Type:     NodeRest,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1776},
			Data: map[string]any{
				"duration_seconds": 90,
				"rest_seconds":     90,
			},
		},
		Node{
			ID:       "d3_core_1",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1496},
			Data: map[string]any{
				"exercise_name": "Ab Wheel Rollout / RKC Plank",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d3_core_2",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1657},
			Data: map[string]any{
				"exercise_name": "Banded Pallof Press",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d3_core_3",
			Type:     NodeExerciseBlock,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1818},
			Data: map[string]any{
				"exercise_name": "Reverse Hyperextension / Arch Body Hold",
				"sets":          3,
				"reps":          "8-12",
				"rest_seconds":  60,
			},
		},
		Node{
			ID:       "d3_end",
			Type:     NodeDayEnd,
			ParentID: "node_day_3",
			Position: Position{X: 1750, Y: 1979},
			Data: map[string]any{
				"label":       "Day 3 Complete",
				"advance_day": true,
			},
		},
	)

	// Day 3 Edges
	d3PuIn, d3PuOut := addProgressionChain("d3_pu", "node_day_3", "Hit Pull-Up 3x5-8?", "Pull-Up Done", "Pull-Up (Pronated Grip)", 2.5, 1750, 500)
	d3RpuIn, d3RpuOut := addProgressionChain("d3_rpu", "node_day_3", "Hit Ring Push-Up 3x5-8?", "Ring Push-Up Done", "Ring Push-Up (Controlled Depth)", 2.5, 1750, 950)
	d3RowIn, d3RowOut := addProgressionChain("d3_row", "node_day_3", "Hit Inverted Row 3x5-8?", "Inverted Row Done", "Inverted Row (Rings)", 2.5, 1750, 1400)

	addEdge("node_day_3", "d3_warmup", "output")
	addEdge("d3_warmup", "d3_super_1", "output")
	addEdge("d3_super_1", d3PuIn, "output")
	addEdge(d3PuOut, "d3_sq_check_failed", "output")

	addEdge("d3_sq_check_failed", "d3_sq_adj_success", "success")
	addEdge("d3_sq_check_failed", "d3_sq_adj_failed", "failed")
	addEdge("d3_sq_adj_success", "d3_sq_merge", "output")
	addEdge("d3_sq_adj_failed", "d3_sq_merge", "output")

	addEdge("d3_sq_merge", "d3_rest_1", "output")
	addEdge("d3_rest_1", "d3_super_2", "output")
	addEdge("d3_super_2", d3RpuIn, "output")
	addEdge(d3RpuOut, "d3_rdl_check_failed", "output")

	addEdge("d3_rdl_check_failed", "d3_rdl_adj_success", "success")
	addEdge("d3_rdl_check_failed", "d3_rdl_adj_failed", "failed")
	addEdge("d3_rdl_adj_success", "d3_rdl_merge", "output")
	addEdge("d3_rdl_adj_failed", "d3_rdl_merge", "output")

	addEdge("d3_rdl_merge", "d3_rest_2", "output")
	addEdge("d3_rest_2", "d3_super_3", "output")
	addEdge("d3_super_3", d3RowIn, "output")
	addEdge(d3RowOut, "d3_fp_check_failed", "output")

	addEdge("d3_fp_check_failed", "d3_fp_adj_success", "success")
	addEdge("d3_fp_check_failed", "d3_fp_adj_failed", "failed")
	addEdge("d3_fp_adj_success", "d3_fp_merge", "output")
	addEdge("d3_fp_adj_failed", "d3_fp_merge", "output")

	addEdge("d3_fp_merge", "d3_rest_3", "output")
	addEdge("d3_rest_3", "d3_core_1", "output")
	addEdge("d3_core_1", "d3_core_2", "output")
	addEdge("d3_core_2", "d3_core_3", "output")
	addEdge("d3_core_3", "d3_end", "output")

	for i := range g.Nodes {
		ApplyExerciseSlugsToMap(g.Nodes[i].Data, g.Nodes[i].Type)
	}

	return g
}

type gzclpExerciseSpec struct {
	Key         string
	Name        string
	Tier        string // "T1", "T2", "T3"
	Sets        int
	Reps        string
	MinReps     int
	MaxReps     int
	Load        float64
	Increment   float64
	Cap         float64
	RestSeconds int
	Notes       string
}

type gzclpDaySpec struct {
	DayID     string
	Name      string
	Subtitle  string
	X         float64
	Exercises []gzclpExerciseSpec
}

// GzclpHomeGymGraph returns the 4-day GZCLP Home Gym routine:
// T1: 3x5+ (120s rest), T2: 3x8-10 (90s rest), T3: 3x12+ (60s rest) + complementary T3,
// with 72kg barbell cap handling and day-isolated progression.
func GzclpHomeGymGraph() *WorkflowGraph {
	g := &WorkflowGraph{
		Version:     "2.0",
		Name:        "GZCLP Home Gym (4-Day 3x5+ / 3x12+)",
		Description: "4-day GZCLP adapted for home gym (72kg barbell cap + rings/bands): T1 3x5+ (2min rest), T2 3x8-10 (90s rest) with Dips & RDL, T3 3x12+ + complementary T3 per day.",
		Variables: map[string]any{
			"barbell_cap": 72.0,
		},
		Nodes: make([]Node, 0),
		Edges: make([]Edge, 0),
	}

	edgeCount := 1
	addEdge := func(src, tgt, srcHandle string) {
		g.Edges = append(g.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCount),
			Source:       src,
			Target:       tgt,
			SourceHandle: srcHandle,
			TargetHandle: "input",
		})
		edgeCount++
	}

	g.Nodes = append(g.Nodes, Node{
		ID:       "start",
		Type:     NodeStart,
		Position: Position{X: 1600, Y: 35},
		Data: map[string]any{
			"equipment_caps": map[string]any{
				"barbell": 72.0,
			},
		},
	})

	days := []gzclpDaySpec{
		{
			DayID:    "day_1",
			Name:     "Day 1 - Squat T1 & Dips T2",
			Subtitle: "Barbell Squat (3x5+), Dips (3x8-10), Inverted Row & Lunges (3x12+)",
			X:        80,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Barbell Squat", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ (last set AMRAP). 2min rest. At 72kg cap, expand reps or add pause."},
				{Key: "t2", Name: "Dips", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 90, Notes: "T2: 3x8-10 controlled depth. 90s rest. Add belt weight once hitting 3x10."},
				{Key: "t3a", Name: "Inverted Row (Rings)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ (last set AMRAP). Lower ring angle or elevate feet as it gets easy."},
				{Key: "t3b", Name: "Lunges", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 72.0, RestSeconds: 60, Notes: "T3 Leg Complement: 3x12+ per leg. 60s rest."},
			},
		},
		{
			DayID:    "day_2",
			Name:     "Day 2 - OHP T1 & RDL T2",
			Subtitle: "Overhead Press (3x5+), RDL (3x8-10), Chin-Up & Lateral Raise (3x12+)",
			X:        920,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Overhead Press (OHP)", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 30.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ strict standing OHP. 2min rest."},
				{Key: "t2", Name: "Romanian Deadlift (RDL)", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 controlled eccentric hinge. 90s rest."},
				{Key: "t3a", Name: "Chin-Up (Supinated Grip)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ (band-assisted or bodyweight/weighted). 60s rest."},
				{Key: "t3b", Name: "Lateral Raise", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Shoulder Complement: 3x12+ with band or light plates. 60s rest."},
			},
		},
		{
			DayID:    "day_3",
			Name:     "Day 3 - Floor Press T1 & Squat T2",
			Subtitle: "Barbell Floor Press (3x5+), Barbell Squat (3x8-10), Inverted Row & Ring Push-Up (3x12+)",
			X:        1760,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Barbell Floor Press", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 40.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ with 1s controlled pause on floor. 2min rest."},
				{Key: "t2", Name: "Barbell Squat", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 30.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 volume squats (independent progression from Day 1). 90s rest."},
				{Key: "t3a", Name: "Inverted Row (Rings)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ full scapular retraction. 60s rest."},
				{Key: "t3b", Name: "Ring Push-Up", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Chest/Triceps Complement: 3x12+ squeezing rings at top. 60s rest."},
			},
		},
		{
			DayID:    "day_4",
			Name:     "Day 4 - Deadlift T1 & OHP T2",
			Subtitle: "Deadlift (3x5+), OHP (3x8-10), Pull-Up & Ab Wheel Rollout (3x12+)",
			X:        2600,
			Exercises: []gzclpExerciseSpec{
				{Key: "t1", Name: "Deadlift", Tier: "T1", Sets: 3, Reps: "5+", MinReps: 5, MaxReps: 8, Load: 50.0, Increment: 2.5, Cap: 72.0, RestSeconds: 120, Notes: "T1: 3x5+ conventional deadlift. 2min rest. At 72kg cap, expand reps or use paused reps."},
				{Key: "t2", Name: "Overhead Press (OHP)", Tier: "T2", Sets: 3, Reps: "8-10", MinReps: 8, MaxReps: 10, Load: 20.0, Increment: 2.5, Cap: 72.0, RestSeconds: 90, Notes: "T2: 3x8-10 volume OHP (independent progression from Day 2). 90s rest."},
				{Key: "t3a", Name: "Pull-Up (Pronated Grip)", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Main: 3x12+ pronated pull-ups (band-assisted or weighted). 60s rest."},
				{Key: "t3b", Name: "Ab Wheel Rollout", Tier: "T3", Sets: 3, Reps: "12+", MinReps: 12, MaxReps: 18, Load: 0.0, Increment: 2.5, Cap: 0.0, RestSeconds: 60, Notes: "T3 Core Complement: 3x12+ controlled anti-extension rollouts. 60s rest."},
			},
		},
	}

	for _, day := range days {
		dayNodeID := "node_" + day.DayID
		g.Nodes = append(g.Nodes, Node{
			ID:       dayNodeID,
			Type:     NodeDayBlock,
			Position: Position{X: day.X, Y: 140},
			Data: map[string]any{
				"day_id":            day.DayID,
				"name":              day.Name,
				"subtitle":          day.Subtitle,
				"width":             740.0,
				"height":            2250.0,
				"estimated_minutes": 60,
			},
		})
		addEdge("start", dayNodeID, "output")

		prevNodeID := dayNodeID
		y := 240.0
		for i, ex := range day.Exercises {
			prefix := day.DayID + "_" + ex.Key
			exID := prefix + "_ex"
			chkID := prefix + "_check_failed"
			succID := prefix + "_adj_success"
			failID := prefix + "_adj_failed"
			mergeID := prefix + "_merge"

			exData := map[string]any{
				"exercise_name": ex.Name,
				"sets":          ex.Sets,
				"reps":          ex.Reps,
				"min_reps":      ex.MinReps,
				"max_reps":      ex.MaxReps,
				"target_load":   ex.Load,
				"load_unit":     "kg",
				"rest_seconds":  ex.RestSeconds,
				"notes":         ex.Notes,
			}
			if ex.Cap > 0 {
				exData["equipment_cap"] = ex.Cap
				exData["max_load"] = ex.Cap
			}

			succData := map[string]any{
				"exercise_name": ex.Name,
				"delta":         ex.Increment,
			}
			failData := map[string]any{
				"exercise_name": ex.Name,
				"delta":         0.0,
				"notes":         "Repeat load next session",
			}
			if ex.Cap > 0 {
				succData["equipment_cap"] = ex.Cap
				failData["equipment_cap"] = ex.Cap
			}

			g.Nodes = append(g.Nodes,
				Node{
					ID:       exID,
					Type:     NodeExercise,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data:     exData,
				},
				Node{
					ID:       chkID,
					Type:     NodeIfFailed,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 140},
					Data: map[string]any{
						"name":          fmt.Sprintf("Hit %s (%s)?", ex.Tier, ex.Reps),
						"exercise_name": ex.Name,
					},
				},
				Node{
					ID:       succID,
					Type:     NodeAdjustWeight,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 256},
					Data:     succData,
				},
				Node{
					ID:       failID,
					Type:     NodeAdjustWeight,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 390, Y: y + 256},
					Data:     failData,
				},
				Node{
					ID:       mergeID,
					Type:     NodeMerge,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 372},
					Data: map[string]any{
						"name": fmt.Sprintf("Next after %s", ex.Name),
					},
				},
			)

			addEdge(prevNodeID, exID, "output")
			addEdge(exID, chkID, "output")
			addEdge(chkID, succID, "success")
			addEdge(chkID, failID, "failed")
			addEdge(succID, mergeID, "output")
			addEdge(failID, mergeID, "output")

			if i < len(day.Exercises)-1 {
				restID := prefix + "_rest"
				g.Nodes = append(g.Nodes, Node{
					ID:       restID,
					Type:     NodeRest,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 472},
					Data: map[string]any{
						"duration":         ex.RestSeconds,
						"duration_seconds": ex.RestSeconds,
						"rest_seconds":     ex.RestSeconds,
					},
				})
				addEdge(mergeID, restID, "output")
				prevNodeID = restID
				y += 580.0
			} else {
				prevNodeID = mergeID
				y += 500.0
			}
		}

		endID := day.DayID + "_end"
		g.Nodes = append(g.Nodes, Node{
			ID:       endID,
			Type:     NodeDayEnd,
			ParentID: dayNodeID,
			Position: Position{X: day.X + 30, Y: y},
			Data: map[string]any{
				"name": day.Name + " Complete",
			},
		})
		addEdge(prevNodeID, endID, "output")
	}

	for i := range g.Nodes {
		ApplyExerciseSlugsToMap(g.Nodes[i].Data, g.Nodes[i].Type)
	}

	return g
}

type gentleExerciseSpec struct {
	Key         string
	Name        string
	Slug        string
	Sets        int
	Reps        string
	MinReps     int
	MaxReps     int
	Duration    int // > 0 for timed exercises
	RestSeconds int
	Notes       string
}

type gentleDaySpec struct {
	DayID     string
	Name      string
	Subtitle  string
	X         float64
	Exercises []gentleExerciseSpec
}

// GentleKneeFriendlyPTBRGraph returns a 2-day alternating, zero-equipment,
// knee-friendly light exercise routine in PT-BR with bundled RepDB demo slugs
// and explicit inter-exercise NodeRest nodes.
func GentleKneeFriendlyPTBRGraph() *WorkflowGraph {
	g := &WorkflowGraph{
		Version:     "2.0",
		Name:        "Rotina Leve Sem Equipamento (Joelho Sensível)",
		Description: "Rotina leve em PT-BR, sem equipamentos e pensada para poupar os joelhos. Alterna Dia A e Dia B (3x/semana, ~25-30 min), com imagens de demonstração em todos os exercícios e pausas claras.",
		Nodes:       make([]Node, 0),
		Edges:       make([]Edge, 0),
	}

	edgeCount := 1
	addEdge := func(src, tgt, srcHandle string) {
		g.Edges = append(g.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCount),
			Source:       src,
			Target:       tgt,
			SourceHandle: srcHandle,
			TargetHandle: "input",
		})
		edgeCount++
	}

	g.Nodes = append(g.Nodes, Node{
		ID:       "start",
		Type:     NodeStart,
		Position: Position{X: 520, Y: 35},
		Data:     map[string]any{},
	})

	days := []gentleDaySpec{
		{
			DayID:    "day_a",
			Name:     "Dia A - Leve (Superior, Core e Panturrilha)",
			Subtitle: "Sem equipamento e sem impacto nos joelhos. Comece com 2-3 min de caminhada leve e rotação suave dos ombros.",
			X:        80,
			Exercises: []gentleExerciseSpec{
				{
					Key:         "pushup",
					Name:        "Flexão de Braços (Inclinada / Parede)",
					Slug:        "push_up",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 90,
					Notes:       "Apoie as mãos na parede ou em uma bancada/mesa firme (evite apoiar os joelhos no chão). Desça devagar e empurre com controle.",
				},
				{
					Key:         "seated_calf",
					Name:        "Elevação de Panturrilha Sentada",
					Slug:        "seated_calf_raise",
					Sets:        3,
					Reps:        "12-15",
					MinReps:     12,
					MaxReps:     15,
					RestSeconds: 60,
					Notes:       "Sentada em uma cadeira firme, eleve os calcanhares devagar e segure 1 segundo no alto. Zero carga nos joelhos.",
				},
				{
					Key:         "dead_bug",
					Name:        "Inseto Morto (Dead Bug)",
					Slug:        "dead_bug",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 60,
					Notes:       "Deitada de costas em um colchonete/tapete, mantenha a lombar apoiada e estenda um braço e a perna oposta devagar, só até onde for confortável.",
				},
				{
					Key:         "superman",
					Name:        "Superman (Extensão Lombar)",
					Slug:        "reverse_hyperextension",
					Sets:        2,
					Reps:        "10",
					MinReps:     8,
					MaxReps:     12,
					RestSeconds: 60,
					Notes:       "Deitada de bruços, eleve suavemente o peito e/ou as pernas sem forçar o pescoço. Excelente para postura, zero impacto no joelho.",
				},
			},
		},
		{
			DayID:    "day_b",
			Name:     "Dia B - Leve (Pernas sem Dor, Equilíbrio e Postura)",
			Subtitle: "Movimentos lentos e controlados. Se sentir qualquer dor no joelho, reduza a amplitude ou pare o exercício.",
			X:        920,
			Exercises: []gentleExerciseSpec{
				{
					Key:         "chair_squat",
					Name:        "Agachamento até a Cadeira (Amplitude Curta)",
					Slug:        "bodyweight_squat",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 90,
					Notes:       "Use uma cadeira firme atrás de você. Desça devagar apenas até encostar (ou menos, se houver desconforto) e levante empurrando o chão com os calcanhares.",
				},
				{
					Key:         "standing_calf",
					Name:        "Elevação de Panturrilha em Pé",
					Slug:        "standing_calf_raise",
					Sets:        3,
					Reps:        "12-15",
					MinReps:     12,
					MaxReps:     15,
					RestSeconds: 60,
					Notes:       "Apoie as mãos de leve na parede ou no encosto da cadeira para equilíbrio. Suba nas pontas dos pés e desça lentamente.",
				},
				{
					Key:         "leg_raise",
					Name:        "Elevação de Pernas Deitada",
					Slug:        "lying_leg_raise",
					Sets:        2,
					Reps:        "8-10",
					MinReps:     8,
					MaxReps:     10,
					RestSeconds: 60,
					Notes:       "Deitada de costas, suba as pernas devagar (pode dobrar levemente os joelhos se achar mais leve). Pare antes da lombar desencostar do chão.",
				},
				{
					Key:         "plank",
					Name:        "Prancha Leve (Inclinada ou no Chão)",
					Slug:        "plank",
					Sets:        2,
					Duration:    20,
					RestSeconds: 60,
					Notes:       "Para ficar mais leve e poupar joelhos/ombros, apoie os antebraços ou mãos em uma mesa/sofá firme mantendo o corpo reto. Segure por 20s respirando normalmente.",
				},
			},
		},
	}

	for _, day := range days {
		dayNodeID := "node_" + day.DayID
		g.Nodes = append(g.Nodes, Node{
			ID:       dayNodeID,
			Type:     NodeDayBlock,
			Position: Position{X: day.X, Y: 140},
			Data: map[string]any{
				"day_id":            day.DayID,
				"name":              day.Name,
				"subtitle":          day.Subtitle,
				"width":             740.0,
				"height":            1280.0,
				"estimated_minutes": 25,
			},
		})
		addEdge("start", dayNodeID, "output")

		prevNodeID := dayNodeID
		y := 240.0
		for i, ex := range day.Exercises {
			exID := day.DayID + "_" + ex.Key
			var node Node
			if ex.Duration > 0 {
				node = Node{
					ID:       exID,
					Type:     NodeExerciseTimed,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data: map[string]any{
						"exercise_name": ex.Name,
						"exercise_slug": ex.Slug,
						"sets":          ex.Sets,
						"duration":      ex.Duration,
						"rest_seconds":  ex.RestSeconds,
						"notes":         ex.Notes,
					},
				}
			} else {
				node = Node{
					ID:       exID,
					Type:     NodeExercise,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y},
					Data: map[string]any{
						"exercise_name": ex.Name,
						"exercise_slug": ex.Slug,
						"sets":          ex.Sets,
						"reps":          ex.Reps,
						"min_reps":      ex.MinReps,
						"max_reps":      ex.MaxReps,
						"target_load":   0.0,
						"load_unit":     "kg",
						"rest_seconds":  ex.RestSeconds,
						"notes":         ex.Notes,
					},
				}
			}

			g.Nodes = append(g.Nodes, node)
			addEdge(prevNodeID, exID, "output")

			if i < len(day.Exercises)-1 {
				restID := exID + "_rest"
				g.Nodes = append(g.Nodes, Node{
					ID:       restID,
					Type:     NodeRest,
					ParentID: dayNodeID,
					Position: Position{X: day.X + 30, Y: y + 145},
					Data: map[string]any{
						"duration":         ex.RestSeconds,
						"duration_seconds": ex.RestSeconds,
						"rest_seconds":     ex.RestSeconds,
					},
				})
				addEdge(exID, restID, "output")
				prevNodeID = restID
				y += 260.0
			} else {
				prevNodeID = exID
				y += 160.0
			}
		}

		endID := day.DayID + "_end"
		g.Nodes = append(g.Nodes, Node{
			ID:       endID,
			Type:     NodeDayEnd,
			ParentID: dayNodeID,
			Position: Position{X: day.X + 30, Y: y},
			Data: map[string]any{
				"name": day.Name + " - Concluído!",
			},
		})
		addEdge(prevNodeID, endID, "output")
	}

	return g
}
