package progressionstates

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

func okState(states map[string]ProgressionState, key string) bool {
	_, ok := states[key]
	return ok
}

func looksLikeSkillProgression(block resolvedWorkflowBlock) bool {
	name := strings.ToLower(asString(block.Data["exercise_name"]))
	notes := strings.ToLower(asString(block.Data["notes"]))
	keywords := []string{
		"progression", "variation", "skill", "practice", "crow", "lever",
		"handstand", "pistol", "pose",
	}
	for _, keyword := range keywords {
		if strings.Contains(name, keyword) || strings.Contains(notes, keyword) {
			return true
		}
	}
	return false
}

func shouldCreateSkillStateWithoutLogs(block resolvedWorkflowBlock) bool {
	if block.NodeTypeSlug != "exercise" && block.NodeTypeSlug != "exercise_timed" {
		return false
	}
	return looksLikeSkillProgression(block)
}

func blockDisplayName(block workflowBlockConfig) string {
	if value := asString(block.Data["exercise_name"]); value != "" {
		return value
	}
	if value := asString(block.Data["title"]); value != "" {
		return value
	}
	if exA := asString(block.Data["exercise_a_name"]); exA != "" {
		if exB := asString(block.Data["exercise_b_name"]); exB != "" {
			return exA + " + " + exB
		}
		return exA
	}
	return block.NodeTypeSlug
}

func sanitizeKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "-")
	value = strings.ReplaceAll(value, "/", "-")
	return value
}

func asString(value any) string {
	if raw, ok := value.(string); ok {
		return strings.TrimSpace(raw)
	}
	return ""
}

func intOrDefault(value any, fallback int) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int32:
		return int(typed)
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return fallback
	}
}

func parseNumberValue(value any) float64 {
	switch typed := value.(type) {
	case int:
		return float64(typed)
	case int32:
		return float64(typed)
	case int64:
		return float64(typed)
	case float64:
		return typed
	case string:
		number, _ := parseNumberString(typed)
		return number
	default:
		return 0
	}
}

func parseNumberString(value string) (float64, bool) {
	match := numberPattern.FindString(strings.TrimSpace(value))
	if match == "" {
		return 0, false
	}
	number, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

var positiveNumberPattern = regexp.MustCompile(`\d+(?:\.\d+)?`)

func parseRepRange(value string) (float64, float64) {
	matches := positiveNumberPattern.FindAllString(value, -1)
	if len(matches) == 0 {
		return 0, 0
	}
	if len(matches) == 1 {
		number, _ := strconv.ParseFloat(matches[0], 64)
		return number, number
	}
	first, _ := strconv.ParseFloat(matches[0], 64)
	last, _ := strconv.ParseFloat(matches[len(matches)-1], 64)
	if last < first {
		last = first
	}
	return first, last
}

func averageMetric(logs []CompletedSetLog, extractor func(CompletedSetLog) string) (float64, string, bool) {
	total := 0.0
	count := 0.0
	for _, log := range logs {
		value, ok := parseNumberString(extractor(log))
		if !ok {
			continue
		}
		total += value
		count += 1
	}
	if count == 0 {
		return 0, "", false
	}
	average := total / count
	return average, formatMetric(average), true
}

func formatMetric(value float64) string {
	if value == float64(int64(value)) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', 1, 64)
}

func formatLoad(value float64, unit string) string {
	label := formatMetric(value)
	if strings.TrimSpace(unit) == "" {
		return label
	}
	return label + " " + strings.TrimSpace(unit)
}

func resolveLinearCurrentLoad(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	loadUnit string,
) string {
	// 1. Check if the user logged an actual load for sets in the current session
	for _, log := range logs {
		if val := strings.TrimSpace(log.ActualLoad); val != "" && val != "0" && val != "0 kg" && val != "0.0" && val != "0.0 kg" {
			if num, ok := parseNumberString(val); ok {
				return formatLoad(num, loadUnit)
			}
			return val
		}
	}
	// 2. Check if the current session sets have a non-zero prescribed load
	for _, log := range logs {
		if val := strings.TrimSpace(log.PrescribedLoad); val != "" && val != "0" && val != "0 kg" && val != "0.0" && val != "0.0 kg" {
			if num, ok := parseNumberString(val); ok {
				return formatLoad(num, loadUnit)
			}
			return val
		}
	}
	// 3. Check existing progression state if it has a non-zero suggested load
	if hasExisting && strings.TrimSpace(existing.SuggestedLoad) != "" && existing.SuggestedLoad != "0" && existing.SuggestedLoad != "0 kg" && existing.SuggestedLoad != "0.0" && existing.SuggestedLoad != "0.0 kg" {
		return existing.SuggestedLoad
	}
	// 3. Check if block has a configured start_load or load_value > 0
	if configured := parseNumberValue(block.Data["start_load"]); configured > 0 {
		return formatLoad(configured, loadUnit)
	}
	if configured := parseNumberValue(block.Data["load_value"]); configured > 0 {
		return formatLoad(configured, loadUnit)
	}
	// 4. Fallback to any non-empty log actual load
	for _, log := range logs {
		if val := strings.TrimSpace(log.ActualLoad); val != "" {
			return val
		}
	}
	for _, log := range logs {
		if val := strings.TrimSpace(log.PrescribedLoad); val != "" {
			return val
		}
	}
	if hasExisting && strings.TrimSpace(existing.SuggestedLoad) != "" {
		return existing.SuggestedLoad
	}
	return ""
}

func resolveWaveCurrentWeek(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
) int {
	currentWeek := intOrDefault(block.Data["active_week"], 1)
	if hasExisting && existing.SuggestedWeek > 0 {
		return existing.SuggestedWeek
	}
	if inferredWeek, ok := inferWaveWeekFromLogs(block.Data, logs); ok {
		return inferredWeek
	}
	return currentWeek
}

func inferWaveWeekFromLogs(data map[string]any, logs []CompletedSetLog) (int, bool) {
	if len(logs) == 0 {
		return 0, false
	}

	maxWeek := countConfiguredWaveWeeks(data)
	bestWeek := 0
	bestScore := -1

	for week := 1; week <= maxWeek; week++ {
		score, ok := scoreWaveWeekMatch(data, week, logs)
		if !ok {
			continue
		}
		if score > bestScore {
			bestWeek = week
			bestScore = score
		}
	}

	if bestWeek == 0 {
		return 0, false
	}

	return bestWeek, true
}

func scoreWaveWeekMatch(data map[string]any, week int, logs []CompletedSetLog) (int, bool) {
	repParts := splitPrescriptionParts(asString(data[fmt.Sprintf("week_%d_reps", week)]))
	intensityParts := splitPrescriptionParts(asString(data[fmt.Sprintf("week_%d_intensity", week)]))
	rpeParts := splitPrescriptionParts(asString(data[fmt.Sprintf("week_%d_rpe", week)]))
	totalPrescriptions := maxInt(len(repParts), maxInt(len(intensityParts), len(rpeParts)))
	if totalPrescriptions == 0 {
		return 0, false
	}

	score := 0
	compared := 0
	for index, log := range logs {
		expectedReps := wavePrescriptionPart(repParts, index)
		expectedIntensity := wavePrescriptionPart(intensityParts, index)
		expectedRPE := wavePrescriptionPart(rpeParts, index)

		if expectedReps != "" && normalizeWaveValue(log.PrescribedReps) != "" {
			compared++
			if !waveValuesMatch(expectedReps, log.PrescribedReps) {
				return 0, false
			}
			score += 3
		}
		if expectedRPE != "" && normalizeWaveValue(log.PrescribedRPE) != "" {
			compared++
			if !waveValuesMatch(expectedRPE, log.PrescribedRPE) {
				return 0, false
			}
			score += 2
		}
		if expectedIntensity != "" && normalizeWaveValue(log.PrescribedIntensity) != "" {
			compared++
			if waveValuesMatch(expectedIntensity, log.PrescribedIntensity) {
				score++
			}
		}
	}

	return score, compared > 0
}

func splitPrescriptionParts(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		normalized := normalizeWaveValue(part)
		if normalized == "" {
			continue
		}
		out = append(out, normalized)
	}
	return out
}

func wavePrescriptionPart(parts []string, index int) string {
	if len(parts) == 0 {
		return ""
	}
	if index < len(parts) {
		return parts[index]
	}
	return parts[len(parts)-1]
}

func waveValuesMatch(expected, actual string) bool {
	return normalizeWaveValue(expected) == normalizeWaveValue(actual)
}

func normalizeWaveValue(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.TrimSuffix(value, "%")
	return value
}

func buildWaveHistoryByBlock(entries []HistoricalCompletedSetLog) map[int][]waveHistorySession {
	type sessionKey struct {
		BlockID   int
		SessionID int
	}

	grouped := make(map[sessionKey]waveHistorySession)
	order := make([]sessionKey, 0, len(entries))
	for _, entry := range entries {
		if entry.WorkflowBlockID == nil {
			continue
		}
		key := sessionKey{BlockID: *entry.WorkflowBlockID, SessionID: entry.SessionID}
		group, exists := grouped[key]
		if !exists {
			group = waveHistorySession{
				SessionID:   entry.SessionID,
				CompletedAt: entry.CompletedAt.UTC().Format(time.RFC3339),
			}
			order = append(order, key)
		}
		group.Logs = append(group.Logs, entry.CompletedSetLog)
		grouped[key] = group
	}

	byBlock := map[int][]waveHistorySession{}
	for _, key := range order {
		group := grouped[key]
		slices.SortFunc(group.Logs, func(a, b CompletedSetLog) int {
			return a.SetIndex - b.SetIndex
		})
		byBlock[key.BlockID] = append(byBlock[key.BlockID], group)
	}

	return byBlock
}

func buildWaveWeekHistoryMetadata(data map[string]any, sessions []waveHistorySession) []map[string]any {
	latestByWeek := map[int]waveHistorySession{}
	maxWeek := countConfiguredWaveWeeks(data)
	for _, session := range sessions {
		week, ok := inferWaveWeekFromLogs(data, session.Logs)
		if !ok || week <= 0 || week > maxWeek {
			continue
		}
		if _, exists := latestByWeek[week]; exists {
			continue
		}
		latestByWeek[week] = session
	}

	history := make([]map[string]any, 0, len(latestByWeek))
	for week := 1; week <= maxWeek; week++ {
		session, exists := latestByWeek[week]
		if !exists {
			continue
		}
		history = append(history, map[string]any{
			"week":                 week,
			"label":                fmt.Sprintf("Week %d", week),
			"session_id":           session.SessionID,
			"completed_at":         session.CompletedAt,
			"actual_reps":          joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.ActualReps }),
			"actual_load":          joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.ActualLoad }),
			"actual_rpe":           joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.ActualRPE }),
			"actual_rir":           joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.ActualRIR }),
			"prescribed_reps":      joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.PrescribedReps }),
			"prescribed_intensity": joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.PrescribedIntensity }),
			"prescribed_rpe":       joinLogValues(session.Logs, func(log CompletedSetLog) string { return log.PrescribedRPE }),
		})
	}

	return history
}

func joinLogValues(logs []CompletedSetLog, extractor func(CompletedSetLog) string) string {
	values := make([]string, 0, len(logs))
	for _, log := range logs {
		value := strings.TrimSpace(extractor(log))
		if value == "" {
			value = "-"
		}
		values = append(values, value)
	}
	return strings.Join(values, " / ")
}

func anyRepTargetMiss(logs []CompletedSetLog, lowerTarget float64) bool {
	if lowerTarget <= 0 {
		return false
	}
	for _, log := range logs {
		repsStr := strings.TrimSpace(log.ActualReps)
		if repsStr == "" {
			repsStr = strings.TrimSpace(log.PrescribedReps)
		}
		if repsStr == "" {
			continue
		}
		actualReps, ok := parseNumberString(repsStr)
		if !ok {
			continue
		}
		if actualReps < lowerTarget {
			return true
		}
	}
	return false
}

func isLinearEasy(hasRPE bool, avgRPE float64, hasRIR bool, avgRIR float64) bool {
	if hasRIR && avgRIR >= 2 {
		return true
	}
	if hasRPE && avgRPE <= 8.5 {
		return true
	}
	return !hasRPE && !hasRIR
}

func isLinearTooHard(hasRPE bool, avgRPE float64, hasRIR bool, avgRIR float64) bool {
	return (hasRIR && avgRIR <= 0.5) || (hasRPE && avgRPE >= 9.5)
}

func countConfiguredWaveWeeks(data map[string]any) int {
	maxWeek := 0
	for week := 1; week <= 6; week++ {
		if asString(data[fmt.Sprintf("week_%d_reps", week)]) != "" ||
			asString(data[fmt.Sprintf("week_%d_intensity", week)]) != "" ||
			asString(data[fmt.Sprintf("week_%d_rpe", week)]) != "" {
			maxWeek = week
		}
	}
	if maxWeek == 0 {
		return 1
	}
	return maxWeek
}

func isWaveEasy(hasTargetRPE bool, targetRPE float64, hasRPE bool, avgRPE float64, hasRIR bool, avgRIR float64) bool {
	if hasRIR && avgRIR >= 2 {
		return true
	}
	if hasTargetRPE && hasRPE && avgRPE <= targetRPE {
		return true
	}
	return !hasRPE && !hasRIR
}

func isWaveTooHard(hasTargetRPE bool, targetRPE float64, hasRPE bool, avgRPE float64, hasRIR bool, avgRIR float64) bool {
	return (hasRIR && avgRIR <= 0.5) || (hasTargetRPE && hasRPE && avgRPE >= targetRPE+1)
}

func formatSignedNumber(value float64) string {
	if value == 0 {
		return "0"
	}
	if value > 0 {
		return "+" + formatMetric(value)
	}
	return formatMetric(value)
}

func currentOffsetToStore(value float64) float64 {
	if value == -0 {
		return 0
	}
	return value
}

func isSkillHighQuality(
	block resolvedWorkflowBlock,
	hasReps bool,
	avgReps float64,
	upperTarget float64,
	hasRPE bool,
	avgRPE float64,
	hasRIR bool,
	avgRIR float64,
) bool {
	if block.NodeTypeSlug == "exercise_timed" {
		return (hasRIR && avgRIR >= 2) || (hasRPE && avgRPE <= 8)
	}
	if hasReps && upperTarget > 0 && avgReps >= upperTarget {
		if hasRIR && avgRIR >= 2 {
			return true
		}
		if hasRPE && avgRPE <= 8.5 {
			return true
		}
	}
	return false
}

func isSkillTooHard(
	hasReps bool,
	avgReps float64,
	lowerTarget float64,
	hasRPE bool,
	avgRPE float64,
	hasRIR bool,
	avgRIR float64,
) bool {
	if lowerTarget > 0 && hasReps && avgReps < lowerTarget {
		return true
	}
	return (hasRIR && avgRIR <= 0.5) || (hasRPE && avgRPE >= 9.5)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func asBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return strings.EqualFold(val, "true") || val == "1"
	case int:
		return val != 0
	case int64:
		return val != 0
	case float64:
		return val != 0
	default:
		return false
	}
}
