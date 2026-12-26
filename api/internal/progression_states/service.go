package progressionstates

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	apperrors "github.com/momarinho/rep_engine/internal/errors"
)

type Service struct {
	repo progressionStateRepo
}

func NewService(repo progressionStateRepo) *Service {
	return &Service{repo: repo}
}

type resolvedWorkflowBlock struct {
	workflowBlockConfig
	BlockKey     string
	SectionTitle string
}

type historicalBlockLogs struct {
	SessionID int
	Logs      []CompletedSetLog
}

type waveHistorySession struct {
	SessionID   int
	CompletedAt string
	Logs        []CompletedSetLog
}

var numberPattern = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
var digitPattern = regexp.MustCompile(`\d+`)

func (s *Service) ApplySessionProgression(ctx context.Context, in ApplySessionProgressionInput) error {
	if in.WorkflowID <= 0 || in.UserID <= 0 || in.SessionID <= 0 {
		return nil
	}
	if len(in.Logs) == 0 {
		return nil
	}

	ownsWorkflow, err := s.repo.UserOwnsWorkflow(ctx, in.UserID, in.WorkflowID)
	if err != nil || !ownsWorkflow {
		return err
	}

	blocks, err := s.repo.ListWorkflowBlocks(ctx, in.WorkflowID)
	if err != nil {
		return err
	}
	resolvedBlocks := resolveWorkflowBlocks(blocks)

	isDeloadSession := in.IsDeload
	if !isDeloadSession {
		for _, b := range resolvedBlocks {
			if b.NodeTypeSlug == "deload" && asBool(b.Data["is_active"]) {
				isDeloadSession = true
				break
			}
		}
	}
	in.IsDeload = isDeloadSession

	existingStates, err := s.repo.ListProgressionStates(ctx, in.UserID, in.WorkflowID)
	if err != nil {
		return err
	}
	existingByKey := make(map[string]ProgressionState, len(existingStates))
	existingByID := make(map[int]ProgressionState, len(existingStates))
	for _, state := range existingStates {
		if state.BlockKey != "" {
			existingByKey[state.BlockKey] = state
		}
		if state.WorkflowBlockID > 0 {
			existingByID[state.WorkflowBlockID] = state
		}
	}

	logsByBlock := map[int][]CompletedSetLog{}
	for _, log := range in.Logs {
		if !log.Completed {
			continue
		}
		if log.WorkflowBlockID != nil {
			logsByBlock[*log.WorkflowBlockID] = append(logsByBlock[*log.WorkflowBlockID], log)
			continue
		}
		// Fallback: match by BlockClientID or NodeTypeSlug
		matched := false
		for _, b := range resolvedBlocks {
			if log.BlockClientID != "" && (b.BlockKey == log.BlockClientID || strconv.Itoa(b.ID) == log.BlockClientID) {
				logsByBlock[b.ID] = append(logsByBlock[b.ID], log)
				matched = true
				break
			}
		}
		if !matched {
			var candidateID int
			count := 0
			for _, b := range resolvedBlocks {
				if b.NodeTypeSlug == log.NodeTypeSlug {
					candidateID = b.ID
					count++
				}
			}
			if count == 1 {
				logsByBlock[candidateID] = append(logsByBlock[candidateID], log)
			}
		}
	}

	for _, block := range resolvedBlocks {
		blockLogs := logsByBlock[block.ID]
		if len(blockLogs) == 0 && !shouldCreateSkillStateWithoutLogs(block) {
			continue
		}

		if len(blockLogs) > 0 {
			slices.SortFunc(blockLogs, func(a, b CompletedSetLog) int {
				return a.SetIndex - b.SetIndex
			})
		}

		existingState, hasExisting := existingByKey[block.BlockKey]
		if !hasExisting && block.ID > 0 {
			existingState, hasExisting = existingByID[block.ID]
		}
		if hasExisting {
			s.syncProgressionStateWithBlock(&existingState, block)
		}
		state, ok := s.buildNextState(block, blockLogs, existingState, hasExisting, in)
		if !ok {
			continue
		}

		if _, err := s.repo.UpsertProgressionState(ctx, state); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) ListProgressionStates(ctx context.Context, in ListProgressionStatesInput) ([]ProgressionState, error) {
	if in.WorkflowID <= 0 {
		return nil, apperrors.ErrBadRequest("workflow_id is required")
	}

	ownsWorkflow, err := s.repo.UserOwnsWorkflow(ctx, in.UserID, in.WorkflowID)
	if err != nil {
		return nil, apperrors.ErrInternal()
	}
	if !ownsWorkflow {
		return nil, apperrors.ErrWorkflowNotFound()
	}

	blocks, err := s.repo.ListWorkflowBlocks(ctx, in.WorkflowID)
	if err != nil {
		return nil, apperrors.ErrInternal()
	}
	resolvedBlocks := resolveWorkflowBlocks(blocks)

	states, err := s.repo.ListProgressionStates(ctx, in.UserID, in.WorkflowID)
	if err != nil {
		return nil, apperrors.ErrInternal()
	}
	stateByKey := make(map[string]ProgressionState, len(states))
	for _, state := range states {
		stateByKey[state.BlockKey] = state
	}

	historicalLogs, err := s.repo.ListLatestCompletedLogsByBlock(ctx, in.UserID, in.WorkflowID)
	if err != nil {
		return nil, apperrors.ErrInternal()
	}
	historyByBlockID := groupHistoricalLogsByBlock(historicalLogs)

	completedLogs, err := s.repo.ListCompletedLogsByBlock(ctx, in.UserID, in.WorkflowID)
	if err != nil {
		return nil, apperrors.ErrInternal()
	}
	waveHistoryByBlockID := buildWaveHistoryByBlock(completedLogs)

	ordered := make([]ProgressionState, 0, len(states)+len(historyByBlockID))
	for _, block := range resolvedBlocks {
		state, exists := stateByKey[block.BlockKey]
		if !exists {
			history, ok := historyByBlockID[block.ID]
			if !ok {
				for _, h := range historyByBlockID {
					if len(h.Logs) > 0 && h.Logs[0].NodeTypeSlug == block.NodeTypeSlug {
						history = h
						ok = true
						break
					}
				}
			}
			if !ok {
				continue
			}
			stateInput, ok := s.buildNextState(block, history.Logs, ProgressionState{}, false, ApplySessionProgressionInput{
				UserID:     in.UserID,
				WorkflowID: in.WorkflowID,
				SessionID:  history.SessionID,
				Logs:       history.Logs,
			})
			if !ok {
				continue
			}
			synthesized := progressionStateFromUpsert(stateInput)
			synthesized.WorkflowBlockID = block.ID
			synthesized.Metadata = enrichStateMetadata(block, synthesized.Metadata, waveHistoryByBlockID[block.ID])
			ordered = append(ordered, synthesized)
			continue
		}
		state.WorkflowBlockID = block.ID
		s.syncProgressionStateWithBlock(&state, block)
		state.Metadata = enrichStateMetadata(block, state.Metadata, waveHistoryByBlockID[block.ID])
		ordered = append(ordered, state)
	}

	return ordered, nil
}

func (s *Service) buildNextState(
	block resolvedWorkflowBlock,
	logs []CompletedSetLog,
	existing ProgressionState,
	hasExisting bool,
	session ApplySessionProgressionInput,
) (UpsertProgressionStateInput, bool) {
	switch block.NodeTypeSlug {
	case "linear_progression":
		return buildLinearProgressionState(block, logs, existing, hasExisting, session), true
	case "wave":
		return buildWaveProgressionState(block, logs, existing, hasExisting, session), true
	case "exercise", "exercise_timed":
		if looksLikeSkillProgression(block) {
			return buildSkillProgressionState(block, logs, existing, hasExisting, session), true
		}
		if prog, ok := block.Data["progression"].(map[string]any); ok && prog != nil {
			progType := asString(prog["type"])
			if progType == "double" {
				return buildDoubleProgressionState(block, logs, existing, hasExisting, session), true
			}
			if progType == "linear" {
				return buildLinearProgressionState(block, logs, existing, hasExisting, session), true
			}
		}
		minR, maxR := parseRepsMinMax(asString(block.Data["reps"]))
		if minR < maxR && minR > 0 {
			return buildDoubleProgressionState(block, logs, existing, hasExisting, session), true
		}
		return UpsertProgressionStateInput{}, false
	case "superset":
		return buildSupersetProgressionState(block, logs, existing, hasExisting, session), true
	default:
		return UpsertProgressionStateInput{}, false
	}
}

func resolveWorkflowBlocks(blocks []workflowBlockConfig) []resolvedWorkflowBlock {
	resolved := make([]resolvedWorkflowBlock, 0, len(blocks))
	currentSectionTitle := ""
	occurrences := map[string]int{}

	for _, block := range blocks {
		if block.NodeTypeSlug == "section" {
			currentSectionTitle = asString(block.Data["title"])
			if currentSectionTitle == "" {
				currentSectionTitle = fmt.Sprintf("section-%d", block.Position+1)
			}
			continue
		}

		name := blockDisplayName(block)
		keyBase := strings.ToLower(strings.TrimSpace(currentSectionTitle + "::" + block.NodeTypeSlug + "::" + name))
		occurrences[keyBase]++
		resolved = append(resolved, resolvedWorkflowBlock{
			workflowBlockConfig: block,
			BlockKey:            sanitizeKey(fmt.Sprintf("%s::%d", keyBase, occurrences[keyBase])),
			SectionTitle:        currentSectionTitle,
		})
	}

	return resolved
}

type failStep struct {
	Sets int
	Reps string
}

func parseFailSequence(s string) []failStep {
	parts := strings.Split(s, "->")
	var steps []failStep
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// Expecting "Sets x Reps", e.g. "5x3" or "5 x 3"
		sub := strings.Split(strings.ToLower(part), "x")
		if len(sub) == 2 {
			sets, _ := strconv.Atoi(strings.TrimSpace(sub[0]))
			reps := strings.TrimSpace(sub[1])
			if sets > 0 && reps != "" {
				steps = append(steps, failStep{Sets: sets, Reps: reps})
			}
		}
	}
	return steps
}

func roundToPrecision(val float64, precision float64) float64 {
	if precision <= 0 {
		return val
	}
	ratio := val / precision
	var rounded int
	if ratio >= 0 {
		rounded = int(ratio + 0.5)
	} else {
		rounded = int(ratio - 0.5)
	}
	return float64(rounded) * precision
}
