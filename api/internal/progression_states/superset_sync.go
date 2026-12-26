package progressionstates

import (
	"fmt"
	"strings"
)

func buildSupersetProgressionState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) UpsertProgressionStateInput {
	exA := asString(block.Data["exercise_a_name"])
	if exA == "" {
		exA = "Exercise A"
	}
	exB := asString(block.Data["exercise_b_name"])
	if exB == "" {
		exB = "Exercise B"
	}

	setsPlanned := intOrDefault(block.Data["sets"], len(logs))
	if setsPlanned <= 0 {
		setsPlanned = 3
	}

	repsAStr := asString(block.Data["reps_a"])
	if repsAStr == "" {
		repsAStr = "5-8"
	}
	repsBStr := asString(block.Data["reps_b"])
	if repsBStr == "" {
		repsBStr = "5-8"
	}

	minA, maxA := parseMinMaxConfig(block.Data["min_reps_a"], block.Data["max_reps_a"], repsAStr)
	minB, maxB := parseMinMaxConfig(block.Data["min_reps_b"], block.Data["max_reps_b"], repsBStr)

	progTypeA := asString(block.Data["progression_type_a"])
	if minA < maxA && minA > 0 {
		progTypeA = "double"
	} else if progTypeA == "" || progTypeA == "none" {
		if minA != maxA && minA > 0 && maxA > 0 {
			progTypeA = "double"
		} else {
			progTypeA = "none"
		}
	}
	progTypeB := asString(block.Data["progression_type_b"])
	if minB < maxB && minB > 0 {
		progTypeB = "double"
	} else if progTypeB == "" || progTypeB == "none" {
		if minB != maxB && minB > 0 && maxB > 0 {
			progTypeB = "double"
		} else {
			progTypeB = "none"
		}
	}

	incA := parseNumberValue(block.Data["increment_a"])
	if incA == 0 {
		incA = 2.5
	}
	incB := parseNumberValue(block.Data["increment_b"])
	if incB == 0 {
		incB = 2.5
	}

	unitA := asString(block.Data["load_unit_a"])
	if unitA == "" {
		unitA = "kg"
	}
	unitB := asString(block.Data["load_unit_b"])
	if unitB == "" {
		unitB = "kg"
	}

	startLoadA := parseNumberValue(block.Data["start_load_a"])
	if startLoadA == 0 {
		startLoadA = parseNumberValue(block.Data["load_value_a"])
	}
	startLoadB := parseNumberValue(block.Data["start_load_b"])
	if startLoadB == 0 {
		startLoadB = parseNumberValue(block.Data["load_value_b"])
	}

	logsA := make([]CompletedSetLog, len(logs))
	logsB := make([]CompletedSetLog, len(logs))
	for i, l := range logs {
		rA, rB := splitPair(l.ActualReps)
		ldA, ldB := splitPair(l.ActualLoad)
		logsA[i] = CompletedSetLog{
			WorkflowBlockID: l.WorkflowBlockID,
			BlockClientID:   l.BlockClientID,
			NodeTypeSlug:    l.NodeTypeSlug,
			SetIndex:        l.SetIndex,
			PrescribedReps:  rA,
			PrescribedLoad:  ldA,
			ActualReps:      rA,
			ActualLoad:      ldA,
			ActualRPE:       l.ActualRPE,
			ActualRIR:       l.ActualRIR,
			Completed:       l.Completed,
			Notes:           l.Notes,
		}
		logsB[i] = CompletedSetLog{
			WorkflowBlockID: l.WorkflowBlockID,
			BlockClientID:   l.BlockClientID,
			NodeTypeSlug:    l.NodeTypeSlug,
			SetIndex:        l.SetIndex,
			PrescribedReps:  rB,
			PrescribedLoad:  ldB,
			ActualReps:      rB,
			ActualLoad:      ldB,
			ActualRPE:       l.ActualRPE,
			ActualRIR:       l.ActualRIR,
			Completed:       l.Completed,
			Notes:           l.Notes,
		}
	}

	var existingMetaA, existingMetaB map[string]any
	var existingLoadA, existingLoadB string
	if hasExisting && existing.Metadata != nil {
		if aMap, ok := existing.Metadata["exercise_a"].(map[string]any); ok {
			existingMetaA = aMap
			existingLoadA = asString(aMap["suggested_load"])
		}
		if bMap, ok := existing.Metadata["exercise_b"].(map[string]any); ok {
			existingMetaB = bMap
			existingLoadB = asString(bMap["suggested_load"])
		}
		if existingLoadA == "" {
			existingLoadA = asString(existing.Metadata["suggested_load_a"])
		}
		if existingLoadB == "" {
			existingLoadB = asString(existing.Metadata["suggested_load_b"])
		}
	}

	maxLoadA := parseNumberValue(block.Data["max_load_a"])
	if maxLoadA <= 0 {
		maxLoadA = parseNumberValue(block.Data["max_load"])
	}
	onMaxLoadA := strings.ToLower(strings.TrimSpace(asString(block.Data["on_max_load_a"])))
	if onMaxLoadA == "" {
		onMaxLoadA = strings.ToLower(strings.TrimSpace(asString(block.Data["on_max_load"])))
	}
	if onMaxLoadA == "" {
		onMaxLoadA = "expand_reps"
	}

	maxLoadB := parseNumberValue(block.Data["max_load_b"])
	if maxLoadB <= 0 {
		maxLoadB = parseNumberValue(block.Data["max_load"])
	}
	onMaxLoadB := strings.ToLower(strings.TrimSpace(asString(block.Data["on_max_load_b"])))
	if onMaxLoadB == "" {
		onMaxLoadB = strings.ToLower(strings.TrimSpace(asString(block.Data["on_max_load"])))
	}
	if onMaxLoadB == "" {
		onMaxLoadB = "expand_reps"
	}

	resA := evalSingleExerciseProgression(
		exA, progTypeA, setsPlanned, repsAStr, minA, maxA, incA, unitA,
		startLoadA, existingLoadA, existingMetaA, logsA, session.IsDeload,
		maxLoadA, onMaxLoadA,
	)
	resB := evalSingleExerciseProgression(
		exB, progTypeB, setsPlanned, repsBStr, minB, maxB, incB, unitB,
		startLoadB, existingLoadB, existingMetaB, logsB, session.IsDeload,
		maxLoadB, onMaxLoadB,
	)

	overallOutcome := OutcomeMaintain
	if resA.Outcome == OutcomeIncrease || resB.Outcome == OutcomeIncrease {
		overallOutcome = OutcomeIncrease
	} else if resA.Outcome == OutcomeReduce || resB.Outcome == OutcomeReduce {
		overallOutcome = OutcomeReduce
	}

	_, avgRPELabel, _ := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRPE })
	_, avgRIRLabel, _ := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRIR })

	summary := fmt.Sprintf("%s: %s | %s: %s", exA, resA.Summary, exB, resB.Summary)

	return UpsertProgressionStateInput{
		UserID:          session.UserID,
		WorkflowID:      session.WorkflowID,
		WorkflowBlockID: block.ID,
		BlockKey:        block.BlockKey,
		NodeTypeSlug:    block.NodeTypeSlug,
		StateType:       StateTypeSuperset,
		ExerciseName:    exA + " + " + exB,
		Outcome:         overallOutcome,
		CurrentLoad:     resA.CurrentLoad + " / " + resB.CurrentLoad,
		SuggestedLoad:   resA.SuggestedLoad + " / " + resB.SuggestedLoad,
		AvgActualRPE:    avgRPELabel,
		AvgActualRIR:    avgRIRLabel,
		LastSessionID:   session.SessionID,
		LastLogCount:    len(logs),
		Summary:         summary,
		Metadata: map[string]any{
			"exercise_a":       resA.Metadata,
			"exercise_b":       resB.Metadata,
			"suggested_load_a": resA.SuggestedLoad,
			"suggested_load_b": resB.SuggestedLoad,
			"suggested_reps_a": resA.TargetReps,
			"suggested_reps_b": resB.TargetReps,
			"sets_planned":     setsPlanned,
		},
	}
}

func (s *Service) syncProgressionStateWithBlock(state *ProgressionState, block resolvedWorkflowBlock) {
	if state.NodeTypeSlug != "linear_progression" && state.NodeTypeSlug != "exercise" && state.NodeTypeSlug != "superset" {
		return
	}
	if state.Metadata == nil {
		state.Metadata = make(map[string]any)
	}

	if state.NodeTypeSlug == "superset" {
		sets := intOrDefault(block.Data["sets"], 3)
		state.Metadata["sets_planned"] = sets
		syncSupersetSideMaxLoad(state.Metadata, "exercise_a", "suggested_load_a", block.Data, "_a")
		syncSupersetSideMaxLoad(state.Metadata, "exercise_b", "suggested_load_b", block.Data, "_b")
		return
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
	state.Metadata["max_load"] = maxLoad
	state.Metadata["on_max_load"] = onMaxLoad

	isCapped, _ := state.Metadata["capped"].(bool)
	suggLoadVal, _ := parseNumberString(state.SuggestedLoad)
	if isCapped && maxLoad > 0 && suggLoadVal < maxLoad {
		isCapped = false
		state.Metadata["capped"] = false
		delete(state.Metadata, "capped_reps")
	}

	blockFailSeq := asString(block.Data["fail_sequence"])
	if blockFailSeq == "" {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			blockFailSeq = asString(prog["fail_sequence"])
		}
	}
	stateFailSeq := asString(state.Metadata["fail_sequence"])

	if blockFailSeq != stateFailSeq {
		state.Metadata["fail_sequence"] = blockFailSeq
		if blockFailSeq != "" {
			steps := parseFailSequence(blockFailSeq)
			if len(steps) > 0 {
				state.Metadata["current_sequence_index"] = 0
				state.Metadata["sets_planned"] = steps[0].Sets
				if !isCapped {
					state.Metadata["reps_planned"] = steps[0].Reps
					lower, _ := parseRepRange(steps[0].Reps)
					state.Metadata["target_reps_lower"] = lower
				}
			}
		} else {
			state.Metadata["current_sequence_index"] = 0
			sets := intOrDefault(block.Data["sets"], 3)
			state.Metadata["sets_planned"] = sets
			if !isCapped {
				reps := asString(block.Data["reps"])
				state.Metadata["reps_planned"] = reps
				lower, _ := parseRepRange(reps)
				state.Metadata["target_reps_lower"] = lower
			}
		}
	} else if blockFailSeq == "" {
		blockSets := intOrDefault(block.Data["sets"], 3)
		blockReps := asString(block.Data["reps"])

		stateSets := intOrDefault(state.Metadata["sets_planned"], 3)
		stateReps := asString(state.Metadata["reps_planned"])

		if blockSets != stateSets {
			state.Metadata["sets_planned"] = blockSets
		}
		if !isCapped && blockReps != stateReps {
			state.Metadata["reps_planned"] = blockReps
			lower, _ := parseRepRange(blockReps)
			state.Metadata["target_reps_lower"] = lower
		}
	} else {
		steps := parseFailSequence(blockFailSeq)
		if len(steps) > 0 {
			currIdx := intOrDefault(state.Metadata["current_sequence_index"], 0)
			if currIdx < 0 || currIdx >= len(steps) {
				currIdx = 0
				state.Metadata["current_sequence_index"] = 0
			}
			expectedSets := steps[currIdx].Sets
			expectedReps := steps[currIdx].Reps
			actualSets := intOrDefault(state.Metadata["sets_planned"], 0)
			actualReps := asString(state.Metadata["reps_planned"])
			if actualSets != expectedSets {
				state.Metadata["sets_planned"] = expectedSets
			}
			if !isCapped && actualReps != expectedReps {
				state.Metadata["reps_planned"] = expectedReps
				lower, _ := parseRepRange(expectedReps)
				state.Metadata["target_reps_lower"] = lower
			}
		}
	}

	inc := parseNumberValue(block.Data["increment"])
	if inc == 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			inc = parseNumberValue(prog["increment"])
		}
	}
	state.Metadata["increment"] = inc
	state.Metadata["load_unit"] = asString(block.Data["load_unit"])

	progRule := strings.ToLower(strings.TrimSpace(asString(block.Data["progression_rule"])))
	if progRule == "" {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			progRule = strings.ToLower(strings.TrimSpace(asString(prog["rule"])))
			if progRule == "" {
				progRule = strings.ToLower(strings.TrimSpace(asString(prog["progression_rule"])))
			}
		}
	}
	state.Metadata["progression_rule"] = progRule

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
	state.Metadata["bounce_to_base"] = bounceToBase

	minAMRAPReps := parseNumberValue(block.Data["min_amrap_reps"])
	if minAMRAPReps <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			minAMRAPReps = parseNumberValue(prog["min_amrap_reps"])
		}
	}
	if minAMRAPReps <= 0 {
		if progRule == "gzclp_t3" || progRule == "gzclp_standard_t3" {
			minAMRAPReps = 25
		} else if progRule == "gzclp_hypertrophy_t3" {
			minAMRAPReps = 20
		}
	}
	state.Metadata["min_amrap_reps"] = minAMRAPReps

	minTotalReps := parseNumberValue(block.Data["min_total_reps"])
	if minTotalReps <= 0 {
		if prog, ok := block.Data["progression"].(map[string]any); ok {
			minTotalReps = parseNumberValue(prog["min_total_reps"])
		}
	}
	if minTotalReps <= 0 && progRule == "gzclp_hypertrophy_t3" {
		minTotalReps = 50
	}
	state.Metadata["min_total_reps"] = minTotalReps

	strictTotalReps := false
	if progRule == "gzclp_hypertrophy_t3" {
		strictTotalReps = true
	}
	if b, ok := block.Data["strict_total_reps"].(bool); ok {
		strictTotalReps = b
	} else if prog, ok := block.Data["progression"].(map[string]any); ok {
		if b, ok := prog["strict_total_reps"].(bool); ok {
			strictTotalReps = b
		}
	}
	state.Metadata["strict_total_reps"] = strictTotalReps
}

func syncSupersetSideMaxLoad(
	metadata map[string]any,
	sideKey string,
	suggLoadKey string,
	data map[string]any,
	suffix string,
) {
	sideMeta, ok := metadata[sideKey].(map[string]any)
	if !ok || sideMeta == nil {
		return
	}
	maxLoad := parseNumberValue(data["max_load"+suffix])
	if maxLoad <= 0 {
		maxLoad = parseNumberValue(data["max_load"])
	}
	onMaxLoad := strings.ToLower(strings.TrimSpace(asString(data["on_max_load"+suffix])))
	if onMaxLoad == "" {
		onMaxLoad = strings.ToLower(strings.TrimSpace(asString(data["on_max_load"])))
	}
	if onMaxLoad == "" {
		onMaxLoad = "expand_reps"
	}
	sideMeta["max_load"] = maxLoad
	sideMeta["on_max_load"] = onMaxLoad

	isCapped, _ := sideMeta["capped"].(bool)
	suggLoadStr := asString(sideMeta["suggested_load"])
	if suggLoadStr == "" {
		suggLoadStr = asString(metadata[suggLoadKey])
	}
	suggLoadVal, _ := parseNumberString(suggLoadStr)
	if isCapped && (maxLoad <= 0 || suggLoadVal < maxLoad) {
		sideMeta["capped"] = false
		delete(sideMeta, "capped_reps")
	}
}

func enrichStateMetadata(
	block resolvedWorkflowBlock,
	metadata map[string]any,
	history []waveHistorySession,
) map[string]any {
	if metadata == nil {
		metadata = map[string]any{}
	}
	if block.NodeTypeSlug != "wave" || len(history) == 0 {
		return metadata
	}

	enriched := make(map[string]any, len(metadata)+1)
	for key, value := range metadata {
		enriched[key] = value
	}
	enriched["week_history"] = buildWaveWeekHistoryMetadata(block.Data, history)
	return enriched
}
