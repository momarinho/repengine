package progressionstates

import (
	"fmt"
	"strconv"
	"strings"
)

type singleProgressionResult struct {
	CurrentLoad   string
	SuggestedLoad string
	TargetReps    string
	Outcome       string
	Summary       string
	Metadata      map[string]any
}

func evalSingleExerciseProgression(
	exerciseName string,
	progType string,
	setsPlanned int,
	repsStr string,
	minReps int,
	maxReps int,
	increment float64,
	loadUnit string,
	configuredLoad float64,
	existingSuggestedLoad string,
	existingMetadata map[string]any,
	logs []CompletedSetLog,
	isDeload bool,
	maxLoad float64,
	onMaxLoad string,
) singleProgressionResult {
	if loadUnit == "" {
		loadUnit = "kg"
	}
	if setsPlanned <= 0 {
		setsPlanned = 3
	}
	if minReps <= 0 || maxReps <= 0 {
		minReps, maxReps = parseRepsMinMax(repsStr)
	}
	if increment <= 0 {
		increment = 2.5
	}
	if onMaxLoad == "" {
		onMaxLoad = "expand_reps"
	}

	isAlreadyCapped := false
	cappedReps := 0
	if existingMetadata != nil {
		if b, ok := existingMetadata["capped"].(bool); ok {
			isAlreadyCapped = b
		}
		if cr, ok := existingMetadata["capped_reps"]; ok {
			cappedReps = intOrDefault(cr, 0)
		}
	}

	currentLoad := ""
	for _, l := range logs {
		if val := strings.TrimSpace(l.ActualLoad); val != "" && val != "0" && val != "0 kg" && val != "0.0" && val != "0.0 kg" {
			if num, ok := parseNumberString(val); ok {
				currentLoad = formatLoad(num, loadUnit)
				break
			}
			currentLoad = val
			break
		}
	}
	if currentLoad == "" && existingSuggestedLoad != "" && existingSuggestedLoad != "0" && existingSuggestedLoad != "0 kg" && existingSuggestedLoad != "0.0" && existingSuggestedLoad != "0.0 kg" {
		currentLoad = existingSuggestedLoad
	}
	if currentLoad == "" && configuredLoad > 0 {
		currentLoad = formatLoad(configuredLoad, loadUnit)
	}
	if currentLoad == "" {
		for _, l := range logs {
			if val := strings.TrimSpace(l.ActualLoad); val != "" {
				currentLoad = val
				break
			}
		}
	}
	if currentLoad == "" && existingSuggestedLoad != "" {
		currentLoad = existingSuggestedLoad
	}
	if currentLoad == "" {
		currentLoad = formatLoad(0, loadUnit)
	}
	currentLoadVal, hasCurrentLoad := parseNumberString(currentLoad)
	if hasCurrentLoad {
		currentLoad = formatLoad(currentLoadVal, loadUnit)
	}

	actualReps := make([]int, 0, len(logs))
	for _, l := range logs {
		if !l.Completed {
			continue
		}
		if r, ok := parseFirstInt(l.ActualReps); ok && r > 0 {
			actualReps = append(actualReps, r)
		}
	}

	minActualReps := 0
	if len(actualReps) > 0 {
		minActualReps = actualReps[0]
		for _, r := range actualReps {
			if r < minActualReps {
				minActualReps = r
			}
		}
	}

	allSetsCompleted := len(actualReps) >= setsPlanned

	currentRepTarget := minReps
	if existingMetadata != nil {
		if tr := intOrDefault(existingMetadata["target_reps"], 0); tr > 0 {
			currentRepTarget = tr
		}
	}
	if currentRepTarget < minReps {
		currentRepTarget = minReps
	}
	if currentRepTarget > maxReps && (!isAlreadyCapped || onMaxLoad != "expand_reps") {
		currentRepTarget = maxReps
	}

	if isDeload && existingSuggestedLoad != "" {
		return singleProgressionResult{
			CurrentLoad:   currentLoad,
			SuggestedLoad: existingSuggestedLoad,
			TargetReps:    strconv.Itoa(currentRepTarget),
			Outcome:       OutcomeMaintain,
			Summary:       fmt.Sprintf("Deload session completed. Preserved %s at %d reps.", existingSuggestedLoad, currentRepTarget),
			Metadata: map[string]any{
				"target_reps":   currentRepTarget,
				"min_reps":      minReps,
				"max_reps":      maxReps,
				"is_deload":     true,
				"baseline_load": existingSuggestedLoad,
				"max_load":      maxLoad,
				"on_max_load":   onMaxLoad,
				"capped":        isAlreadyCapped,
				"capped_reps":   cappedReps,
			},
		}
	}

	if minReps < maxReps {
		progType = "double"
	}

	switch progType {
	case "double":
		if allSetsCompleted && minActualReps >= maxReps {
			outcome := OutcomeIncrease
			suggestedLoad := currentLoad
			rawIncrease := currentLoadVal
			if hasCurrentLoad && increment > 0 {
				rawIncrease = currentLoadVal + increment
				suggestedLoad = formatLoad(rawIncrease, loadUnit)
			}

			if maxLoad > 0 && (rawIncrease > maxLoad || currentLoadVal >= maxLoad || isAlreadyCapped) {
				suggestedLoad = formatLoad(maxLoad, loadUnit)
				isAlreadyCapped = true
				if onMaxLoad == "maintain" {
					return singleProgressionResult{
						CurrentLoad:   currentLoad,
						SuggestedLoad: suggestedLoad,
						TargetReps:    strconv.Itoa(maxReps),
						Outcome:       OutcomeMaintain,
						Summary:       fmt.Sprintf("Hit %d reps across all %d sets at max equipment load (%s). Maintained load and rep target.", maxReps, setsPlanned, suggestedLoad),
						Metadata: map[string]any{
							"target_reps":      maxReps,
							"min_reps":         minReps,
							"max_reps":         maxReps,
							"increment":        increment,
							"load_unit":        loadUnit,
							"progression_type": "double",
							"max_load":         maxLoad,
							"on_max_load":      onMaxLoad,
							"capped":           true,
						},
					}
				}

				// onMaxLoad == "expand_reps"
				if currentLoadVal < maxLoad {
					// Arrived at maxLoad for the first time
					return singleProgressionResult{
						CurrentLoad:   currentLoad,
						SuggestedLoad: suggestedLoad,
						TargetReps:    strconv.Itoa(minReps),
						Outcome:       outcome,
						Summary:       fmt.Sprintf("Hit %d reps across all %d sets! Reached max equipment load (%s); reset target to %d reps next session.", maxReps, setsPlanned, suggestedLoad, minReps),
						Metadata: map[string]any{
							"target_reps":      minReps,
							"min_reps":         minReps,
							"max_reps":         maxReps,
							"increment":        increment,
							"load_unit":        loadUnit,
							"progression_type": "double",
							"max_load":         maxLoad,
							"on_max_load":      onMaxLoad,
							"capped":           true,
							"capped_reps":      minReps,
						},
					}
				}

				// Already at maxLoad: advance reps past maxReps
				nextTarget := minActualReps + 1
				return singleProgressionResult{
					CurrentLoad:   currentLoad,
					SuggestedLoad: suggestedLoad,
					TargetReps:    strconv.Itoa(nextTarget),
					Outcome:       OutcomeIncrease,
					Summary:       fmt.Sprintf("Completed all sets at %d reps with max equipment load (%s). Advancing target to %d reps!", minActualReps, suggestedLoad, nextTarget),
					Metadata: map[string]any{
						"target_reps":      nextTarget,
						"min_reps":         minReps,
						"max_reps":         maxReps,
						"increment":        increment,
						"load_unit":        loadUnit,
						"progression_type": "double",
						"max_load":         maxLoad,
						"on_max_load":      onMaxLoad,
						"capped":           true,
						"capped_reps":      nextTarget,
					},
				}
			}

			return singleProgressionResult{
				CurrentLoad:   currentLoad,
				SuggestedLoad: suggestedLoad,
				TargetReps:    strconv.Itoa(minReps),
				Outcome:       outcome,
				Summary:       fmt.Sprintf("Hit %d reps across all %d sets! Adding load to %s and resetting target to %d reps.", maxReps, setsPlanned, suggestedLoad, minReps),
				Metadata: map[string]any{
					"target_reps":      minReps,
					"min_reps":         minReps,
					"max_reps":         maxReps,
					"increment":        increment,
					"load_unit":        loadUnit,
					"progression_type": "double",
					"max_load":         maxLoad,
					"on_max_load":      onMaxLoad,
					"capped":           false,
				},
			}
		}

		if allSetsCompleted && minActualReps >= currentRepTarget {
			nextTarget := minActualReps + 1
			if maxLoad <= 0 || !isAlreadyCapped || onMaxLoad != "expand_reps" {
				if nextTarget > maxReps {
					nextTarget = maxReps
				}
			}
			return singleProgressionResult{
				CurrentLoad:   currentLoad,
				SuggestedLoad: currentLoad,
				TargetReps:    strconv.Itoa(nextTarget),
				Outcome:       OutcomeMaintain,
				Summary:       fmt.Sprintf("Completed %d reps across all sets. Maintained %s; target %d reps next session.", minActualReps, currentLoad, nextTarget),
				Metadata: map[string]any{
					"target_reps":      nextTarget,
					"min_reps":         minReps,
					"max_reps":         maxReps,
					"increment":        increment,
					"load_unit":        loadUnit,
					"progression_type": "double",
					"max_load":         maxLoad,
					"on_max_load":      onMaxLoad,
					"capped":           isAlreadyCapped,
					"capped_reps":      nextTarget,
				},
			}
		}

		return singleProgressionResult{
			CurrentLoad:   currentLoad,
			SuggestedLoad: currentLoad,
			TargetReps:    strconv.Itoa(currentRepTarget),
			Outcome:       OutcomeMaintain,
			Summary:       fmt.Sprintf("Stay at %s. Aim for %d reps across all %d sets.", currentLoad, currentRepTarget, setsPlanned),
			Metadata: map[string]any{
				"target_reps":      currentRepTarget,
				"min_reps":         minReps,
				"max_reps":         maxReps,
				"increment":        increment,
				"load_unit":        loadUnit,
				"progression_type": "double",
				"max_load":         maxLoad,
				"on_max_load":      onMaxLoad,
				"capped":           isAlreadyCapped,
				"capped_reps":      cappedReps,
			},
		}

	case "linear":
		lowerTarget := float64(minReps)
		if allSetsCompleted && float64(minActualReps) >= lowerTarget {
			suggestedLoad := currentLoad
			rawIncrease := currentLoadVal
			if hasCurrentLoad && increment > 0 {
				rawIncrease = currentLoadVal + increment
				suggestedLoad = formatLoad(rawIncrease, loadUnit)
			}
			if maxLoad > 0 && (rawIncrease > maxLoad || currentLoadVal >= maxLoad || isAlreadyCapped) {
				suggestedLoad = formatLoad(maxLoad, loadUnit)
				isAlreadyCapped = true
			}
			return singleProgressionResult{
				CurrentLoad:   currentLoad,
				SuggestedLoad: suggestedLoad,
				TargetReps:    repsStr,
				Outcome:       OutcomeIncrease,
				Summary:       fmt.Sprintf("Target completed. Adding %s next session (%s).", formatMetric(increment)+loadUnit, suggestedLoad),
				Metadata: map[string]any{
					"target_reps":      repsStr,
					"increment":        increment,
					"load_unit":        loadUnit,
					"progression_type": "linear",
					"max_load":         maxLoad,
					"on_max_load":      onMaxLoad,
					"capped":           isAlreadyCapped,
				},
			}
		}
		return singleProgressionResult{
			CurrentLoad:   currentLoad,
			SuggestedLoad: currentLoad,
			TargetReps:    repsStr,
			Outcome:       OutcomeMaintain,
			Summary:       fmt.Sprintf("Maintain %s next session.", currentLoad),
			Metadata: map[string]any{
				"target_reps":      repsStr,
				"increment":        increment,
				"load_unit":        loadUnit,
				"progression_type": "linear",
				"max_load":         maxLoad,
				"on_max_load":      onMaxLoad,
				"capped":           isAlreadyCapped,
			},
		}

	default: // "none"
		return singleProgressionResult{
			CurrentLoad:   currentLoad,
			SuggestedLoad: currentLoad,
			TargetReps:    repsStr,
			Outcome:       OutcomeMaintain,
			Summary:       fmt.Sprintf("Fixed prescription at %s.", currentLoad),
			Metadata: map[string]any{
				"target_reps":      repsStr,
				"load_unit":        loadUnit,
				"progression_type": "none",
				"max_load":         maxLoad,
				"on_max_load":      onMaxLoad,
				"capped":           isAlreadyCapped,
			},
		}
	}
}

func buildDoubleProgressionState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) UpsertProgressionStateInput {
	exerciseName := asString(block.Data["exercise_name"])
	setsPlanned := intOrDefault(block.Data["sets"], len(logs))
	repsStr := asString(block.Data["reps"])

	prog, _ := block.Data["progression"].(map[string]any)
	minReps := 5
	maxReps := 8
	increment := 2.5
	if prog != nil {
		minReps = intOrDefault(prog["min_reps"], 5)
		maxReps = intOrDefault(prog["max_reps"], 8)
		increment = parseNumberValue(prog["increment"])
		if increment == 0 {
			increment = 2.5
		}
	} else {
		minReps, maxReps = parseRepsMinMax(repsStr)
	}

	loadUnit := asString(block.Data["load_unit"])
	if loadUnit == "" {
		loadUnit = "kg"
	}
	configuredLoad := parseNumberValue(block.Data["load_value"])
	if configuredLoad == 0 {
		configuredLoad = parseNumberValue(block.Data["start_load"])
	}

	var existingLoad string
	var existingMeta map[string]any
	if hasExisting {
		existingLoad = existing.SuggestedLoad
		existingMeta = existing.Metadata
	}

	maxLoad := parseNumberValue(block.Data["max_load"])
	if maxLoad <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			maxLoad = parseNumberValue(prog["max_load"])
		}
	}
	onMaxLoad := strings.ToLower(strings.TrimSpace(asString(block.Data["on_max_load"])))
	if onMaxLoad == "" {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			onMaxLoad = strings.ToLower(strings.TrimSpace(asString(prog["on_max_load"])))
		}
	}
	if onMaxLoad == "" {
		onMaxLoad = "expand_reps"
	}

	res := evalSingleExerciseProgression(
		exerciseName, "double", setsPlanned, repsStr, minReps, maxReps, increment, loadUnit,
		configuredLoad, existingLoad, existingMeta, logs, session.IsDeload,
		maxLoad, onMaxLoad,
	)

	_, avgRPELabel, _ := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRPE })
	_, avgRIRLabel, _ := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRIR })

	meta := res.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	meta["sets_planned"] = setsPlanned

	return UpsertProgressionStateInput{
		UserID:          session.UserID,
		WorkflowID:      session.WorkflowID,
		WorkflowBlockID: block.ID,
		BlockKey:        block.BlockKey,
		NodeTypeSlug:    block.NodeTypeSlug,
		StateType:       StateTypeDouble,
		ExerciseName:    exerciseName,
		Outcome:         res.Outcome,
		CurrentLoad:     res.CurrentLoad,
		SuggestedLoad:   res.SuggestedLoad,
		AvgActualRPE:    avgRPELabel,
		AvgActualRIR:    avgRIRLabel,
		LastSessionID:   session.SessionID,
		LastLogCount:    len(logs),
		Summary:         res.Summary,
		Metadata:        meta,
	}
}
