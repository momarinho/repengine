package progressionstates

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func buildWaveProgressionState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) UpsertProgressionStateInput {
	if session.IsDeload && hasExisting {
		return UpsertProgressionStateInput{
			UserID:                   session.UserID,
			WorkflowID:               session.WorkflowID,
			WorkflowBlockID:          block.ID,
			BlockKey:                 block.BlockKey,
			NodeTypeSlug:             block.NodeTypeSlug,
			StateType:                StateTypeWave,
			ExerciseName:             asString(block.Data["exercise_name"]),
			Outcome:                  OutcomeMaintain,
			CurrentWeek:              existing.CurrentWeek,
			SuggestedWeek:            existing.SuggestedWeek,
			SuggestedIntensityOffset: existing.SuggestedIntensityOffset,
			AvgActualRPE:             existing.AvgActualRPE,
			AvgActualRIR:             existing.AvgActualRIR,
			LastSessionID:            session.SessionID,
			LastLogCount:             len(logs),
			Summary:                  fmt.Sprintf("Deload session completed: week %d baseline preserved.", existing.CurrentWeek),
			Metadata: map[string]any{
				"is_deload": true,
			},
		}
	}

	currentWeek := resolveWaveCurrentWeek(block, logs, existing, hasExisting)
	currentOffset := 0.0
	if hasExisting {
		if existing.SuggestedWeek > 0 {
			currentWeek = existing.SuggestedWeek
		}
		if offset, ok := parseNumberString(existing.SuggestedIntensityOffset); ok {
			currentOffset = offset
		}
	}

	maxWeek := countConfiguredWaveWeeks(block.Data)
	topLog := logs[len(logs)-1]
	targetRPE, hasTargetRPE := parseNumberString(topLog.PrescribedRPE)
	avgRPE, avgRPELabel, hasAvgRPE := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRPE })
	actualRIR, avgRIRLabel, hasRIR := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRIR })
	observedRPE := avgRPE
	hasObservedRPE := hasAvgRPE
	if topActualRPE, ok := parseNumberString(topLog.ActualRPE); ok {
		observedRPE = topActualRPE
		hasObservedRPE = true
	}
	missedTarget := anyRepTargetMiss(logs, 0)

	suggestedWeek := currentWeek
	suggestedOffset := currentOffset
	outcome := OutcomeMaintain
	summary := fmt.Sprintf("Repeat week %d and confirm the same loading.", currentWeek)

	switch {
	case missedTarget || isWaveTooHard(hasTargetRPE, targetRPE, hasObservedRPE, observedRPE, hasRIR, actualRIR):
		outcome = OutcomeReduce
		suggestedOffset = currentOffset - 2.5
		summary = fmt.Sprintf("Repeat week %d with %.1f%% less intensity. The top set overshot the target effort.", currentWeek, 2.5)
	case isWaveEasy(hasTargetRPE, targetRPE, hasObservedRPE, observedRPE, hasRIR, actualRIR):
		outcome = OutcomeIncrease
		if currentWeek < maxWeek {
			suggestedWeek = currentWeek + 1
			suggestedOffset = 0
			summary = fmt.Sprintf("Advance to week %d next session. The wave moved cleanly at the target effort.", suggestedWeek)
		} else {
			suggestedOffset = currentOffset + 2.5
			summary = fmt.Sprintf("Stay on week %d and add %.1f%% to the wave next session.", currentWeek, 2.5)
		}
	default:
		summary = fmt.Sprintf("Repeat week %d at the current wave prescription.", currentWeek)
	}

	return UpsertProgressionStateInput{
		UserID:                   session.UserID,
		WorkflowID:               session.WorkflowID,
		WorkflowBlockID:          block.ID,
		BlockKey:                 block.BlockKey,
		NodeTypeSlug:             block.NodeTypeSlug,
		StateType:                StateTypeWave,
		ExerciseName:             asString(block.Data["exercise_name"]),
		Outcome:                  outcome,
		CurrentWeek:              currentWeek,
		SuggestedWeek:            suggestedWeek,
		SuggestedIntensityOffset: formatSignedNumber(currentOffsetToStore(suggestedOffset)),
		AvgActualRPE:             avgRPELabel,
		AvgActualRIR:             avgRIRLabel,
		LastSessionID:            session.SessionID,
		LastLogCount:             len(logs),
		Summary:                  summary,
		Metadata: map[string]any{
			"max_week":           maxWeek,
			"current_offset":     formatSignedNumber(currentOffset),
			"top_set_target_rpe": topLog.PrescribedRPE,
		},
	}
}

func buildSkillProgressionState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) UpsertProgressionStateInput {
	targetReps := asString(block.Data["reps"])
	if targetReps == "" && len(logs) > 0 {
		targetReps = logs[0].PrescribedReps
	}
	lowerTarget, upperTarget := parseRepRange(targetReps)
	avgReps, _, hasReps := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualReps })
	avgRPE, avgRPELabel, hasRPE := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRPE })
	avgRIR, avgRIRLabel, hasRIR := averageMetric(logs, func(log CompletedSetLog) string { return log.ActualRIR })

	outcome := OutcomeMaintain
	summary := "Keep the same variation next session."
	action := "maintain"

	switch {
	case isSkillHighQuality(block, hasReps, avgReps, upperTarget, hasRPE, avgRPE, hasRIR, avgRIR):
		outcome = OutcomeAdvance
		action = "advance"
		summary = "Advance the variation next session. Quality stayed high with room in reserve."
	case isSkillTooHard(hasReps, avgReps, lowerTarget, hasRPE, avgRPE, hasRIR, avgRIR):
		outcome = OutcomeRegress
		action = "regress"
		summary = "Use an easier variation next session. Quality or reps fell off too early."
	default:
		summary = "Keep the same variation next session and own the reps cleanly."
	}

	currentLoad := ""
	if hasExisting {
		currentLoad = existing.CurrentLoad
	}

	return UpsertProgressionStateInput{
		UserID:          session.UserID,
		WorkflowID:      session.WorkflowID,
		WorkflowBlockID: block.ID,
		BlockKey:        block.BlockKey,
		NodeTypeSlug:    block.NodeTypeSlug,
		StateType:       StateTypeSkill,
		ExerciseName:    asString(block.Data["exercise_name"]),
		Outcome:         outcome,
		CurrentLoad:     currentLoad,
		AvgActualRPE:    avgRPELabel,
		AvgActualRIR:    avgRIRLabel,
		LastSessionID:   session.SessionID,
		LastLogCount:    len(logs),
		Summary:         summary,
		Metadata: map[string]any{
			"suggested_action": action,
			"target_reps":      targetReps,
			"notes":            asString(block.Data["notes"]),
		},
	}
}

func groupHistoricalLogsByBlock(entries []HistoricalCompletedSetLog) map[int]historicalBlockLogs {
	grouped := make(map[int]historicalBlockLogs, len(entries))
	for _, entry := range entries {
		if entry.WorkflowBlockID == nil {
			continue
		}
		blockID := *entry.WorkflowBlockID
		group := grouped[blockID]
		if group.SessionID == 0 {
			group.SessionID = entry.SessionID
		}
		group.Logs = append(group.Logs, entry.CompletedSetLog)
		grouped[blockID] = group
	}

	for blockID, group := range grouped {
		slices.SortFunc(group.Logs, func(a, b CompletedSetLog) int {
			return a.SetIndex - b.SetIndex
		})
		grouped[blockID] = group
	}

	return grouped
}

func progressionStateFromUpsert(in UpsertProgressionStateInput) ProgressionState {
	return ProgressionState{
		UserID:                   in.UserID,
		WorkflowID:               in.WorkflowID,
		WorkflowBlockID:          in.WorkflowBlockID,
		BlockKey:                 in.BlockKey,
		NodeTypeSlug:             in.NodeTypeSlug,
		StateType:                in.StateType,
		ExerciseName:             in.ExerciseName,
		Outcome:                  in.Outcome,
		CurrentLoad:              in.CurrentLoad,
		SuggestedLoad:            in.SuggestedLoad,
		CurrentWeek:              in.CurrentWeek,
		SuggestedWeek:            in.SuggestedWeek,
		SuggestedIntensityOffset: in.SuggestedIntensityOffset,
		AvgActualRPE:             in.AvgActualRPE,
		AvgActualRIR:             in.AvgActualRIR,
		LastSessionID:            in.LastSessionID,
		LastLogCount:             in.LastLogCount,
		Summary:                  in.Summary,
		Metadata:                 in.Metadata,
	}
}

func splitPair(val string) (string, string) {
	val = strings.TrimSpace(val)
	if val == "" {
		return "", ""
	}
	parts := strings.Split(val, "/")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return val, ""
}

func parseRepsMinMax(reps string) (int, int) {
	matches := digitPattern.FindAllString(reps, -1)
	if len(matches) == 0 {
		return 5, 8
	}
	first, _ := strconv.Atoi(matches[0])
	if len(matches) == 1 {
		return first, first
	}
	last, _ := strconv.Atoi(matches[len(matches)-1])
	if last < first {
		last = first
	}
	return first, last
}

func parseFirstInt(val string) (int, bool) {
	match := digitPattern.FindString(val)
	if match == "" {
		return 0, false
	}
	num, err := strconv.Atoi(match)
	if err != nil {
		return 0, false
	}
	return num, true
}

func parseMinMaxConfig(minVal, maxVal any, fallbackReps string) (int, int) {
	minR := intOrDefault(minVal, 0)
	maxR := intOrDefault(maxVal, 0)
	if minR > 0 && maxR > 0 {
		if maxR < minR {
			maxR = minR
		}
		return minR, maxR
	}
	return parseRepsMinMax(fallbackReps)
}
