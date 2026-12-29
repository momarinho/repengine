package graph_runtime

import (
	"fmt"
	"strings"
)

func parseRepBounds(reps string) (int, int) {
	clean := strings.TrimSuffix(strings.TrimSpace(reps), "+")
	if clean == "" {
		return 0, 0
	}
	for _, sep := range []string{"-", "–"} {
		if parts := strings.SplitN(clean, sep, 2); len(parts) == 2 {
			minVal, _ := ToInt(strings.TrimSpace(parts[0]))
			maxVal, _ := ToInt(strings.TrimSpace(parts[1]))
			if minVal > 0 && maxVal >= minVal {
				return minVal, maxVal
			}
		}
	}
	if single, ok := ToInt(clean); ok && single > 0 {
		return single, single
	}
	return 0, 0
}

func findExerciseNodeSpec(graph *WorkflowGraph, exName string) (sets, minReps, maxReps int) {
	target := strings.ToLower(strings.TrimSpace(exName))
	if graph == nil || target == "" {
		return 0, 0, 0
	}
	for _, n := range graph.Nodes {
		switch n.Type {
		case NodeExercise, NodeExerciseBlock, "linear_progression":
			if strings.ToLower(strings.TrimSpace(ToString(n.Data["exercise_name"]))) != target {
				continue
			}
			sets, _ = ToInt(n.Data["sets"])
			minReps, _ = ToInt(n.Data["min_reps"])
			maxReps, _ = ToInt(n.Data["max_reps"])
			if minReps == 0 || maxReps == 0 {
				pMin, pMax := parseRepBounds(ToString(n.Data["reps"]))
				if minReps == 0 {
					minReps = pMin
				}
				if maxReps == 0 {
					maxReps = pMax
				}
			}
			return sets, minReps, maxReps
		case NodeSuperset:
			if strings.ToLower(strings.TrimSpace(ToString(n.Data["exercise_a_name"]))) == target {
				sets, _ = ToInt(n.Data["sets"])
				minReps, _ = ToInt(n.Data["min_reps_a"])
				maxReps, _ = ToInt(n.Data["max_reps_a"])
				if minReps == 0 || maxReps == 0 {
					pMin, pMax := parseRepBounds(ToString(n.Data["reps_a"]))
					if minReps == 0 {
						minReps = pMin
					}
					if maxReps == 0 {
						maxReps = pMax
					}
				}
				return sets, minReps, maxReps
			}
			if strings.ToLower(strings.TrimSpace(ToString(n.Data["exercise_b_name"]))) == target {
				sets, _ = ToInt(n.Data["sets"])
				minReps, _ = ToInt(n.Data["min_reps_b"])
				maxReps, _ = ToInt(n.Data["max_reps_b"])
				if minReps == 0 || maxReps == 0 {
					pMin, pMax := parseRepBounds(ToString(n.Data["reps_b"]))
					if minReps == 0 {
						minReps = pMin
					}
					if maxReps == 0 {
						maxReps = pMax
					}
				}
				return sets, minReps, maxReps
			}
		}
	}
	return 0, 0, 0
}

// advanceAtEquipmentCap progresses an exercise already at its equipment load cap:
// first expanding max reps by +2 up to maxCapReps (default 12), then adding +1 set
// up to maxCapSets (default 5) while resetting to base reps, and finally emitting a
// tempo/pause/variation milestone once both ceilings are reached.
func advanceAtEquipmentCap(exState *ExerciseState, graph *WorkflowGraph, exName string, capLoad float64) (string, string) {
	const (
		defaultCapMaxReps = 12
		defaultCapMaxSets = 5
		repExpandStep     = 2
	)

	nodeSets, nodeMin, nodeMax := findExerciseNodeSpec(graph, exName)

	if exState.Custom == nil {
		exState.Custom = make(map[string]any)
	}

	baseMin, _ := ToInt(exState.Custom["cap_base_min_reps"])
	baseMax, _ := ToInt(exState.Custom["cap_base_max_reps"])
	baseSets, _ := ToInt(exState.Custom["cap_base_sets"])

	currMin, currMax := exState.MinReps, exState.MaxReps
	if currMin == 0 || currMax == 0 {
		pMin, pMax := parseRepBounds(exState.Reps)
		if currMin == 0 {
			currMin = pMin
		}
		if currMax == 0 {
			currMax = pMax
		}
	}
	if currMin == 0 {
		currMin = nodeMin
	}
	if currMax == 0 {
		currMax = nodeMax
	}
	if currMin == 0 {
		currMin = 5
	}
	if currMax < currMin {
		currMax = currMin
	}

	currSets := exState.Sets
	if currSets == 0 {
		currSets = nodeSets
	}
	if currSets == 0 {
		currSets = 3
	}

	if baseMin == 0 {
		baseMin = currMin
		exState.Custom["cap_base_min_reps"] = baseMin
	}
	if baseMax == 0 {
		baseMax = currMax
		exState.Custom["cap_base_max_reps"] = baseMax
	}
	if baseSets == 0 {
		baseSets = currSets
		exState.Custom["cap_base_sets"] = baseSets
	}

	repCeiling := defaultCapMaxReps
	if baseMax > repCeiling {
		repCeiling = baseMax
	}
	setCeiling := defaultCapMaxSets
	if baseSets > setCeiling {
		setCeiling = baseSets
	}

	if currMax < repCeiling {
		nextMax := currMax + repExpandStep
		if nextMax > repCeiling {
			nextMax = repCeiling
		}
		exState.Sets = currSets
		exState.MinReps = baseMin
		exState.MaxReps = nextMax
		exState.Reps = formatRepRange(baseMin, nextMax)
		return fmt.Sprintf("Equipment cap (%.1f kg) active for %s: expanded reps to %d×%s", capLoad, exName, currSets, exState.Reps), ""
	}

	if currSets < setCeiling {
		nextSets := currSets + 1
		exState.Sets = nextSets
		exState.MinReps = baseMin
		exState.MaxReps = baseMax
		exState.Reps = formatRepRange(baseMin, baseMax)
		return fmt.Sprintf("Equipment cap (%.1f kg) active for %s: added set -> %d×%s", capLoad, exName, nextSets, exState.Reps), ""
	}

	exState.Sets = currSets
	exState.MinReps = baseMin
	exState.MaxReps = currMax
	exState.Reps = formatRepRange(baseMin, currMax)
	milestone := fmt.Sprintf("%s mastered %d×%s at %.1f kg cap — add 2-3s pause, slow eccentric, or harder variation", exName, currSets, exState.Reps, capLoad)
	return milestone, milestone
}

func formatRepRange(minReps, maxReps int) string {
	if maxReps <= minReps {
		return fmt.Sprintf("%d", minReps)
	}
	return fmt.Sprintf("%d-%d", minReps, maxReps)
}
