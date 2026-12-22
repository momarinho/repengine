package graph_runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrWorkflowNotFound = errors.New("workflow not found")
	ErrUnauthorized     = errors.New("unauthorized to access workflow")
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// GetWorkflowGraph returns the workflow graph, converting legacy blocks if graph_data is empty.
func (s *Service) GetWorkflowGraph(ctx context.Context, userID, workflowID int) (*WorkflowGraph, error) {
	var ownerID int
	var isPublic bool
	var name, description string
	var rawGraph []byte

	err := s.pool.QueryRow(ctx, `
		SELECT user_id, is_public, name, COALESCE(description, ''), graph_data
		FROM workflows
		WHERE id = $1 AND deleted_at IS NULL
	`, workflowID).Scan(&ownerID, &isPublic, &name, &description, &rawGraph)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkflowNotFound
		}
		return nil, fmt.Errorf("query workflow: %w", err)
	}

	if ownerID != userID && !isPublic {
		return nil, ErrUnauthorized
	}

	if len(rawGraph) > 0 && string(rawGraph) != "null" {
		var graph WorkflowGraph
		if err := json.Unmarshal(rawGraph, &graph); err == nil && len(graph.Nodes) > 0 {
			return &graph, nil
		}
	}

	// If no graph_data, check official Graph v2 presets
	if strings.Contains(name, "Home Gym Barbell + Rings") {
		graph := RecommendedHomeGymGraph()
		if rawJSON, err := json.Marshal(graph); err == nil {
			_, _ = s.pool.Exec(ctx, `UPDATE workflows SET graph_data = $1 WHERE id = $2`, rawJSON, workflowID)
		}
		return graph, nil
	}
	if strings.Contains(name, "GZCLP Home Gym") {
		graph := GzclpHomeGymGraph()
		if rawJSON, err := json.Marshal(graph); err == nil {
			_, _ = s.pool.Exec(ctx, `UPDATE workflows SET graph_data = $1 WHERE id = $2`, rawJSON, workflowID)
		}
		return graph, nil
	}
	if strings.Contains(name, "Rotina Leve Sem Equipamento") {
		graph := GentleKneeFriendlyPTBRGraph()
		if rawJSON, err := json.Marshal(graph); err == nil {
			_, _ = s.pool.Exec(ctx, `UPDATE workflows SET graph_data = $1 WHERE id = $2`, rawJSON, workflowID)
		}
		return graph, nil
	}

	// If no graph_data, load legacy blocks and convert transparently
	rows, err := s.pool.Query(ctx, `
		SELECT id, node_type_slug, position, data
		FROM workflow_blocks
		WHERE workflow_id = $1
		ORDER BY position ASC
	`, workflowID)
	if err != nil {
		return nil, fmt.Errorf("query workflow blocks: %w", err)
	}
	defer rows.Close()

	var blocks []LegacyBlock
	for rows.Next() {
		var b LegacyBlock
		var rawData []byte
		if err := rows.Scan(&b.ID, &b.NodeTypeSlug, &b.Position, &rawData); err != nil {
			return nil, fmt.Errorf("scan block: %w", err)
		}
		if len(rawData) > 0 {
			_ = json.Unmarshal(rawData, &b.Data)
		}
		blocks = append(blocks, b)
	}

	converted := ConvertBlocksToGraph(name, description, blocks)
	return converted, nil
}

// SaveWorkflowGraph validates and persists the workflow graph.
func (s *Service) SaveWorkflowGraph(ctx context.Context, userID, workflowID int, graph *WorkflowGraph) error {
	if err := ValidateGraph(graph); err != nil {
		return fmt.Errorf("graph validation failed: %w", err)
	}

	var ownerID int
	err := s.pool.QueryRow(ctx, `
		SELECT user_id FROM workflows WHERE id = $1 AND deleted_at IS NULL
	`, workflowID).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWorkflowNotFound
		}
		return err
	}
	if ownerID != userID {
		return ErrUnauthorized
	}

	graphJSON, err := json.Marshal(graph)
	if err != nil {
		return fmt.Errorf("marshal graph: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE workflows
		SET graph_data = $1, updated_at = NOW()
		WHERE id = $2 AND user_id = $3
	`, graphJSON, workflowID, userID)
	if err != nil {
		return fmt.Errorf("update workflow graph: %w", err)
	}

	// Bidirectional sync: extract blocks from graph and persist to workflow_blocks
	blocks := ConvertGraphToBlocks(graph)
	if len(blocks) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM workflow_blocks WHERE workflow_id = $1`, workflowID); err != nil {
			return fmt.Errorf("clear workflow blocks: %w", err)
		}

		for i, b := range blocks {
			bDataJSON, err := json.Marshal(b.Data)
			if err != nil {
				bDataJSON = []byte("{}")
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO workflow_blocks (workflow_id, node_type_slug, position, data)
				VALUES ($1, $2, $3, $4)
			`, workflowID, b.NodeTypeSlug, i, bDataJSON)
			if err != nil {
				return fmt.Errorf("sync block to workflow_blocks: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// GetGraphState retrieves progression state for user and workflow, initializing defaults if absent.
func (s *Service) GetGraphState(ctx context.Context, userID, workflowID int) (*GraphState, error) {
	var currentDayID string
	var cycleCount, weekCount int
	var rawVars, rawTMs, rawExStates, rawHistory []byte
	var updatedAt time.Time

	err := s.pool.QueryRow(ctx, `
		SELECT current_day_id, cycle_count, week_count, variables, training_maxes, exercise_states, history, updated_at
		FROM workflow_graph_states
		WHERE user_id = $1 AND workflow_id = $2
	`, userID, workflowID).Scan(
		&currentDayID, &cycleCount, &weekCount, &rawVars, &rawTMs, &rawExStates, &rawHistory, &updatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Initialize default state
			defaultState := &GraphState{
				CurrentDayID:   "day_1",
				CycleCount:     1,
				WeekCount:      1,
				Variables:      make(map[string]any),
				TrainingMaxes:  make(map[string]float64),
				ExerciseStates: make(map[string]ExerciseState),
				History:        make([]map[string]any, 0),
				UpdatedAt:      time.Now(),
			}
			return defaultState, nil
		}
		return nil, fmt.Errorf("query graph state: %w", err)
	}

	state := &GraphState{
		CurrentDayID:   currentDayID,
		CycleCount:     cycleCount,
		WeekCount:      weekCount,
		Variables:      make(map[string]any),
		TrainingMaxes:  make(map[string]float64),
		ExerciseStates: make(map[string]ExerciseState),
		History:        make([]map[string]any, 0),
		UpdatedAt:      updatedAt,
	}

	if len(rawVars) > 0 {
		_ = json.Unmarshal(rawVars, &state.Variables)
	}
	if len(rawTMs) > 0 {
		_ = json.Unmarshal(rawTMs, &state.TrainingMaxes)
	}
	if len(rawExStates) > 0 {
		_ = json.Unmarshal(rawExStates, &state.ExerciseStates)
	}
	if len(rawHistory) > 0 {
		_ = json.Unmarshal(rawHistory, &state.History)
	}

	return state, nil
}

// SaveGraphState upserts graph state for a user and workflow.
func (s *Service) SaveGraphState(ctx context.Context, userID, workflowID int, state *GraphState) error {
	varsJSON, err := json.Marshal(state.Variables)
	if err != nil {
		varsJSON = []byte("{}")
	}
	tmJSON, err := json.Marshal(state.TrainingMaxes)
	if err != nil {
		tmJSON = []byte("{}")
	}
	exStatesJSON, err := json.Marshal(state.ExerciseStates)
	if err != nil {
		exStatesJSON = []byte("{}")
	}
	historyJSON, err := json.Marshal(state.History)
	if err != nil {
		historyJSON = []byte("[]")
	}

	dayID := state.CurrentDayID
	if dayID == "" {
		dayID = "day_1"
	}
	cycles := state.CycleCount
	if cycles <= 0 {
		cycles = 1
	}
	weeks := state.WeekCount
	if weeks <= 0 {
		weeks = 1
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO workflow_graph_states (
			user_id, workflow_id, current_day_id, cycle_count, week_count,
			variables, training_maxes, exercise_states, history, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		ON CONFLICT (user_id, workflow_id) DO UPDATE
		SET
			current_day_id = EXCLUDED.current_day_id,
			cycle_count = EXCLUDED.cycle_count,
			week_count = EXCLUDED.week_count,
			variables = EXCLUDED.variables,
			training_maxes = EXCLUDED.training_maxes,
			exercise_states = EXCLUDED.exercise_states,
			history = EXCLUDED.history,
			updated_at = NOW()
	`, userID, workflowID, dayID, cycles, weeks, varsJSON, tmJSON, exStatesJSON, historyJSON)

	if err != nil {
		return fmt.Errorf("upsert workflow graph state: %w", err)
	}

	return nil
}

// ResolveDay resolves a workout day for the player.
func (s *Service) ResolveDay(ctx context.Context, userID, workflowID int, dayID string) (*ResolvedWorkoutDay, error) {
	graph, err := s.GetWorkflowGraph(ctx, userID, workflowID)
	if err != nil {
		return nil, err
	}

	state, err := s.GetGraphState(ctx, userID, workflowID)
	if err != nil {
		return nil, err
	}

	return ResolveDay(graph, state, dayID)
}

// EvaluateSession evaluates workout logs and updates progression state.
func (s *Service) EvaluateSession(ctx context.Context, userID, workflowID int, logs []WorkoutSessionLog) (*EvaluationResult, error) {
	graph, err := s.GetWorkflowGraph(ctx, userID, workflowID)
	if err != nil {
		return nil, err
	}

	state, err := s.GetGraphState(ctx, userID, workflowID)
	if err != nil {
		return nil, err
	}

	result, err := EvaluateSession(graph, state, logs)
	if err != nil {
		return nil, err
	}

	// Append transition summary to state history
	auditEntry := map[string]any{
		"evaluated_at": time.Now().UTC().Format(time.RFC3339),
		"transitions":  result.Transitions,
		"milestones":   result.Milestones,
	}
	result.NextState.History = append(result.NextState.History, auditEntry)

	// Persist updated state
	if err := s.SaveGraphState(ctx, userID, workflowID, result.NextState); err != nil {
		return nil, fmt.Errorf("persist evaluated state: %w", err)
	}

	return result, nil
}

func (s *Service) ensureWorkflowAccess(ctx context.Context, userID, workflowID int) error {
	var ownerID int
	var isPublic bool
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, is_public
		FROM workflows
		WHERE id = $1 AND deleted_at IS NULL
	`, workflowID).Scan(&ownerID, &isPublic)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWorkflowNotFound
		}
		return fmt.Errorf("query workflow access: %w", err)
	}
	if ownerID != userID && !isPublic {
		return ErrUnauthorized
	}
	return nil
}

// ResolveAllDays resolves either a specific dayID or every dayBlock in the graph in order.
func ResolveAllDays(graph *WorkflowGraph, state *GraphState, dayID string) ([]*ResolvedWorkoutDay, error) {
	if err := ValidateGraph(graph); err != nil {
		return nil, fmt.Errorf("invalid graph: %w", err)
	}

	if strings.TrimSpace(dayID) != "" {
		day, err := ResolveDay(graph, state, dayID)
		if err != nil {
			return nil, err
		}
		return []*ResolvedWorkoutDay{day}, nil
	}

	days := make([]*ResolvedWorkoutDay, 0)
	seen := make(map[string]bool)
	for _, n := range graph.Nodes {
		if n.Type != NodeDayBlock {
			continue
		}
		dID := ToString(n.Data["day_id"])
		if dID == "" {
			dID = n.ID
		}
		if seen[dID] {
			continue
		}
		seen[dID] = true
		resolved, err := ResolveDay(graph, state, dID)
		if err != nil {
			return nil, err
		}
		days = append(days, resolved)
	}
	return days, nil
}

// PreviewGraph resolves workout days for a supplied (possibly unsaved) or saved graph without mutating DB state.
func (s *Service) PreviewGraph(
	ctx context.Context,
	userID, workflowID int,
	graph *WorkflowGraph,
	state *GraphState,
	dayID string,
) (*PreviewGraphResult, error) {
	if graph == nil {
		var err error
		graph, err = s.GetWorkflowGraph(ctx, userID, workflowID)
		if err != nil {
			return nil, err
		}
	} else {
		if err := s.ensureWorkflowAccess(ctx, userID, workflowID); err != nil {
			return nil, err
		}
	}

	if state == nil {
		var err error
		state, err = s.GetGraphState(ctx, userID, workflowID)
		if err != nil {
			return nil, err
		}
	}

	days, err := ResolveAllDays(graph, state, dayID)
	if err != nil {
		return nil, err
	}

	return &PreviewGraphResult{
		State: state,
		Days:  days,
	}, nil
}

// SimulateSession runs post-workout progression in dry-run mode without persisting state to the database.
func (s *Service) SimulateSession(
	ctx context.Context,
	userID, workflowID int,
	graph *WorkflowGraph,
	state *GraphState,
	dayID string,
	logs []WorkoutSessionLog,
) (*SimulateSessionResult, error) {
	if graph == nil {
		var err error
		graph, err = s.GetWorkflowGraph(ctx, userID, workflowID)
		if err != nil {
			return nil, err
		}
	} else {
		if err := s.ensureWorkflowAccess(ctx, userID, workflowID); err != nil {
			return nil, err
		}
	}

	if state == nil {
		var err error
		state, err = s.GetGraphState(ctx, userID, workflowID)
		if err != nil {
			return nil, err
		}
	}

	prevState := cloneGraphState(state)
	simInputState := cloneGraphState(state)
	if strings.TrimSpace(dayID) != "" {
		simInputState.CurrentDayID = strings.TrimSpace(dayID)
	}

	evalResult, err := EvaluateSession(graph, simInputState, logs)
	if err != nil {
		return nil, err
	}

	nextDays, err := ResolveAllDays(graph, evalResult.NextState, "")
	if err != nil {
		return nil, err
	}

	return &SimulateSessionResult{
		PreviousState: prevState,
		Evaluation:    evalResult,
		NextDays:      nextDays,
	}, nil
}
