package progressionstates

import (
	"context"
	"strings"
	"testing"
)

type fakeRepo struct {
	userOwnsWorkflowFunc       func(ctx context.Context, userID, workflowID int) (bool, error)
	listWorkflowBlocksFunc     func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error)
	listProgressionStatesFunc  func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error)
	listLatestLogsByBlockFunc  func(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error)
	listCompletedLogsByBlockFn func(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error)
	upsertProgressionStateFunc func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error)
}

func (f *fakeRepo) UserOwnsWorkflow(ctx context.Context, userID, workflowID int) (bool, error) {
	return f.userOwnsWorkflowFunc(ctx, userID, workflowID)
}

func (f *fakeRepo) ListWorkflowBlocks(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
	return f.listWorkflowBlocksFunc(ctx, workflowID)
}

func (f *fakeRepo) ListProgressionStates(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
	return f.listProgressionStatesFunc(ctx, userID, workflowID)
}

func (f *fakeRepo) ListLatestCompletedLogsByBlock(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error) {
	if f.listLatestLogsByBlockFunc == nil {
		return nil, nil
	}
	return f.listLatestLogsByBlockFunc(ctx, userID, workflowID)
}

func (f *fakeRepo) ListCompletedLogsByBlock(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error) {
	if f.listCompletedLogsByBlockFn == nil {
		return nil, nil
	}
	return f.listCompletedLogsByBlockFn(ctx, userID, workflowID)
}

func (f *fakeRepo) UpsertProgressionState(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
	return f.upsertProgressionStateFunc(ctx, in)
}

func TestApplySessionProgression_LinearIncrease(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"sets":             3,
						"reps":             "5",
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  21,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 1, ActualReps: "5", ActualRPE: "8", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 2, ActualReps: "5", ActualRPE: "8", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 3, ActualReps: "5", ActualRPE: "8.5", ActualLoad: "100 kg"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.StateType != StateTypeLinear {
		t.Fatalf("expected linear state, got %q", gotState.StateType)
	}
	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected increase outcome, got %q", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "102.5 kg" {
		t.Fatalf("expected suggested load 102.5 kg, got %q", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_WaveReduce(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           14,
					NodeTypeSlug: "wave",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Bench Press",
						"active_week":      2.0,
						"week_1_reps":      "5/5/5+",
						"week_1_intensity": "65/70/75",
						"week_2_reps":      "3/3/3+",
						"week_2_intensity": "70/75/80",
						"week_3_reps":      "5/3/1+",
						"week_3_intensity": "75/80/85",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  22,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 1, PrescribedRPE: "8", ActualRPE: "8.5"},
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 2, PrescribedRPE: "8", ActualRPE: "9"},
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 3, PrescribedRPE: "9", ActualRPE: "10"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.StateType != StateTypeWave {
		t.Fatalf("expected wave state, got %q", gotState.StateType)
	}
	if gotState.Outcome != OutcomeReduce {
		t.Fatalf("expected reduce outcome, got %q", gotState.Outcome)
	}
	if gotState.SuggestedWeek != 2 {
		t.Fatalf("expected to repeat week 2, got %d", gotState.SuggestedWeek)
	}
	if gotState.SuggestedIntensityOffset != "-2.5" {
		t.Fatalf("expected suggested intensity offset -2.5, got %q", gotState.SuggestedIntensityOffset)
	}
}

func TestApplySessionProgression_WaveInfersCurrentWeekFromLogsWhenStateIsMissing(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           14,
					NodeTypeSlug: "wave",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Bench Press",
						"active_week":      1.0,
						"week_1_reps":      "5/5/5+",
						"week_1_intensity": "65/70/75",
						"week_1_rpe":       "7/7/8",
						"week_2_reps":      "3/3/3+",
						"week_2_intensity": "70/75/80",
						"week_2_rpe":       "7/8/8.5",
						"week_3_reps":      "5/3/1+",
						"week_3_intensity": "75/80/85",
						"week_3_rpe":       "8/8.5/9",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  23,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 1, PrescribedReps: "3", PrescribedIntensity: "70", PrescribedRPE: "7", ActualRPE: "7.5"},
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 2, PrescribedReps: "3", PrescribedIntensity: "75", PrescribedRPE: "8", ActualRPE: "8"},
			{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 3, PrescribedReps: "3+", PrescribedIntensity: "80", PrescribedRPE: "8.5", ActualRPE: "8.5"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.CurrentWeek != 2 {
		t.Fatalf("expected inferred current week 2, got %d", gotState.CurrentWeek)
	}
	if gotState.SuggestedWeek != 3 {
		t.Fatalf("expected suggested week 3, got %d", gotState.SuggestedWeek)
	}
	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected increase outcome, got %q", gotState.Outcome)
	}
}

func TestListProgressionStates_RebuildsMissingWaveStateFromHistory(t *testing.T) {
	ctx := context.Background()

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           14,
					NodeTypeSlug: "wave",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Upper Push",
						"active_week":      1.0,
						"week_1_reps":      "5/5/5+",
						"week_1_intensity": "65/70/75",
						"week_1_rpe":       "7/7/8",
						"week_2_reps":      "3/3/3+",
						"week_2_intensity": "70/75/80",
						"week_2_rpe":       "7/8/8.5",
						"week_3_reps":      "5/3/1+",
						"week_3_intensity": "75/80/85",
						"week_3_rpe":       "8/8.5/9",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		listLatestLogsByBlockFunc: func(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error) {
			return []HistoricalCompletedSetLog{
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 1, PrescribedReps: "3", PrescribedIntensity: "70", PrescribedRPE: "7", ActualRPE: "7.5"}},
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 2, PrescribedReps: "3", PrescribedIntensity: "75", PrescribedRPE: "8", ActualRPE: "8"}},
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 3, PrescribedReps: "3+", PrescribedIntensity: "80", PrescribedRPE: "8.5", ActualRPE: "8.5"}},
			}, nil
		},
		listCompletedLogsByBlockFn: func(ctx context.Context, userID, workflowID int) ([]HistoricalCompletedSetLog, error) {
			return []HistoricalCompletedSetLog{
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 1, PrescribedReps: "3", PrescribedIntensity: "70", PrescribedRPE: "7", ActualReps: "3", ActualLoad: "30 kg", ActualRPE: "7.5"}},
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 2, PrescribedReps: "3", PrescribedIntensity: "75", PrescribedRPE: "8", ActualReps: "3", ActualLoad: "32.5 kg", ActualRPE: "8"}},
				{SessionID: 31, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 3, PrescribedReps: "3+", PrescribedIntensity: "80", PrescribedRPE: "8.5", ActualReps: "5", ActualLoad: "35 kg", ActualRPE: "8.5"}},
				{SessionID: 27, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 1, PrescribedReps: "5", PrescribedIntensity: "65", PrescribedRPE: "7", ActualReps: "5", ActualLoad: "25 kg", ActualRPE: "7"}},
				{SessionID: 27, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 2, PrescribedReps: "5", PrescribedIntensity: "70", PrescribedRPE: "7", ActualReps: "5", ActualLoad: "27.5 kg", ActualRPE: "7.5"}},
				{SessionID: 27, CompletedSetLog: CompletedSetLog{WorkflowBlockID: intPtr(14), Completed: true, SetIndex: 3, PrescribedReps: "5+", PrescribedIntensity: "75", PrescribedRPE: "8", ActualReps: "8", ActualLoad: "30 kg", ActualRPE: "8"}},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)
	states, err := service.ListProgressionStates(ctx, ListProgressionStatesInput{
		UserID:     2,
		WorkflowID: 9,
	})
	if err != nil {
		t.Fatalf("ListProgressionStates returned error: %v", err)
	}

	if len(states) != 1 {
		t.Fatalf("expected 1 synthesized state, got %d", len(states))
	}
	if states[0].CurrentWeek != 2 {
		t.Fatalf("expected synthesized current week 2, got %d", states[0].CurrentWeek)
	}
	if states[0].SuggestedWeek != 3 {
		t.Fatalf("expected synthesized suggested week 3, got %d", states[0].SuggestedWeek)
	}
	if states[0].WorkflowBlockID != 14 {
		t.Fatalf("expected workflow block id 14, got %d", states[0].WorkflowBlockID)
	}
	weekHistory, ok := states[0].Metadata["week_history"].([]map[string]any)
	if !ok {
		raw, ok := states[0].Metadata["week_history"].([]any)
		if !ok || len(raw) != 2 {
			t.Fatalf("expected 2 week history entries, got %#v", states[0].Metadata["week_history"])
		}
		return
	}
	if len(weekHistory) != 2 {
		t.Fatalf("expected 2 week history entries, got %d", len(weekHistory))
	}
}

func TestApplySessionProgression_CreatesSkillStateWithoutSkillLogs(t *testing.T) {
	ctx := context.Background()
	states := make([]UpsertProgressionStateInput, 0, 2)

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           2628,
					NodeTypeSlug: "section",
					Position:     0,
					Data:         map[string]any{"title": "Day 1"},
				},
				{
					ID:           2629,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"sets":             3,
						"reps":             "5",
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
				{
					ID:           2631,
					NodeTypeSlug: "exercise",
					Position:     2,
					Data: map[string]any{
						"exercise_name": "Crow Pose Practice",
						"sets":          3,
						"reps":          "20-30s",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			states = append(states, in)
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     39,
		WorkflowID: 55,
		SessionID:  17,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(2629), Completed: true, SetIndex: 1, ActualReps: "5", ActualRPE: "8", ActualRIR: "2", ActualLoad: "100 kg"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}
	if len(states) != 2 {
		t.Fatalf("expected 2 states (linear + skill), got %d", len(states))
	}

	var foundSkill bool
	for _, state := range states {
		if state.StateType != StateTypeSkill {
			continue
		}
		foundSkill = true
		if state.Outcome != OutcomeMaintain {
			t.Fatalf("expected skill maintain outcome without logs, got %q", state.Outcome)
		}
		if state.LastLogCount != 0 {
			t.Fatalf("expected skill log count 0, got %d", state.LastLogCount)
		}
	}
	if !foundSkill {
		t.Fatal("expected skill progression state to be created")
	}
}

func TestApplySessionProgression_LinearFailSequence(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"fail_sequence":    "5x3 -> 6x2 -> 10x1",
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User fails: only logs 2 reps in the last set (needs 3 reps per set at step index 0: 5x3)
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  21,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 1, ActualReps: "3", ActualRPE: "9", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 2, ActualReps: "3", ActualRPE: "9", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 3, ActualReps: "3", ActualRPE: "9", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 4, ActualReps: "3", ActualRPE: "9", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 5, ActualReps: "2", ActualRPE: "10", ActualLoad: "100 kg"}, // failed set
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.Outcome != OutcomeReduce {
		t.Fatalf("expected reduce outcome due to failure, got %q", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "100 kg" {
		t.Fatalf("expected suggested load 100 kg (no decrease for transition), got %q", gotState.SuggestedLoad)
	}
	if index := gotState.Metadata["current_sequence_index"].(int); index != 1 {
		t.Fatalf("expected current_sequence_index to transition to 1, got %d", index)
	}
}

func TestApplySessionProgression_LinearFailSequenceReset(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"fail_sequence":    "5x3 -> 6x2 -> 10x1",
						"reset_percent":    0.80, // reset to 80%
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			// Simulate being at index 2 (10x1) currently
			return []ProgressionState{
				{
					WorkflowBlockID: 11,
					BlockKey:        "::linear_progression::squat::1",
					StateType:       StateTypeLinear,
					CurrentLoad:     "100 kg",
					SuggestedLoad:   "100 kg",
					Metadata: map[string]any{
						"current_sequence_index": 2, // 10x1
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User fails at 10x1 (only completes 9 sets)
	var logs []CompletedSetLog
	for i := 1; i <= 9; i++ {
		logs = append(logs, CompletedSetLog{
			WorkflowBlockID: intPtr(11),
			Completed:       true,
			SetIndex:        i,
			ActualReps:      "1",
			ActualRPE:       "9.5",
			ActualLoad:      "100 kg",
		})
	}

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  21,
		Logs:       logs,
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.Outcome != OutcomeReduce {
		t.Fatalf("expected reduce outcome, got %q", gotState.Outcome)
	}
	// 100 * 0.8 = 80
	if gotState.SuggestedLoad != "80 kg" {
		t.Fatalf("expected suggested load 80 kg (reset to 80%%), got %q", gotState.SuggestedLoad)
	}
	if index := gotState.Metadata["current_sequence_index"].(int); index != 0 {
		t.Fatalf("expected current_sequence_index to reset to 0, got %d", index)
	}
}

func TestApplySessionProgression_LinearRounding(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":      "Squat",
						"rounding_precision": 2.5, // round to nearest 2.5 kg/lb
						"start_load":         100.0,
						"load_unit":          "kg",
						"increment":          2.4, // increment is 2.4, but rounding to 2.5 means suggestions should be 102.5
						"progression_rule":   "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  21,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 1, ActualReps: "5", ActualRPE: "8", ActualLoad: "100.0 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 2, ActualReps: "5", ActualRPE: "8", ActualLoad: "100.0 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 3, ActualReps: "5", ActualRPE: "8", ActualLoad: "100.0 kg"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.SuggestedLoad != "102.5 kg" {
		t.Fatalf("expected suggested load 102.5 kg (rounded from 102.4), got %q", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_LinearDeload(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"deload_weeks":     4,    // trigger deload every 4 sessions
						"deload_percent":   0.90, // deload to 90%
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			// Simulate being at session_count = 3 (so this next increase is the 4th, triggering deload!)
			return []ProgressionState{
				{
					WorkflowBlockID: 11,
					BlockKey:        "::linear_progression::squat::1",
					StateType:       StateTypeLinear,
					CurrentLoad:     "100 kg",
					SuggestedLoad:   "100 kg",
					Metadata: map[string]any{
						"session_count": 3,
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     2,
		WorkflowID: 9,
		SessionID:  21,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 1, ActualReps: "5", ActualRPE: "8", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 2, ActualReps: "5", ActualRPE: "8", ActualLoad: "100 kg"},
			{WorkflowBlockID: intPtr(11), Completed: true, SetIndex: 3, ActualReps: "5", ActualRPE: "8", ActualLoad: "100 kg"},
		},
	})
	if err != nil {
		t.Fatalf("ApplySessionProgression returned error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected increase outcome, got %q", gotState.Outcome)
	}
	// 100 * 0.9 = 90
	if gotState.SuggestedLoad != "90 kg" {
		t.Fatalf("expected suggested load 90 kg (90%% deload), got %q", gotState.SuggestedLoad)
	}
	if count := gotState.Metadata["session_count"].(int); count != 4 {
		t.Fatalf("expected session_count to increment to 4, got %d", count)
	}
}

func intPtr(value int) *int {
	return &value
}

func TestListProgressionStates_SynchronizesWithUpdatedBlockConfig(t *testing.T) {
	ctx := context.Background()

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"sets":             5,
						"reps":             "3",
						"fail_sequence":    "5x3 -> 6x2",
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					ID:              1,
					UserID:          2,
					WorkflowID:      9,
					WorkflowBlockID: 11,
					BlockKey:        "::linear_progression::squat::1",
					NodeTypeSlug:    "linear_progression",
					StateType:       StateTypeLinear,
					Metadata: map[string]any{
						"fail_sequence":          "3x5 -> 5x3 -> 6x2",
						"current_sequence_index": 0,
						"sets_planned":           3,
						"reps_planned":           "5",
						"target_reps_lower":      5.0,
						"increment":              2.5,
						"load_unit":              "kg",
						"progression_rule":       "add_each_session",
					},
				},
			}, nil
		},
	}

	service := NewService(repo)

	states, err := service.ListProgressionStates(ctx, ListProgressionStatesInput{
		UserID:     2,
		WorkflowID: 9,
	})
	if err != nil {
		t.Fatalf("ListProgressionStates returned error: %v", err)
	}

	if len(states) != 1 {
		t.Fatalf("expected 1 progression state, got %d", len(states))
	}

	state := states[0]
	if seq := asString(state.Metadata["fail_sequence"]); seq != "5x3 -> 6x2" {
		t.Fatalf("expected fail_sequence to sync to \"5x3 -> 6x2\", got %q", seq)
	}
	if sets := intOrDefault(state.Metadata["sets_planned"], 0); sets != 5 {
		t.Fatalf("expected sets_planned to sync to 5, got %d", sets)
	}
	if reps := asString(state.Metadata["reps_planned"]); reps != "3" {
		t.Fatalf("expected reps_planned to sync to \"3\", got %q", reps)
	}
}

func TestListProgressionStates_SynchronizesDirectSetsReps(t *testing.T) {
	ctx := context.Background()

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           11,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name":    "Squat",
						"sets":             5,
						"reps":             "3",
						"fail_sequence":    "",
						"start_load":       100.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "add_each_session",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					ID:              1,
					UserID:          2,
					WorkflowID:      9,
					WorkflowBlockID: 11,
					BlockKey:        "::linear_progression::squat::1",
					NodeTypeSlug:    "linear_progression",
					StateType:       StateTypeLinear,
					Metadata: map[string]any{
						"fail_sequence":     "",
						"sets_planned":      3,
						"reps_planned":      "5",
						"target_reps_lower": 5.0,
						"increment":         2.5,
						"load_unit":         "kg",
						"progression_rule":  "add_each_session",
					},
				},
			}, nil
		},
	}

	service := NewService(repo)

	states, err := service.ListProgressionStates(ctx, ListProgressionStatesInput{
		UserID:     2,
		WorkflowID: 9,
	})
	if err != nil {
		t.Fatalf("ListProgressionStates returned error: %v", err)
	}

	if len(states) != 1 {
		t.Fatalf("expected 1 progression state, got %d", len(states))
	}

	state := states[0]
	if sets := intOrDefault(state.Metadata["sets_planned"], 0); sets != 5 {
		t.Fatalf("expected sets_planned to sync to 5, got %d", sets)
	}
	if reps := asString(state.Metadata["reps_planned"]); reps != "3" {
		t.Fatalf("expected reps_planned to sync to \"3\", got %q", reps)
	}
}

func TestApplySession_ExerciseWithLinearProgressionObject(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           15,
					NodeTypeSlug: "exercise",
					Position:     0,
					Data: map[string]any{
						"exercise_name": "Bench Press",
						"sets":          3,
						"reps":          "5",
						"load_value":    80.0,
						"load_unit":     "kg",
						"progression": map[string]any{
							"type":      "linear",
							"increment": 2.5,
							"rule":      "add_each_session",
						},
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  10,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 1, PrescribedReps: "5", PrescribedLoad: "80 kg", ActualReps: "5", ActualLoad: "80 kg", ActualRPE: "8"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 2, PrescribedReps: "5", PrescribedLoad: "80 kg", ActualReps: "5", ActualLoad: "80 kg", ActualRPE: "8"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 3, PrescribedReps: "5", PrescribedLoad: "80 kg", ActualReps: "5", ActualLoad: "80 kg", ActualRPE: "8.5"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.StateType != StateTypeLinear {
		t.Fatalf("expected linear state, got %q", gotState.StateType)
	}
	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease, got %s (summary: %s)", gotState.Outcome, gotState.Summary)
	}
	if gotState.SuggestedLoad != "82.5 kg" {
		t.Fatalf("expected SuggestedLoad 82.5 kg, got %s", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_DeloadPreservesBaseline(t *testing.T) {
	ctx := context.Background()

	var gotState UpsertProgressionStateInput
	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           15,
					Position:     0,
					NodeTypeSlug: "linear_progression",
					Data: map[string]any{
						"exercise_name": "Back Squat",
						"sets":          3,
						"reps":          "5",
						"increment":     2.5,
						"load_unit":     "kg",
					},
				},
				{
					ID:           16,
					Position:     1,
					NodeTypeSlug: "deload",
					Data: map[string]any{
						"title":     "Recovery Protocol",
						"is_active": true,
						"strategy":  "volume",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					WorkflowBlockID: 15,
					BlockKey:        "::linear_progression::back-squat::1",
					CurrentLoad:     "100 kg",
					SuggestedLoad:   "102.5 kg",
					Outcome:         OutcomeIncrease,
					Metadata: map[string]any{
						"session_count": 4,
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// In deload, user lifts fewer reps / lighter load or takes it easy
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  20,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 1, PrescribedReps: "5", PrescribedLoad: "80 kg", ActualReps: "4", ActualLoad: "80 kg", ActualRPE: "6"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 2, PrescribedReps: "5", PrescribedLoad: "80 kg", ActualReps: "4", ActualLoad: "80 kg", ActualRPE: "6"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeMaintain {
		t.Fatalf("expected OutcomeMaintain during deload, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "102.5 kg" {
		t.Fatalf("expected baseline 102.5 kg preserved, got %s", gotState.SuggestedLoad)
	}
	if isDeload, ok := gotState.Metadata["is_deload"].(bool); !ok || !isDeload {
		t.Fatalf("expected is_deload true in metadata, got %v", gotState.Metadata["is_deload"])
	}
}

func TestApplySessionProgression_DoubleProgressionAdvanceReps(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           10,
					Position:     0,
					NodeTypeSlug: "exercise",
					Data: map[string]any{
						"exercise_name": "Bodyweight Pull-Up",
						"sets":          3,
						"reps":          "5-8",
						"load_value":    0.0,
						"load_unit":     "kg",
						"progression": map[string]any{
							"type":      "double",
							"min_reps":  5,
							"max_reps":  8,
							"increment": 2.5,
						},
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 5 reps across all 3 sets at 0 kg
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  5,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(10), Completed: true, SetIndex: 1, ActualReps: "5", ActualLoad: "0 kg"},
			{WorkflowBlockID: intPtr(10), Completed: true, SetIndex: 2, ActualReps: "5", ActualLoad: "0 kg"},
			{WorkflowBlockID: intPtr(10), Completed: true, SetIndex: 3, ActualReps: "5", ActualLoad: "0 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeMaintain {
		t.Fatalf("expected OutcomeMaintain for double progression mid-range, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "0 kg" {
		t.Fatalf("expected 0 kg maintained, got %s", gotState.SuggestedLoad)
	}
	// Next rep target should advance from 5 to 6
	if targetReps, ok := gotState.Metadata["target_reps"].(int); !ok || targetReps != 6 {
		t.Fatalf("expected next target_reps 6, got %v", gotState.Metadata["target_reps"])
	}
}

func TestApplySessionProgression_SupersetDoubleProgression(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           20,
					Position:     0,
					NodeTypeSlug: "superset",
					Data: map[string]any{
						"exercise_a_name":    "Pull-Up (Pronated Grip)",
						"exercise_b_name":    "Barbell Squat",
						"sets":               3,
						"reps_a":             "5-8",
						"reps_b":             "5-8",
						"progression_type_a": "double",
						"progression_type_b": "double",
						"min_reps_a":         5,
						"max_reps_a":         8,
						"min_reps_b":         5,
						"max_reps_b":         8,
						"start_load_a":       0.0,
						"start_load_b":       35.0,
						"increment_a":        2.5,
						"increment_b":        2.5,
						"load_unit_a":        "kg",
						"load_unit_b":        "kg",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logs 5 reps for Pull-Up (0 kg) and 5 reps for Barbell Squat (35 kg) across 3 sets
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  8,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 1, ActualReps: "5/5", ActualLoad: "0/35 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 2, ActualReps: "5/5", ActualLoad: "0/35 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 3, ActualReps: "5/5", ActualLoad: "0/35 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.NodeTypeSlug != "superset" {
		t.Fatalf("expected node_type_slug superset, got %s", gotState.NodeTypeSlug)
	}
	if gotState.Outcome != OutcomeMaintain {
		t.Fatalf("expected OutcomeMaintain, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "0 kg / 35 kg" {
		t.Fatalf("expected '0 kg / 35 kg', got '%s'", gotState.SuggestedLoad)
	}
	if gotState.Metadata["suggested_reps_a"] != "6" {
		t.Fatalf("expected suggested_reps_a to be '6', got %v", gotState.Metadata["suggested_reps_a"])
	}
	if gotState.Metadata["suggested_reps_b"] != "6" {
		t.Fatalf("expected suggested_reps_b to be '6', got %v", gotState.Metadata["suggested_reps_b"])
	}
	if gotState.Metadata["suggested_load_b"] != "35 kg" {
		t.Fatalf("expected suggested_load_b to be '35 kg', got %v", gotState.Metadata["suggested_load_b"])
	}
}

func TestApplySessionProgression_SupersetDoubleProgressionTopHitsIncrement(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           20,
					Position:     0,
					NodeTypeSlug: "superset",
					Data: map[string]any{
						"exercise_a_name":    "Pull-Up (Pronated Grip)",
						"exercise_b_name":    "Barbell Squat",
						"sets":               3,
						"reps_a":             "5-8",
						"reps_b":             "5-8",
						"progression_type_a": "double",
						"progression_type_b": "double",
						"min_reps_a":         5,
						"max_reps_a":         8,
						"min_reps_b":         5,
						"max_reps_b":         8,
						"start_load_a":       0.0,
						"start_load_b":       35.0,
						"increment_a":        2.5,
						"increment_b":        2.5,
						"load_unit_a":        "kg",
						"load_unit_b":        "kg",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User completes all 3 sets hitting 8 reps (max) on Barbell Squat with 35 kg!
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  9,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 1, ActualReps: "6/8", ActualLoad: "0/35 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 2, ActualReps: "6/8", ActualLoad: "0/35 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 3, ActualReps: "6/8", ActualLoad: "0/35 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease when Squat hit 8 reps, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "0 kg / 37.5 kg" {
		t.Fatalf("expected '0 kg / 37.5 kg', got '%s'", gotState.SuggestedLoad)
	}
	if gotState.Metadata["suggested_reps_a"] != "7" {
		t.Fatalf("expected suggested_reps_a to be '7', got %v", gotState.Metadata["suggested_reps_a"])
	}
	if gotState.Metadata["suggested_reps_b"] != "5" {
		t.Fatalf("expected suggested_reps_b to reset to '5' after load bump, got %v", gotState.Metadata["suggested_reps_b"])
	}
	if gotState.Metadata["suggested_load_b"] != "37.5 kg" {
		t.Fatalf("expected suggested_load_b to be '37.5 kg', got %v", gotState.Metadata["suggested_load_b"])
	}
}

func TestApplySessionProgression_LinearRepRange_MaintainWhenUnderCeiling(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           15,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name": "Incline Dumbbell Press",
						"sets":          3,
						"reps":          "5-8",
						"start_load":    20.0,
						"load_unit":     "kg",
						"increment":     2.0,
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 5 reps (minimum of 5-8 range) across 3 sets
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  10,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 1, ActualReps: "5", ActualLoad: "20 kg"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 2, ActualReps: "5", ActualLoad: "20 kg"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 3, ActualReps: "5", ActualLoad: "20 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeMaintain {
		t.Fatalf("expected OutcomeMaintain when under ceiling (5 reps on 5-8 target), got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "20 kg" {
		t.Fatalf("expected 20 kg maintained, got %s", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_LinearRepRange_IncreaseWhenHittingCeiling(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           15,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name": "Incline Dumbbell Press",
						"sets":          3,
						"reps":          "5-8",
						"start_load":    20.0,
						"load_unit":     "kg",
						"increment":     2.0,
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 8 reps (ceiling of 5-8 range) across all 3 sets
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  11,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 1, ActualReps: "8", ActualLoad: "20 kg"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 2, ActualReps: "8", ActualLoad: "20 kg"},
			{WorkflowBlockID: intPtr(15), Completed: true, SetIndex: 3, ActualReps: "8", ActualLoad: "20 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease when hitting ceiling of 8 reps, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "22 kg" {
		t.Fatalf("expected 22 kg (+2.0 kg increment), got %s", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_GZCLP_AMRAP_Success(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           16,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name": "Overhead Press",
						"fail_sequence": "5x3+ -> 6x2+ -> 10x1+",
						"start_load":    40.0,
						"load_unit":     "kg",
						"increment":     2.5,
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged sets: 3, 3, 3, 3, and 6 on the AMRAP set
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  12,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(16), Completed: true, SetIndex: 1, ActualReps: "3", ActualLoad: "40 kg"},
			{WorkflowBlockID: intPtr(16), Completed: true, SetIndex: 2, ActualReps: "3", ActualLoad: "40 kg"},
			{WorkflowBlockID: intPtr(16), Completed: true, SetIndex: 3, ActualReps: "3", ActualLoad: "40 kg"},
			{WorkflowBlockID: intPtr(16), Completed: true, SetIndex: 4, ActualReps: "3", ActualLoad: "40 kg"},
			{WorkflowBlockID: intPtr(16), Completed: true, SetIndex: 5, ActualReps: "6", ActualLoad: "40 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease on AMRAP success, got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "42.5 kg" {
		t.Fatalf("expected 42.5 kg (+2.5 kg), got %s", gotState.SuggestedLoad)
	}
	if !strings.Contains(gotState.Summary, "Hit 6 reps on the AMRAP set") {
		t.Fatalf("expected summary to mention 6 reps on AMRAP, got %s", gotState.Summary)
	}
}

func TestApplySessionProgression_Superset_Dips5RepsMaintainsLoad(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           17,
					NodeTypeSlug: "superset",
					Position:     0,
					Data: map[string]any{
						"exercise_a_name":    "Parallel Bar Dips",
						"exercise_b_name":    "Romanian Deadlift (RDL)",
						"sets":               3,
						"reps_a":             "5-8",
						"reps_b":             "5-8",
						"min_reps_a":         5,
						"max_reps_a":         8,
						"min_reps_b":         5,
						"max_reps_b":         8,
						"start_load_a":       2.0,
						"start_load_b":       32.0,
						"increment_a":        2.5,
						"increment_b":        2.5,
						"load_unit_a":        "kg",
						"load_unit_b":        "kg",
						"progression_type_a": "double",
						"progression_type_b": "double",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 5 reps for Dips and 5 reps for RDL in all 3 sets
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  13,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(17), Completed: true, SetIndex: 1, ActualReps: "5/5", ActualLoad: "2/32 kg"},
			{WorkflowBlockID: intPtr(17), Completed: true, SetIndex: 2, ActualReps: "5/5", ActualLoad: "2/32 kg"},
			{WorkflowBlockID: intPtr(17), Completed: true, SetIndex: 3, ActualReps: "5/5", ActualLoad: "2/32 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeMaintain {
		t.Fatalf("expected OutcomeMaintain when both exercises hit 5 reps (under ceiling of 8), got %s", gotState.Outcome)
	}
	if gotState.SuggestedLoad != "2 kg / 32 kg" {
		t.Fatalf("expected '2 kg / 32 kg' maintained, got '%s'", gotState.SuggestedLoad)
	}
	if gotState.Metadata["suggested_reps_a"] != "6" {
		t.Fatalf("expected suggested_reps_a to advance to '6', got %v", gotState.Metadata["suggested_reps_a"])
	}
	if gotState.Metadata["suggested_reps_b"] != "6" {
		t.Fatalf("expected suggested_reps_b to advance to '6', got %v", gotState.Metadata["suggested_reps_b"])
	}
}

func TestApplySessionProgression_ProgressesFromActualLoggedLoad(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           18,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name": "Overhead Press",
						"sets":          3,
						"reps":          "5",
						"start_load":    0.0, // initial config was 0 kg
						"load_unit":     "kg",
						"increment":     2.5,
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 5 kg instead of 0 kg, and completed all 5 reps
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  14,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(18), Completed: true, SetIndex: 1, ActualReps: "5", ActualLoad: "5 kg"},
			{WorkflowBlockID: intPtr(18), Completed: true, SetIndex: 2, ActualReps: "5", ActualLoad: "5 kg"},
			{WorkflowBlockID: intPtr(18), Completed: true, SetIndex: 3, ActualReps: "5", ActualLoad: "5 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease, got %s (summary: %s)", gotState.Outcome, gotState.Summary)
	}
	// Progression MUST be based on the 5 kg logged, so next session is 5 + 2.5 = 7.5 kg
	if gotState.SuggestedLoad != "7.5 kg" {
		t.Fatalf("expected suggested load to be 7.5 kg (5 kg + 2.5 kg), got %s", gotState.SuggestedLoad)
	}
}

func TestApplySessionProgression_Superset_ProgressesFromActualLoggedLoad(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           19,
					NodeTypeSlug: "superset",
					Position:     0,
					Data: map[string]any{
						"exercise_a_name":    "Parallel Bar Dips",
						"exercise_b_name":    "Romanian Deadlift (RDL)",
						"sets":               3,
						"reps_a":             "5-8",
						"reps_b":             "5-8",
						"min_reps_a":         5,
						"max_reps_a":         8,
						"min_reps_b":         5,
						"max_reps_b":         8,
						"start_load_a":       0.0, // Configured as 0 kg
						"start_load_b":       30.0,
						"increment_a":        2.5,
						"increment_b":        2.5,
						"load_unit_a":        "kg",
						"load_unit_b":        "kg",
						"progression_type_a": "double",
						"progression_type_b": "double",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return nil, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User logged 5 kg on Dips (instead of 0) and hit the ceiling of 8 reps!
	// RDL logged 30 kg and hit 5 reps (under ceiling).
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  15,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(19), Completed: true, SetIndex: 1, ActualReps: "8/5", ActualLoad: "5/30 kg"},
			{WorkflowBlockID: intPtr(19), Completed: true, SetIndex: 2, ActualReps: "8/5", ActualLoad: "5/30 kg"},
			{WorkflowBlockID: intPtr(19), Completed: true, SetIndex: 3, ActualReps: "8/5", ActualLoad: "5/30 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Dips hit 8 reps at 5 kg with +2.5 kg increment -> Suggested Load A must be 7.5 kg!
	if gotState.Metadata["suggested_load_a"] != "7.5 kg" {
		t.Fatalf("expected suggested_load_a to be '7.5 kg' (5 kg + 2.5 kg), got %v", gotState.Metadata["suggested_load_a"])
	}
	// RDL hit 5 reps at 30 kg -> Suggested Load B must be maintained at 30 kg!
	if gotState.Metadata["suggested_load_b"] != "30 kg" {
		t.Fatalf("expected suggested_load_b to be '30 kg', got %v", gotState.Metadata["suggested_load_b"])
	}
}

func TestApplySessionProgression_GZCLP_Hypertrophy_T1_BounceToBase(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           20,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name":    "Barbell Squat",
						"fail_sequence":    "5x3+ -> 6x2+",
						"bounce_to_base":   true,
						"start_load":       80.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "gzclp_hypertrophy_t1",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					WorkflowBlockID: 20,
					CurrentLoad:     "80 kg",
					SuggestedLoad:   "80 kg",
					Metadata: map[string]any{
						"current_sequence_index": 1, // Currently on 6x2+ rescue step
						"sets_planned":           6,
						"reps_planned":           "2+",
						"bounce_to_base":         true,
						"fail_sequence":          "5x3+ -> 6x2+",
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User succeeds on all 6 sets of 2 reps at 80 kg
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  20,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 1, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 2, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 3, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 4, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 5, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(20), Completed: true, SetIndex: 6, ActualReps: "3", ActualLoad: "80 kg"}, // AMRAP
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease, got %s (summary: %s)", gotState.Outcome, gotState.Summary)
	}
	if gotState.SuggestedLoad != "82.5 kg" {
		t.Fatalf("expected suggested load to be 82.5 kg, got %s", gotState.SuggestedLoad)
	}
	// Under bounce_to_base, sequence index resets to 0 (base step: 5x3+)
	if idx := intOrDefault(gotState.Metadata["current_sequence_index"], -1); idx != 0 {
		t.Fatalf("expected current_sequence_index to reset to 0 (base), got %v", gotState.Metadata["current_sequence_index"])
	}
	if sets := intOrDefault(gotState.Metadata["sets_planned"], -1); sets != 5 {
		t.Fatalf("expected sets_planned to reset to 5, got %v", gotState.Metadata["sets_planned"])
	}
	if reps := asString(gotState.Metadata["reps_planned"]); reps != "3+" {
		t.Fatalf("expected reps_planned to reset to 3+, got %s", reps)
	}
}

func TestApplySessionProgression_GZCLP_Standard_T1_DoesNotBounce(t *testing.T) {
	ctx := context.Background()
	var gotState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           21,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data: map[string]any{
						"exercise_name":    "Barbell Squat",
						"fail_sequence":    "5x3+ -> 6x2+",
						"bounce_to_base":   false,
						"start_load":       80.0,
						"load_unit":        "kg",
						"increment":        2.5,
						"progression_rule": "gzclp_standard_t1",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					WorkflowBlockID: 21,
					CurrentLoad:     "80 kg",
					SuggestedLoad:   "80 kg",
					Metadata: map[string]any{
						"current_sequence_index": 1, // On 6x2+
						"sets_planned":           6,
						"reps_planned":           "2+",
						"bounce_to_base":         false,
						"fail_sequence":          "5x3+ -> 6x2+",
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			gotState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User completes all 6 sets of 2 reps at 80 kg
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  21,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 1, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 2, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 3, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 4, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 5, ActualReps: "2", ActualLoad: "80 kg"},
			{WorkflowBlockID: intPtr(21), Completed: true, SetIndex: 6, ActualReps: "2", ActualLoad: "80 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotState.Outcome != OutcomeIncrease {
		t.Fatalf("expected OutcomeIncrease, got %s (summary: %s)", gotState.Outcome, gotState.Summary)
	}
	if gotState.SuggestedLoad != "82.5 kg" {
		t.Fatalf("expected suggested load to be 82.5 kg, got %s", gotState.SuggestedLoad)
	}
	// Under standard GZCLP, stays on step 1 (6x2+)
	if idx := intOrDefault(gotState.Metadata["current_sequence_index"], -1); idx != 1 {
		t.Fatalf("expected current_sequence_index to remain 1, got %v", gotState.Metadata["current_sequence_index"])
	}
	if sets := intOrDefault(gotState.Metadata["sets_planned"], -1); sets != 6 {
		t.Fatalf("expected sets_planned to remain 6, got %v", gotState.Metadata["sets_planned"])
	}
}

func TestApplySessionProgression_GZCLP_Hypertrophy_T3_CustomProgression(t *testing.T) {
	ctx := context.Background()

	runT3Test := func(t *testing.T, actualReps []string, expectedOutcome string, expectedSuggestedLoad string) {
		var gotState UpsertProgressionStateInput

		repo := &fakeRepo{
			userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
				return true, nil
			},
			listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
				return []workflowBlockConfig{
					{
						ID:           22,
						NodeTypeSlug: "linear_progression",
						Position:     0,
						Data: map[string]any{
							"exercise_name":     "Lat Pulldown",
							"sets":              3,
							"reps":              "15+",
							"start_load":        50.0,
							"load_unit":         "kg",
							"increment":         2.5,
							"progression_rule":  "gzclp_hypertrophy_t3",
							"min_amrap_reps":    20.0,
							"min_total_reps":    50.0,
							"strict_total_reps": true,
						},
					},
				}, nil
			},
			listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
				return []ProgressionState{
					{
						WorkflowBlockID: 22,
						CurrentLoad:     "50 kg",
						SuggestedLoad:   "50 kg",
					},
				}, nil
			},
			upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
				gotState = in
				return ProgressionState{}, nil
			},
		}

		service := NewService(repo)

		var logs []CompletedSetLog
		for i, r := range actualReps {
			logs = append(logs, CompletedSetLog{
				WorkflowBlockID: intPtr(22),
				Completed:       true,
				SetIndex:        i + 1,
				ActualReps:      r,
				ActualLoad:      "50 kg",
			})
		}

		err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
			UserID:     1,
			WorkflowID: 1,
			SessionID:  22,
			Logs:       logs,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if gotState.Outcome != expectedOutcome {
			t.Fatalf("expected outcome %s, got %s (summary: %s)", expectedOutcome, gotState.Outcome, gotState.Summary)
		}
		if gotState.SuggestedLoad != expectedSuggestedLoad {
			t.Fatalf("expected suggested load %s, got %s", expectedSuggestedLoad, gotState.SuggestedLoad)
		}
	}

	t.Run("Fail: AMRAP is 18 (< 20)", func(t *testing.T) {
		// 15 + 15 + 18 = 48 total reps
		runT3Test(t, []string{"15", "15", "18"}, OutcomeMaintain, "50 kg")
	})

	t.Run("Fail: AMRAP is 20, but total is 50 (not > 50)", func(t *testing.T) {
		// 15 + 15 + 20 = 50 total reps
		runT3Test(t, []string{"15", "15", "20"}, OutcomeMaintain, "50 kg")
	})

	t.Run("Pass: AMRAP is 20 and total is 51 (> 50)", func(t *testing.T) {
		// 16 + 15 + 20 = 51 total reps
		runT3Test(t, []string{"16", "15", "20"}, OutcomeIncrease, "52.5 kg")
	})
}

func TestApplySessionProgression_GZCLP_Standard_T3_Requires25AMRAP(t *testing.T) {
	ctx := context.Background()

	runStandardT3Test := func(t *testing.T, actualReps []string, expectedOutcome string, expectedSuggestedLoad string) {
		var gotState UpsertProgressionStateInput

		repo := &fakeRepo{
			userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
				return true, nil
			},
			listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
				return []workflowBlockConfig{
					{
						ID:           23,
						NodeTypeSlug: "linear_progression",
						Position:     0,
						Data: map[string]any{
							"exercise_name":    "Lat Pulldown",
							"sets":             3,
							"reps":             "15+",
							"start_load":       50.0,
							"load_unit":        "kg",
							"increment":        2.5,
							"progression_rule": "gzclp_standard_t3",
						},
					},
				}, nil
			},
			listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
				return []ProgressionState{
					{
						WorkflowBlockID: 23,
						CurrentLoad:     "50 kg",
						SuggestedLoad:   "50 kg",
					},
				}, nil
			},
			upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
				gotState = in
				return ProgressionState{}, nil
			},
		}

		service := NewService(repo)

		var logs []CompletedSetLog
		for i, r := range actualReps {
			logs = append(logs, CompletedSetLog{
				WorkflowBlockID: intPtr(23),
				Completed:       true,
				SetIndex:        i + 1,
				ActualReps:      r,
				ActualLoad:      "50 kg",
			})
		}

		err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
			UserID:     1,
			WorkflowID: 1,
			SessionID:  23,
			Logs:       logs,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if gotState.Outcome != expectedOutcome {
			t.Fatalf("expected outcome %s, got %s (summary: %s)", expectedOutcome, gotState.Outcome, gotState.Summary)
		}
		if gotState.SuggestedLoad != expectedSuggestedLoad {
			t.Fatalf("expected suggested load %s, got %s", expectedSuggestedLoad, gotState.SuggestedLoad)
		}
	}

	t.Run("Standard GZCLP T3: 20 reps on AMRAP maintains (needs 25)", func(t *testing.T) {
		runStandardT3Test(t, []string{"15", "15", "20"}, OutcomeMaintain, "50 kg")
	})

	t.Run("Standard GZCLP T3: 25 reps on AMRAP increases", func(t *testing.T) {
		runStandardT3Test(t, []string{"15", "15", "25"}, OutcomeIncrease, "52.5 kg")
	})
}

func TestApplySessionProgression_EquipmentMaxLoad_LinearGZCLP(t *testing.T) {
	ctx := context.Background()

	blockData := map[string]any{
		"exercise_name":    "Deadlift",
		"sets":             5,
		"reps":             "3+",
		"start_load":       70.0,
		"load_unit":        "kg",
		"increment":        5.0,
		"max_load":         72.0,
		"on_max_load":      "expand_reps",
		"fail_sequence":    "5x3+, 6x2+, 10x1+",
		"progression_rule": "gzclp_standard_t1",
	}

	currentState := &ProgressionState{
		WorkflowBlockID: 101,
		NodeTypeSlug:    "linear_progression",
		CurrentLoad:     "70 kg",
		SuggestedLoad:   "70 kg",
		Metadata: map[string]any{
			"current_sequence_index": 0,
			"sets_planned":           5,
			"reps_planned":           "3+",
			"max_load":               72.0,
			"on_max_load":            "expand_reps",
			"capped":                 false,
		},
	}

	var savedState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           101,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data:         blockData,
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{*currentState}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			savedState = in
			// Update currentState for next session simulation
			currentState = &ProgressionState{
				WorkflowBlockID: in.WorkflowBlockID,
				NodeTypeSlug:    in.NodeTypeSlug,
				Outcome:         in.Outcome,
				CurrentLoad:     in.CurrentLoad,
				SuggestedLoad:   in.SuggestedLoad,
				Metadata:        in.Metadata,
			}
			return *currentState, nil
		},
	}

	service := NewService(repo)

	// Session 1: Lift 70 kg for 5 sets of 3 reps.
	// 70 + 5 = 75 kg > max_load (72 kg), so suggestedLoad should be capped at 72 kg,
	// and target reps for next session should remain base 3+ reps.
	logsSession1 := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		logsSession1[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(101),
			SetIndex:        i,
			PrescribedReps:  "3+",
			PrescribedLoad:  "70 kg",
			ActualReps:      "3",
			ActualLoad:      "70 kg",
			Completed:       true,
		}
	}
	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 1, Logs: logsSession1,
	})
	if err != nil {
		t.Fatalf("session 1 failed: %v", err)
	}
	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "3+" {
		t.Errorf("expected 3+ reps planned for first 72kg session, got %v", savedState.Metadata["reps_planned"])
	}
	if capped, _ := savedState.Metadata["capped"].(bool); !capped {
		t.Errorf("expected capped to be true")
	}

	// Session 2: User lifts 72 kg for 5 sets of 3 reps.
	// Now user completed base reps at maxLoad! Should advance to 4+ reps at 72 kg.
	logsSession2 := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		logsSession2[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(101),
			SetIndex:        i,
			PrescribedReps:  "3+",
			PrescribedLoad:  "72 kg",
			ActualReps:      "3",
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}
	err = service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 2, Logs: logsSession2,
	})
	if err != nil {
		t.Fatalf("session 2 failed: %v", err)
	}
	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "4+" {
		t.Errorf("expected 4+ reps planned, got %v", savedState.Metadata["reps_planned"])
	}

	// Session 3: User lifts 72 kg for 5 sets of 4 reps.
	// Succeeds at 4 reps -> should advance to 5+ reps at 72 kg.
	logsSession3 := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		logsSession3[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(101),
			SetIndex:        i,
			PrescribedReps:  "4+",
			PrescribedLoad:  "72 kg",
			ActualReps:      "4",
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}
	err = service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 3, Logs: logsSession3,
	})
	if err != nil {
		t.Fatalf("session 3 failed: %v", err)
	}
	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "5+" {
		t.Errorf("expected 5+ reps planned, got %v", savedState.Metadata["reps_planned"])
	}

	// Session 4: User attempts 5x5+ at 72 kg but fails set 4 (got 4 reps).
	// Should maintain 72 kg and maintain 5+ target reps for retry.
	logsSession4 := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		reps := "5"
		if i == 3 {
			reps = "4" // missed target
		}
		logsSession4[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(101),
			SetIndex:        i,
			PrescribedReps:  "5+",
			PrescribedLoad:  "72 kg",
			ActualReps:      reps,
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}
	err = service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 4, Logs: logsSession4,
	})
	if err != nil {
		t.Fatalf("session 4 failed: %v", err)
	}
	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "5+" {
		t.Errorf("expected 5+ reps planned retry, got %v", savedState.Metadata["reps_planned"])
	}

	// Session 5: Retries 5x5+ at 72 kg and hits all sets!
	// Should advance to 6+ reps at 72 kg.
	logsSession5 := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		logsSession5[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(101),
			SetIndex:        i,
			PrescribedReps:  "5+",
			PrescribedLoad:  "72 kg",
			ActualReps:      "5",
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}
	err = service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 5, Logs: logsSession5,
	})
	if err != nil {
		t.Fatalf("session 5 failed: %v", err)
	}
	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "6+" {
		t.Errorf("expected 6+ reps planned, got %v", savedState.Metadata["reps_planned"])
	}
}

func TestApplySessionProgression_EquipmentMaxLoad_Maintain(t *testing.T) {
	ctx := context.Background()

	blockData := map[string]any{
		"exercise_name": "Deadlift",
		"sets":          5,
		"reps":          "3+",
		"start_load":    72.0,
		"load_unit":     "kg",
		"increment":     5.0,
		"max_load":      72.0,
		"on_max_load":   "maintain",
	}

	var savedState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           102,
					NodeTypeSlug: "linear_progression",
					Position:     0,
					Data:         blockData,
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					WorkflowBlockID: 102,
					NodeTypeSlug:    "linear_progression",
					CurrentLoad:     "72 kg",
					SuggestedLoad:   "72 kg",
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			savedState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	logs := make([]CompletedSetLog, 5)
	for i := 0; i < 5; i++ {
		logs[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(102),
			SetIndex:        i,
			PrescribedReps:  "3+",
			PrescribedLoad:  "72 kg",
			ActualReps:      "3",
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 1, Logs: logs,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	if savedState.Metadata["reps_planned"] != "3+" {
		t.Errorf("expected 3+ reps maintained, got %v", savedState.Metadata["reps_planned"])
	}
}

func TestApplySessionProgression_EquipmentMaxLoad_DoubleProgression(t *testing.T) {
	ctx := context.Background()

	blockData := map[string]any{
		"exercise_name": "Dumbbell Bench Press",
		"sets":          3,
		"reps":          "5-8",
		"load_value":    72.0,
		"load_unit":     "kg",
		"increment":     2.5,
		"max_load":      72.0,
		"on_max_load":   "expand_reps",
	}

	var savedState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           103,
					NodeTypeSlug: "exercise",
					Position:     0,
					Data:         blockData,
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					WorkflowBlockID: 103,
					NodeTypeSlug:    "exercise",
					StateType:       StateTypeDouble,
					CurrentLoad:     "72 kg",
					SuggestedLoad:   "72 kg",
					Metadata: map[string]any{
						"target_reps": 8,
						"min_reps":    5,
						"max_reps":    8,
						"capped":      true,
						"max_load":    72.0,
						"on_max_load": "expand_reps",
					},
				},
			}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			savedState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	// User completes 3 sets of 8 reps at 72 kg (the max)
	logs := make([]CompletedSetLog, 3)
	for i := 0; i < 3; i++ {
		logs[i] = CompletedSetLog{
			WorkflowBlockID: intPtr(103),
			SetIndex:        i,
			PrescribedReps:  "8",
			PrescribedLoad:  "72 kg",
			ActualReps:      "8",
			ActualLoad:      "72 kg",
			Completed:       true,
		}
	}

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID: 1, WorkflowID: 1, SessionID: 1, Logs: logs,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if savedState.SuggestedLoad != "72 kg" {
		t.Errorf("expected 72 kg, got %s", savedState.SuggestedLoad)
	}
	// Target reps should expand to 9 reps!
	if savedState.Metadata["target_reps"] != 9 {
		t.Errorf("expected target_reps 9, got %v", savedState.Metadata["target_reps"])
	}
}

func TestListProgressionStates_SynchronizesWithMaxLoadPreservesCappedReps(t *testing.T) {
	ctx := context.Background()

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           104,
					NodeTypeSlug: "linear_progression",
					Position:     1,
					Data: map[string]any{
						"exercise_name": "Deadlift",
						"sets":          5,
						"reps":          "3+",
						"fail_sequence": "5x3+, 6x2+",
						"start_load":    72.0,
						"max_load":      72.0,
						"on_max_load":   "expand_reps",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					ID:              1,
					UserID:          1,
					WorkflowID:      1,
					WorkflowBlockID: 104,
					BlockKey:        "::linear_progression::deadlift::1",
					NodeTypeSlug:    "linear_progression",
					StateType:       StateTypeLinear,
					SuggestedLoad:   "72 kg",
					Metadata: map[string]any{
						"fail_sequence":          "5x3+, 6x2+",
						"current_sequence_index": 0,
						"sets_planned":           5,
						"reps_planned":           "5+",
						"capped":                 true,
						"capped_reps":            5,
						"max_load":               72.0,
						"on_max_load":            "expand_reps",
					},
				},
			}, nil
		},
	}

	service := NewService(repo)
	states, err := service.ListProgressionStates(ctx, ListProgressionStatesInput{
		UserID:     1,
		WorkflowID: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(states) != 1 {
		t.Fatalf("expected 1 state, got %d", len(states))
	}

	meta := states[0].Metadata
	if meta["reps_planned"] != "5+" {
		t.Errorf("expected reps_planned to be preserved as 5+, got %v", meta["reps_planned"])
	}
	if meta["capped"] != true {
		t.Errorf("expected capped to be true")
	}
}

func TestApplySessionProgression_SupersetEquipmentMaxLoad_ExpandReps(t *testing.T) {
	ctx := context.Background()
	var savedState UpsertProgressionStateInput

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           205,
					NodeTypeSlug: "superset",
					Position:     0,
					Data: map[string]any{
						"exercise_a_name":    "Ring Push-Up",
						"exercise_b_name":    "Deadlift",
						"sets":               3,
						"reps_a":             "5-8",
						"reps_b":             "3-5",
						"progression_type_a": "double",
						"progression_type_b": "double",
						"min_reps_a":         5,
						"max_reps_a":         8,
						"min_reps_b":         3,
						"max_reps_b":         5,
						"start_load_a":       0.0,
						"start_load_b":       72.0,
						"increment_a":        2.5,
						"increment_b":        5.0,
						"load_unit_a":        "kg",
						"load_unit_b":        "kg",
						"max_load_b":         72.0,
						"on_max_load_b":      "expand_reps",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{}, nil
		},
		upsertProgressionStateFunc: func(ctx context.Context, in UpsertProgressionStateInput) (ProgressionState, error) {
			savedState = in
			return ProgressionState{}, nil
		},
	}

	service := NewService(repo)

	err := service.ApplySessionProgression(ctx, ApplySessionProgressionInput{
		UserID:     1,
		WorkflowID: 1,
		SessionID:  9,
		Logs: []CompletedSetLog{
			{WorkflowBlockID: intPtr(205), Completed: true, SetIndex: 1, ActualReps: "6/5", ActualLoad: "0/72 kg"},
			{WorkflowBlockID: intPtr(205), Completed: true, SetIndex: 2, ActualReps: "6/5", ActualLoad: "0/72 kg"},
			{WorkflowBlockID: intPtr(205), Completed: true, SetIndex: 3, ActualReps: "6/5", ActualLoad: "0/72 kg"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if savedState.Metadata["suggested_load_b"] != "72 kg" {
		t.Fatalf("expected suggested_load_b '72 kg', got %v", savedState.Metadata["suggested_load_b"])
	}
	if savedState.Metadata["suggested_reps_b"] != "6" {
		t.Fatalf("expected suggested_reps_b '6' after hitting 5 reps at max_load_b 72, got %v", savedState.Metadata["suggested_reps_b"])
	}
	exBMeta, ok := savedState.Metadata["exercise_b"].(map[string]any)
	if !ok {
		t.Fatalf("expected exercise_b metadata map")
	}
	if exBMeta["capped"] != true {
		t.Fatalf("expected exercise_b capped=true, got %v", exBMeta["capped"])
	}
	if exBMeta["max_load"] != 72.0 {
		t.Fatalf("expected exercise_b max_load=72, got %v", exBMeta["max_load"])
	}
}

func TestListProgressionStates_SupersetSyncsMaxLoad(t *testing.T) {
	ctx := context.Background()

	repo := &fakeRepo{
		userOwnsWorkflowFunc: func(ctx context.Context, userID, workflowID int) (bool, error) {
			return true, nil
		},
		listWorkflowBlocksFunc: func(ctx context.Context, workflowID int) ([]workflowBlockConfig, error) {
			return []workflowBlockConfig{
				{
					ID:           206,
					NodeTypeSlug: "superset",
					Position:     0,
					Data: map[string]any{
						"exercise_a_name": "Pull-Up",
						"exercise_b_name": "Deadlift",
						"sets":            3,
						"max_load_b":      80.0,
						"on_max_load_b":   "expand_reps",
					},
				},
			}, nil
		},
		listProgressionStatesFunc: func(ctx context.Context, userID, workflowID int) ([]ProgressionState, error) {
			return []ProgressionState{
				{
					ID:              2,
					UserID:          1,
					WorkflowID:      1,
					WorkflowBlockID: 206,
					BlockKey:        "::superset::pull-up-+-deadlift::1",
					NodeTypeSlug:    "superset",
					StateType:       StateTypeSuperset,
					SuggestedLoad:   "0 kg / 72 kg",
					Metadata: map[string]any{
						"suggested_load_a": "0 kg",
						"suggested_load_b": "72 kg",
						"exercise_a": map[string]any{
							"suggested_load": "0 kg",
						},
						"exercise_b": map[string]any{
							"suggested_load": "72 kg",
							"capped":         true,
							"capped_reps":    6,
							"max_load":       72.0,
						},
					},
				},
			}, nil
		},
	}

	service := NewService(repo)
	states, err := service.ListProgressionStates(ctx, ListProgressionStatesInput{UserID: 1, WorkflowID: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(states) != 1 {
		t.Fatalf("expected 1 state, got %d", len(states))
	}
	exBMeta := states[0].Metadata["exercise_b"].(map[string]any)
	if exBMeta["max_load"] != 80.0 {
		t.Fatalf("expected synced exercise_b max_load=80, got %v", exBMeta["max_load"])
	}
	if exBMeta["capped"] != false {
		t.Fatalf("expected exercise_b uncapped when max_load raised to 80, got %v", exBMeta["capped"])
	}
}
