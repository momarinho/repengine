package progressionstates

import (
	"fmt"
	"strings"
)

func buildLinearProgressionState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) UpsertProgressionStateInput {
	failSequenceStr := asString(block.Data["fail_sequence"])
	if failSequenceStr == "" {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			failSequenceStr = asString(prog["fail_sequence"])
		}
	}

	progRule := strings.ToLower(strings.TrimSpace(asString(block.Data["progression_rule"])))
	if progRule == "" {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			progRule = strings.ToLower(strings.TrimSpace(asString(prog["rule"])))
			if progRule == "" {
				progRule = strings.ToLower(strings.TrimSpace(asString(prog["progression_rule"])))
			}
		}
	}

	// Apply presets for standard GZCLP vs Hypertrophy variations if sequence was not explicitly provided
	if progRule == "gzclp_t1" || progRule == "gzclp_standard_t1" {
		if failSequenceStr == "" {
			failSequenceStr = "3x5+ -> 5x3+ -> 6x2+"
		}
	} else if progRule == "gzclp_hypertrophy_t1" {
		if failSequenceStr == "" {
			failSequenceStr = "5x3+ -> 6x2+"
		}
	} else if progRule == "gzclp_t2" || progRule == "gzclp_standard_t2" || progRule == "gzclp_hypertrophy_t2" {
		if failSequenceStr == "" {
			failSequenceStr = "3x10 -> 3x8 -> 3x6"
		}
	}

	bounceToBase := false
	if progRule == "gzclp_hypertrophy_t1" || progRule == "gzclp_hypertrophy_t2" || progRule == "gzclp_hypertrophy" {
		bounceToBase = true
	}
	if b, ok := block.Data["bounce_to_base"].(bool); ok {
		bounceToBase = b
	} else if b, ok := block.Data["bounce_back"].(bool); ok {
		bounceToBase = b
	} else if prog, ok := block.Data["progression"].(map[string]any); ok {
		if b, ok := prog["bounce_to_base"].(bool); ok {
			bounceToBase = b
		} else if b, ok := prog["bounce_back"].(bool); ok {
			bounceToBase = b
		}
	}

	minAMRAPReps := parseNumberValue(block.Data["min_amrap_reps"])
	if minAMRAPReps <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			minAMRAPReps = parseNumberValue(prog["min_amrap_reps"])
		}
	}
	if minAMRAPReps <= 0 {
		if progRule == "gzclp_t3" || progRule == "gzclp_standard_t3" {
			minAMRAPReps = 25 // Standard GZCLP rule: 25 reps on last AMRAP set
		} else if progRule == "gzclp_hypertrophy_t3" {
			minAMRAPReps = 20 // Hypertrophy modified rule: 20 reps on last AMRAP set
		}
	}

	minTotalReps := parseNumberValue(block.Data["min_total_reps"])
	if minTotalReps <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			minTotalReps = parseNumberValue(prog["min_total_reps"])
		}
	}
	if minTotalReps <= 0 && progRule == "gzclp_hypertrophy_t3" {
		minTotalReps = 50
	}

	strictTotalReps := false
	if progRule == "gzclp_hypertrophy_t3" {
		strictTotalReps = true // Hypertrophy flowchart specifically requires: total reps > 50
	}
	if b, ok := block.Data["strict_total_reps"].(bool); ok {
		strictTotalReps = b
	} else if prog, ok := block.Data["progression"].(map[string]any); ok {
		if b, ok := prog["strict_total_reps"].(bool); ok {
			strictTotalReps = b
		}
	}

	resetPercent := parseNumberValue(block.Data["reset_percent"])
	if resetPercent <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			resetPercent = parseNumberValue(prog["reset_percent"])
		}
	}
	if resetPercent <= 0 {
		resetPercent = 0.85 // default to 85% GZCLP reset
	}
	precision := parseNumberValue(block.Data["rounding_precision"])
	deloadWeeks := intOrDefault(block.Data["deload_weeks"], 0)
	deloadPercent := parseNumberValue(block.Data["deload_percent"])
	if deloadPercent <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			deloadPercent = parseNumberValue(prog["deload_percent"])
		}
	}
	if deloadPercent <= 0 {
		deloadPercent = 0.90 // default to 90% deload
	}

	currentSeqIndex := 0
	sessionCount := 0
	if hasExisting && existing.Metadata != nil {
		if val, ok := existing.Metadata["current_sequence_index"]; ok {
			currentSeqIndex = intOrDefault(val, 0)
		}
		if val, ok := existing.Metadata["session_count"]; ok {
			sessionCount = intOrDefault(val, 0)
		}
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

	isAlreadyCapped := false
	cappedReps := 0
	if hasExisting && existing.Metadata != nil {
		if b, ok := existing.Metadata["capped"].(bool); ok {
			isAlreadyCapped = b
		}
		if cr, ok := existing.Metadata["capped_reps"]; ok {
			cappedReps = intOrDefault(cr, 0)
		}
	}

	// Parse steps if sequence exists
	var steps []failStep
	if failSequenceStr != "" {
		steps = parseFailSequence(failSequenceStr)
	}

	if session.IsDeload && hasExisting {
		return UpsertProgressionStateInput{
			UserID:          session.UserID,
			WorkflowID:      session.WorkflowID,
			WorkflowBlockID: block.ID,
			BlockKey:        block.BlockKey,
			NodeTypeSlug:    block.NodeTypeSlug,
			StateType:       StateTypeLinear,
			ExerciseName:    asString(block.Data["exercise_name"]),
			Outcome:         OutcomeMaintain,
			CurrentLoad:     existing.CurrentLoad,
			SuggestedLoad:   existing.SuggestedLoad,
			AvgActualRPE:    existing.AvgActualRPE,
			AvgActualRIR:    existing.AvgActualRIR,
			LastSessionID:   session.SessionID,
			LastLogCount:    len(logs),
			Summary:         "Deload session completed. Preserving baseline load and sequence for the regular training cycle.",
			Metadata: map[string]any{
				"current_sequence_index": currentSeqIndex,
				"session_count":          sessionCount,
				"is_deload":              true,
				"baseline_load":          existing.SuggestedLoad,
				"max_load":               maxLoad,
				"on_max_load":            onMaxLoad,
				"capped":                 isAlreadyCapped,
				"capped_reps":            cappedReps,
			},
		}
	}

	baseRepsStr := asString(block.Data["reps"])
	if len(steps) > 0 && currentSeqIndex >= 0 && currentSeqIndex < len(steps) {
		baseRepsStr = steps[currentSeqIndex].Reps
	}

	var setsPlanned int
	var repsPrescribed string
	if isAlreadyCapped && cappedReps > 0 && onMaxLoad == "expand_reps" {
		if len(steps) > 0 && currentSeqIndex >= 0 && currentSeqIndex < len(steps) {
			setsPlanned = steps[currentSeqIndex].Sets
		} else {
			setsPlanned = intOrDefault(block.Data["sets"], len(logs))
		}
		repsPrescribed = fmt.Sprintf("%d", cappedReps)
		if strings.Contains(baseRepsStr, "+") {
			repsPrescribed = fmt.Sprintf("%d+", cappedReps)
		}
	} else if len(steps) > 0 {
		// Ensure currentSeqIndex is within bounds
		if currentSeqIndex < 0 || currentSeqIndex >= len(steps) {
			currentSeqIndex = 0
		}
		setsPlanned = steps[currentSeqIndex].Sets
		repsPrescribed = steps[currentSeqIndex].Reps
	} else {
		setsPlanned = intOrDefault(block.Data["sets"], len(logs))
		repsPrescribed = asString(block.Data["reps"])
	}

	if repsPrescribed == "" && len(logs) > 0 {
		repsPrescribed = logs[0].PrescribedReps
	}
	lowerTarget, upperTarget := parseRepRange(repsPrescribed)
	isRepRange := upperTarget > lowerTarget
	isAMRAP := strings.Contains(repsPrescribed, "+") || strings.Contains(baseRepsStr, "+")

	increment := parseNumberValue(block.Data["increment"])
	if increment == 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			increment = parseNumberValue(prog["increment"])
		}
	}
	loadUnit := asString(block.Data["load_unit"])

	currentLoad := resolveLinearCurrentLoad(block, logs, existing, hasExisting, loadUnit)
	currentLoadValue, hasCurrentLoad := parseNumberString(currentLoad)
	avgRPE, avgRPELabel, hasRPE := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRPE })
	avgRIR, avgRIRLabel, hasRIR := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRIR })

	allSetsCompleted := len(logs) >= setsPlanned
	missedFloor := anyRepTargetMiss(logs, lowerTarget)
	hitCeiling := !anyRepTargetMiss(logs, upperTarget)

	totalReps := 0
	lastSetReps := 0
	for _, l := range logs {
		if r, ok := parseFirstInt(l.ActualReps); ok {
			totalReps += r
		}
	}
	if len(logs) > 0 {
		if r, ok := parseFirstInt(logs[len(logs)-1].ActualReps); ok {
			lastSetReps = r
		}
	}

	outcome := OutcomeMaintain
	suggestedLoad := currentLoad
	suggestedSeqIndex := currentSeqIndex
	summary := "Keep the current load next session."

	switch {
	case missedFloor || !allSetsCompleted || isLinearTooHard(hasRPE, avgRPE, hasRIR, avgRIR):
		outcome = OutcomeReduce
		sessionCount = 0 // reset consecutive sessions on failure
		if maxLoad > 0 && isAlreadyCapped {
			suggestedLoad = formatLoad(maxLoad, loadUnit)
			suggestedSeqIndex = currentSeqIndex
			outcome = OutcomeMaintain
			if onMaxLoad == "expand_reps" && cappedReps > 0 {
				summary = fmt.Sprintf("Fell short of %d reps with max equipment load (%s). Maintained load; aim for %d reps across all sets next session.", cappedReps, suggestedLoad, cappedReps)
			} else {
				summary = fmt.Sprintf("Failed rep target at max equipment load (%s). Maintained load; try again next session.", suggestedLoad)
			}
		} else if len(steps) > 0 {
			if currentSeqIndex < len(steps)-1 {
				suggestedSeqIndex = currentSeqIndex + 1
				suggestedLoad = currentLoad // Keep the same load when changing schemes in GZCLP
				nextStep := steps[suggestedSeqIndex]
				summary = fmt.Sprintf("Failed rep target. Transition to next scheme: %dx%s at %s.", nextStep.Sets, nextStep.Reps, currentLoad)
			} else {
				suggestedSeqIndex = 0
				if hasCurrentLoad {
					rawReset := currentLoadValue * resetPercent
					if precision > 0 {
						rawReset = roundToPrecision(rawReset, precision)
					}
					suggestedLoad = formatLoad(maxFloat(rawReset, 0), loadUnit)
				}
				nextStep := steps[0]
				summary = fmt.Sprintf("Failed final rep scheme. Resetting sequence to %dx%s and reducing load by %d%% to %s.", nextStep.Sets, nextStep.Reps, int((1.0-resetPercent)*100), suggestedLoad)
			}
		} else {
			if hasCurrentLoad && increment > 0 {
				rawReduce := currentLoadValue - increment
				if precision > 0 {
					rawReduce = roundToPrecision(rawReduce, precision)
				}
				suggestedLoad = formatLoad(maxFloat(rawReduce, 0), loadUnit)
			}
			summary = "Reduce the load next session. Reps fell off or effort ran too high."
		}

	case isRepRange && !hitCeiling:
		// Rep range (e.g. 5-8 reps): user achieved at least lowerTarget, but hasn't reached upperTarget across all sets yet
		outcome = OutcomeMaintain
		suggestedLoad = currentLoad
		minActual := int(lowerTarget)
		if len(logs) > 0 {
			minActual = 999
			for _, l := range logs {
				if r, ok := parseFirstInt(l.ActualReps); ok && r < minActual {
					minActual = r
				}
			}
			if minActual == 999 {
				minActual = int(lowerTarget)
			}
		}
		summary = fmt.Sprintf("Completed %d reps across sets (target range %d-%d). Kept %s; aim for %d reps across all sets before adding load.", minActual, int(lowerTarget), int(upperTarget), currentLoad, int(upperTarget))

	case minAMRAPReps > 0 && lastSetReps < int(minAMRAPReps):
		outcome = OutcomeMaintain
		suggestedLoad = currentLoad
		summary = fmt.Sprintf("Hit %d reps on the AMRAP set (target is %d+ to increase load). Completed %d total reps. Maintained %s; aim to beat total reps next session.",
			lastSetReps, int(minAMRAPReps), totalReps, currentLoad)

	case minTotalReps > 0 && ((strictTotalReps && totalReps <= int(minTotalReps)) || (!strictTotalReps && totalReps < int(minTotalReps))):
		outcome = OutcomeMaintain
		suggestedLoad = currentLoad
		compText := fmt.Sprintf(">= %d", int(minTotalReps))
		if strictTotalReps {
			compText = fmt.Sprintf("> %d", int(minTotalReps))
		}
		summary = fmt.Sprintf("Hit %d reps on the AMRAP set, with %d total reps. Need %s total reps across all sets to increase load. Maintained %s; aim to beat total reps next session.",
			lastSetReps, totalReps, compText, currentLoad)

	case isLinearEasy(hasRPE, avgRPE, hasRIR, avgRIR):
		outcome = OutcomeIncrease
		sessionCount++

		if deloadWeeks > 0 && sessionCount%deloadWeeks == 0 {
			if hasCurrentLoad {
				rawDeload := currentLoadValue * deloadPercent
				if precision > 0 {
					rawDeload = roundToPrecision(rawDeload, precision)
				}
				suggestedLoad = formatLoad(maxFloat(rawDeload, 0), loadUnit)
			}
			summary = fmt.Sprintf("Deload milestone reached (%d sessions). Reducing load by %d%% to %s next session for recovery.", sessionCount, int((1.0-deloadPercent)*100), suggestedLoad)
		} else {
			rawIncrease := currentLoadValue
			if hasCurrentLoad && increment > 0 {
				rawIncrease = currentLoadValue + increment
				if precision > 0 {
					rawIncrease = roundToPrecision(rawIncrease, precision)
				}
				suggestedLoad = formatLoad(rawIncrease, loadUnit)
			}

			// Check if equipment limit is reached
			if maxLoad > 0 && (rawIncrease > maxLoad || (hasCurrentLoad && currentLoadValue >= maxLoad) || isAlreadyCapped) {
				suggestedLoad = formatLoad(maxLoad, loadUnit)
				isAlreadyCapped = true

				if onMaxLoad == "maintain" {
					summary = fmt.Sprintf("Equipment load limit reached (%s). Maintained load for future sessions.", suggestedLoad)
				} else {
					// onMaxLoad == "expand_reps"
					baseReps := int(lowerTarget)
					if baseReps <= 0 {
						baseReps = 3
					}

					if currentLoadValue < maxLoad {
						// Arrived at maxLoad for the first time!
						cappedReps = baseReps
						summary = fmt.Sprintf("Equipment load limit reached (%s). Load capped at %s for next session (%s).", suggestedLoad, suggestedLoad, repsPrescribed)
					} else if cappedReps <= 0 || cappedReps == baseReps {
						// Completed base reps at maxLoad!
						cappedReps = baseReps + 1
						summary = fmt.Sprintf("Completed all sets at max equipment load (%s). Advancing to rep progression: target increased to %d reps!", suggestedLoad, cappedReps)
					} else {
						// Already in capped rep progression.
						if allSetsCompleted && !anyRepTargetMiss(logs, float64(cappedReps)) {
							cappedReps++
							summary = fmt.Sprintf("Completed all sets at %d reps with max equipment load (%s). Advancing target to %d reps!", cappedReps-1, suggestedLoad, cappedReps)
						} else {
							outcome = OutcomeMaintain
							summary = fmt.Sprintf("Maintained max equipment load (%s). Keep working towards %d reps across all sets.", suggestedLoad, cappedReps)
						}
					}
				}
			} else if bounceToBase && currentSeqIndex > 0 && len(steps) > 0 {
				suggestedSeqIndex = 0
				baseStep := steps[0]
				summary = fmt.Sprintf("Succeeded on rescue scheme (%dx%s with %s)! Adding load next session (%s) and returning to base scheme (%dx%s).",
					steps[currentSeqIndex].Sets, steps[currentSeqIndex].Reps, currentLoad, suggestedLoad, baseStep.Sets, baseStep.Reps)
			} else if minAMRAPReps > 0 || minTotalReps > 0 {
				summary = fmt.Sprintf("Achieved progression targets (%d reps on AMRAP, %d total reps)! Adding load next session (%s -> %s).",
					lastSetReps, totalReps, currentLoad, suggestedLoad)
			} else if isAMRAP && len(logs) > 0 {
				amrapReps := 0
				lastLog := logs[len(logs)-1]
				if r, ok := parseFirstInt(lastLog.ActualReps); ok {
					amrapReps = r
				}
				if amrapReps > int(lowerTarget) {
					summary = fmt.Sprintf("Hit %d reps on the AMRAP set (target was %d+)! Adding load next session (%s).", amrapReps, int(lowerTarget), suggestedLoad)
				} else {
					summary = fmt.Sprintf("Completed all %d sets of %s. Adding load next session (%s).", setsPlanned, repsPrescribed, suggestedLoad)
				}
			} else if isRepRange {
				summary = fmt.Sprintf("Hit ceiling of %d reps across all %d sets! Adding load: %s -> %s.", int(upperTarget), setsPlanned, currentLoad, suggestedLoad)
			} else {
				summary = "Add load next session. The work stayed within a manageable effort."
			}
		}

	default:
		summary = "Keep the load steady next session. The work landed close to the target effort."
	}

	var nextSetsPlanned int
	var nextRepsPlanned string
	var nextLowerTarget float64
	var nextUpperTarget float64
	if maxLoad > 0 && isAlreadyCapped && cappedReps > 0 && onMaxLoad == "expand_reps" {
		if len(steps) > 0 && suggestedSeqIndex >= 0 && suggestedSeqIndex < len(steps) {
			nextSetsPlanned = steps[suggestedSeqIndex].Sets
		} else {
			nextSetsPlanned = setsPlanned
		}
		nextRepsPlanned = fmt.Sprintf("%d", cappedReps)
		if isAMRAP || strings.Contains(baseRepsStr, "+") {
			nextRepsPlanned = fmt.Sprintf("%d+", cappedReps)
		}
		nextLowerTarget = float64(cappedReps)
		nextUpperTarget = float64(cappedReps)
	} else if len(steps) > 0 {
		if suggestedSeqIndex >= 0 && suggestedSeqIndex < len(steps) {
			nextSetsPlanned = steps[suggestedSeqIndex].Sets
			nextRepsPlanned = steps[suggestedSeqIndex].Reps
			nextLowerTarget, nextUpperTarget = parseRepRange(nextRepsPlanned)
		} else {
			nextSetsPlanned = setsPlanned
			nextRepsPlanned = repsPrescribed
			nextLowerTarget = lowerTarget
			nextUpperTarget = upperTarget
		}
	} else {
		nextSetsPlanned = setsPlanned
		nextRepsPlanned = repsPrescribed
		nextLowerTarget = lowerTarget
		nextUpperTarget = upperTarget
	}

	return UpsertProgressionStateInput{
		UserID:          session.UserID,
		WorkflowID:      session.WorkflowID,
		WorkflowBlockID: block.ID,
		BlockKey:        block.BlockKey,
		NodeTypeSlug:    block.NodeTypeSlug,
		StateType:       StateTypeLinear,
		ExerciseName:    asString(block.Data["exercise_name"]),
		Outcome:         outcome,
		CurrentLoad:     currentLoad,
		SuggestedLoad:   suggestedLoad,
		AvgActualRPE:    avgRPELabel,
		AvgActualRIR:    avgRIRLabel,
		LastSessionID:   session.SessionID,
		LastLogCount:    len(logs),
		Summary:         summary,
		Metadata: map[string]any{
			"increment":              increment,
			"load_unit":              loadUnit,
			"progression_rule":       progRule,
			"sets_planned":           nextSetsPlanned,
			"reps_planned":           nextRepsPlanned,
			"target_reps_lower":      nextLowerTarget,
			"target_reps_upper":      nextUpperTarget,
			"current_sequence_index": suggestedSeqIndex,
			"fail_sequence":          failSequenceStr,
			"session_count":          sessionCount,
			"bounce_to_base":         bounceToBase,
			"min_amrap_reps":         minAMRAPReps,
			"min_total_reps":         minTotalReps,
			"strict_total_reps":      strictTotalReps,
			"max_load":               maxLoad,
			"on_max_load":            onMaxLoad,
			"capped":                 isAlreadyCapped,
			"capped_reps":            cappedReps,
		},
	}
}
