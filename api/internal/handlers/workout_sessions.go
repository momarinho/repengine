package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	apperrors "github.com/momarinho/rep_engine/internal/errors"
	graphruntime "github.com/momarinho/rep_engine/internal/graph_runtime"
	workflowsvc "github.com/momarinho/rep_engine/internal/workflows"
	workoutsessionsvc "github.com/momarinho/rep_engine/internal/workout_sessions"
)

type WorkoutSession = workoutsessionsvc.WorkoutSession
type WorkoutSetLog = workoutsessionsvc.WorkoutSetLog
type PaginatedWorkoutSessions = workoutsessionsvc.PaginatedWorkoutSessions

type CompleteWorkoutSessionResponse struct {
	workoutsessionsvc.WorkoutSession
	GraphEvaluation      *graphruntime.EvaluationResult `json:"graph_evaluation,omitempty"`
	GraphEvaluationError string                         `json:"graph_evaluation_error,omitempty"`
}

type StartWorkoutSessionRequest struct {
	SectionID    string `json:"section_id"`
	SectionTitle string `json:"section_title"`
	ClientID     string `json:"client_id,omitempty"`
}

type CreateWorkoutSetLogRequest struct {
	WorkflowBlockID     *int   `json:"workflow_block_id"`
	BlockClientID       string `json:"block_client_id"`
	NodeTypeSlug        string `json:"node_type_slug"`
	SetIndex            int    `json:"set_index"`
	PrescribedReps      string `json:"prescribed_reps"`
	PrescribedLoad      string `json:"prescribed_load"`
	PrescribedIntensity string `json:"prescribed_intensity"`
	PrescribedRPE       string `json:"prescribed_rpe"`
	ActualReps          string `json:"actual_reps"`
	ActualLoad          string `json:"actual_load"`
	ActualRPE           string `json:"actual_rpe"`
	ActualRIR           string `json:"actual_rir"`
	Completed           bool   `json:"completed"`
	Notes               string `json:"notes"`
	ClientID            string `json:"client_id,omitempty"`
}

type UpdateWorkoutSetLogRequest = CreateWorkoutSetLogRequest

type CompleteWorkoutSessionRequest struct {
	Notes    string `json:"notes"`
	IsDeload bool   `json:"is_deload"`
}

type AbandonWorkoutSessionRequest struct {
	Notes string `json:"notes"`
}

func parseWorkoutSessionID(c *fiber.Ctx) (int, error) {
	sessionID := c.Params("id")
	id, err := strconv.Atoi(sessionID)
	if err != nil {
		return 0, fmt.Errorf("invalid workout session id")
	}
	return id, nil
}

func parseWorkoutSetLogID(c *fiber.Ctx) (int, error) {
	logID := c.Params("logId")
	id, err := strconv.Atoi(logID)
	if err != nil {
		return 0, fmt.Errorf("invalid workout set log id")
	}
	return id, nil
}

func (a *App) ListWorkoutSessions(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	out, serviceErr := a.workoutSessions.ListSessions(ctx, workoutsessionsvc.ListSessionsInput{
		UserID:     userID,
		WorkflowID: workflowID,
		Cursor:     int64(c.QueryInt("cursor", 0)),
		Limit:      c.QueryInt("limit", 20),
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.JSON(out)
}

func (a *App) StartWorkoutSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req StartWorkoutSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid request body"))
	}

	out, serviceErr := a.workoutSessions.StartSession(ctx, workoutsessionsvc.StartSessionInput{
		UserID:       userID,
		WorkflowID:   workflowID,
		SectionID:    req.SectionID,
		SectionTitle: req.SectionTitle,
		ClientID:     req.ClientID,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.Status(fiber.StatusCreated).JSON(out)
}

func (a *App) GetWorkoutSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	sessionID, err := parseWorkoutSessionID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	out, serviceErr := a.workoutSessions.GetSession(ctx, workoutsessionsvc.GetSessionInput{
		UserID:    userID,
		SessionID: sessionID,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.JSON(out)
}

func (a *App) CreateWorkoutSetLog(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	sessionID, err := parseWorkoutSessionID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req CreateWorkoutSetLogRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid request body"))
	}

	out, serviceErr := a.workoutSessions.InsertSetLog(ctx, workoutsessionsvc.InsertSetLogInput{
		UserID:              userID,
		SessionID:           sessionID,
		WorkflowBlockID:     req.WorkflowBlockID,
		BlockClientID:       req.BlockClientID,
		NodeTypeSlug:        req.NodeTypeSlug,
		SetIndex:            req.SetIndex,
		PrescribedReps:      req.PrescribedReps,
		PrescribedLoad:      req.PrescribedLoad,
		PrescribedIntensity: req.PrescribedIntensity,
		PrescribedRPE:       req.PrescribedRPE,
		ActualReps:          req.ActualReps,
		ActualLoad:          req.ActualLoad,
		ActualRPE:           req.ActualRPE,
		ActualRIR:           req.ActualRIR,
		Completed:           req.Completed,
		Notes:               req.Notes,
		ClientID:            req.ClientID,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.Status(fiber.StatusCreated).JSON(out)
}

func (a *App) CompleteWorkoutSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	sessionID, err := parseWorkoutSessionID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req CompleteWorkoutSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid request body"))
	}

	out, serviceErr := a.workoutSessions.CompleteSession(ctx, workoutsessionsvc.CompleteSessionInput{
		UserID:          userID,
		SessionID:       sessionID,
		Notes:           req.Notes,
		IsDeload:        req.IsDeload,
		SkipProgression: a.graph != nil,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	resp := CompleteWorkoutSessionResponse{
		WorkoutSession: out,
	}
	if a.graph != nil && out.WorkflowID > 0 {
		evalRes, evalErr := a.evaluateGraphSessionIfPresent(ctx, userID, out)
		if evalErr != nil {
			resp.GraphEvaluationError = evalErr.Error()
		} else if evalRes != nil {
			resp.GraphEvaluation = evalRes
		}
	}

	return c.JSON(resp)
}

func (a *App) AbandonWorkoutSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	sessionID, err := parseWorkoutSessionID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req AbandonWorkoutSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid request body"))
	}

	out, serviceErr := a.workoutSessions.AbandonSession(ctx, workoutsessionsvc.AbandonSessionInput{
		UserID:    userID,
		SessionID: sessionID,
		Notes:     req.Notes,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.JSON(out)
}

func (a *App) UpdateWorkoutSetLog(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	sessionID, err := parseWorkoutSessionID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}
	logID, err := parseWorkoutSetLogID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req UpdateWorkoutSetLogRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid request body"))
	}

	out, serviceErr := a.workoutSessions.UpdateSetLog(ctx, workoutsessionsvc.UpdateSetLogInput{
		UserID:              userID,
		SessionID:           sessionID,
		LogID:               logID,
		WorkflowBlockID:     req.WorkflowBlockID,
		BlockClientID:       req.BlockClientID,
		NodeTypeSlug:        req.NodeTypeSlug,
		SetIndex:            req.SetIndex,
		PrescribedReps:      req.PrescribedReps,
		PrescribedLoad:      req.PrescribedLoad,
		PrescribedIntensity: req.PrescribedIntensity,
		PrescribedRPE:       req.PrescribedRPE,
		ActualReps:          req.ActualReps,
		ActualLoad:          req.ActualLoad,
		ActualRPE:           req.ActualRPE,
		ActualRIR:           req.ActualRIR,
		Completed:           req.Completed,
		Notes:               req.Notes,
		ClientID:            req.ClientID,
		SkipProgression:     a.graph != nil,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.JSON(out)
}

func (a *App) GetWorkoutAnalytics(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.workoutSessions == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	out, serviceErr := a.workoutSessions.GetAnalytics(ctx, workoutsessionsvc.GetAnalyticsInput{
		UserID:     userID,
		WorkflowID: workflowID,
	})
	if serviceErr != nil {
		return apperrors.WriteAppError(c, serviceErr)
	}

	return c.JSON(out)
}

func splitSupersetPair(val string) (string, string) {
	clean := strings.TrimSpace(val)
	for _, sep := range []string{"/", "|"} {
		if strings.Contains(clean, sep) {
			parts := strings.SplitN(clean, sep, 2)
			return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		}
	}
	return clean, clean
}

func buildGraphSessionLogsFromBlockData(
	nodeID string,
	slug string,
	data map[string]any,
	blockLogs []workoutsessionsvc.WorkoutSetLog,
) []graphruntime.WorkoutSessionLog {
	if len(blockLogs) == 0 {
		return nil
	}

	targetSets, _ := graphruntime.ToInt(data["sets"])
	if targetSets == 0 {
		targetSets = len(blockLogs)
	}

	completedCount := 0
	baseFailed := false
	var totalLoad, totalRPE, totalRIR float64
	loadCount, rpeCount, rirCount := 0, 0, 0
	lastSetReps := 0

	for _, l := range blockLogs {
		if l.Completed {
			completedCount++
		} else {
			baseFailed = true
		}
		if loadVal, ok := graphruntime.ToFloat64(l.ActualLoad); ok && loadVal > 0 {
			totalLoad += loadVal
			loadCount++
		}
		if rpeVal, ok := graphruntime.ToFloat64(l.ActualRPE); ok && rpeVal > 0 {
			totalRPE += rpeVal
			rpeCount++
		}
		if rirVal, ok := graphruntime.ToFloat64(l.ActualRIR); ok && rirVal >= 0 {
			totalRIR += rirVal
			rirCount++
		}
		if r, ok := graphruntime.ToInt(l.ActualReps); ok && r > 0 {
			lastSetReps = r
		}
	}

	if completedCount < targetSets {
		baseFailed = true
	}

	var avgLoad, avgRPE, avgRIR float64
	if loadCount > 0 {
		avgLoad = totalLoad / float64(loadCount)
	} else if v, ok := graphruntime.ToFloat64(data["target_load"]); ok && v > 0 {
		avgLoad = v
	} else {
		avgLoad, _ = graphruntime.ToFloat64(data["load"])
	}
	if rpeCount > 0 {
		avgRPE = totalRPE / float64(rpeCount)
	}
	if rirCount > 0 {
		avgRIR = totalRIR / float64(rirCount)
	}

	switch slug {
	case "exercise", "exercise_block", "linear_progression":
		exName := graphruntime.ToString(data["exercise_name"])
		if exName == "" {
			exName = graphruntime.ToString(data["title"])
		}
		minReps, _ := graphruntime.ToInt(data["min_reps"])
		maxReps, _ := graphruntime.ToInt(data["max_reps"])
		failed := baseFailed
		for _, l := range blockLogs {
			if reps, ok := graphruntime.ToInt(l.ActualReps); ok && minReps > 0 && reps < minReps {
				failed = true
			}
		}
		if exName == "" {
			return nil
		}
		return []graphruntime.WorkoutSessionLog{{
			ExerciseNodeID: nodeID,
			ExerciseName:   exName,
			SetsCompleted:  completedCount,
			SetsPrescribed: targetSets,
			ActualLoad:     avgLoad,
			MinReps:        minReps,
			MaxReps:        maxReps,
			AMRAPReps:      lastSetReps,
			RPE:            avgRPE,
			RIR:            avgRIR,
			Failed:         failed,
		}}

	case "superset":
		exAName := graphruntime.ToString(data["exercise_a_name"])
		exBName := graphruntime.ToString(data["exercise_b_name"])
		minRepsA, _ := graphruntime.ToInt(data["min_reps_a"])
		maxRepsA, _ := graphruntime.ToInt(data["max_reps_a"])
		minRepsB, _ := graphruntime.ToInt(data["min_reps_b"])
		maxRepsB, _ := graphruntime.ToInt(data["max_reps_b"])

		loadA, _ := graphruntime.ToFloat64(data["start_load_a"])
		if loadA == 0 {
			loadA, _ = graphruntime.ToFloat64(data["target_load_a"])
		}
		loadB, _ := graphruntime.ToFloat64(data["start_load_b"])
		if loadB == 0 {
			loadB, _ = graphruntime.ToFloat64(data["target_load_b"])
		}

		failedA, failedB := baseFailed, baseFailed
		var sumLoadA, sumLoadB float64
		cntLoadA, cntLoadB := 0, 0
		lastRepsA, lastRepsB := 0, 0
		for _, l := range blockLogs {
			rA, rB := splitSupersetPair(l.ActualReps)
			ldA, ldB := splitSupersetPair(l.ActualLoad)
			if v, ok := graphruntime.ToInt(rA); ok && v > 0 {
				lastRepsA = v
				if minRepsA > 0 && v < minRepsA {
					failedA = true
				}
			}
			if v, ok := graphruntime.ToInt(rB); ok && v > 0 {
				lastRepsB = v
				if minRepsB > 0 && v < minRepsB {
					failedB = true
				}
			}
			if v, ok := graphruntime.ToFloat64(ldA); ok && v > 0 {
				sumLoadA += v
				cntLoadA++
			}
			if v, ok := graphruntime.ToFloat64(ldB); ok && v > 0 {
				sumLoadB += v
				cntLoadB++
			}
		}
		if cntLoadA > 0 {
			loadA = sumLoadA / float64(cntLoadA)
		}
		if cntLoadB > 0 {
			loadB = sumLoadB / float64(cntLoadB)
		}

		var out []graphruntime.WorkoutSessionLog
		if exAName != "" {
			out = append(out, graphruntime.WorkoutSessionLog{
				ExerciseNodeID: nodeID,
				ExerciseName:   exAName,
				SetsCompleted:  completedCount,
				SetsPrescribed: targetSets,
				ActualLoad:     loadA,
				MinReps:        minRepsA,
				MaxReps:        maxRepsA,
				AMRAPReps:      lastRepsA,
				RPE:            avgRPE,
				RIR:            avgRIR,
				Failed:         failedA,
			})
		}
		if exBName != "" {
			out = append(out, graphruntime.WorkoutSessionLog{
				ExerciseNodeID: nodeID,
				ExerciseName:   exBName,
				SetsCompleted:  completedCount,
				SetsPrescribed: targetSets,
				ActualLoad:     loadB,
				MinReps:        minRepsB,
				MaxReps:        maxRepsB,
				AMRAPReps:      lastRepsB,
				RPE:            avgRPE,
				RIR:            avgRIR,
				Failed:         failedB,
			})
		}
		return out

	case "exercise_timed":
		exName := graphruntime.ToString(data["exercise_name"])
		if exName == "" {
			return nil
		}
		return []graphruntime.WorkoutSessionLog{{
			ExerciseNodeID: nodeID,
			ExerciseName:   exName,
			SetsCompleted:  1,
			SetsPrescribed: 1,
			Failed:         false,
		}}
	}

	return nil
}

func (a *App) evaluateGraphSessionIfPresent(ctx context.Context, userID int, session workoutsessionsvc.WorkoutSession) (*graphruntime.EvaluationResult, error) {
	graph, err := a.graph.GetWorkflowGraph(ctx, userID, session.WorkflowID)
	if err != nil {
		slog.Warn("graph evaluation skipped: failed to load workflow graph",
			"workflow_id", session.WorkflowID,
			"session_id", session.ID,
			"user_id", userID,
			"err", err,
		)
		return nil, fmt.Errorf("load workflow graph: %w", err)
	}
	if graph == nil || len(graph.Nodes) == 0 {
		return nil, nil
	}

	nodeParent := make(map[string]string, len(graph.Nodes))
	dayIDByNodeID := make(map[string]string)
	graphNodeByID := make(map[string]graphruntime.Node, len(graph.Nodes))
	playedDayID := ""
	cleanSectionID := strings.TrimSpace(session.SectionID)
	cleanSectionTitle := strings.TrimSpace(session.SectionTitle)

	for _, n := range graph.Nodes {
		graphNodeByID[n.ID] = n
		if n.ParentID != "" {
			nodeParent[n.ID] = n.ParentID
		}
		if n.Type == graphruntime.NodeDayBlock {
			dID := graphruntime.ToString(n.Data["day_id"])
			if dID == "" {
				dID = n.ID
			}
			dayIDByNodeID[n.ID] = dID
			dayName := graphruntime.ToString(n.Data["name"])
			if cleanSectionID != "" && (strings.EqualFold(cleanSectionID, dID) || strings.EqualFold(cleanSectionID, n.ID)) {
				playedDayID = dID
			} else if playedDayID == "" && cleanSectionTitle != "" && strings.EqualFold(strings.TrimSpace(dayName), cleanSectionTitle) {
				playedDayID = dID
			}
		}
	}

	var blocks []workflowsvc.WorkflowBlock
	if a.workflows != nil {
		wf, err := a.workflows.GetWorkflow(ctx, workflowsvc.GetWorkflowInput{
			WorkflowID: session.WorkflowID,
			UserID:     userID,
		})
		if err == nil {
			blocks = wf.Blocks
		}
	}

	logsByBlock := make(map[int][]workoutsessionsvc.WorkoutSetLog)
	logsByClientID := make(map[string][]workoutsessionsvc.WorkoutSetLog)
	for _, log := range session.Logs {
		if log.WorkflowBlockID != nil {
			logsByBlock[*log.WorkflowBlockID] = append(logsByBlock[*log.WorkflowBlockID], log)
		}
		if key := strings.TrimSpace(log.BlockClientID); key != "" {
			logsByClientID[key] = append(logsByClientID[key], log)
		}
	}

	var graphLogs []graphruntime.WorkoutSessionLog
	consumedClientKeys := make(map[string]bool)

	for _, b := range blocks {
		nodeID := graphruntime.ToString(b.Data["node_id"])
		blockLogs := logsByBlock[b.ID]
		matchedKey := ""
		if len(blockLogs) == 0 {
			for _, candidate := range []string{
				nodeID,
				graphruntime.ToString(b.Data["block_key"]),
				graphruntime.ToString(b.Data["client_id"]),
				strconv.Itoa(b.ID),
			} {
				if candidate == "" {
					continue
				}
				if candidateLogs := logsByClientID[candidate]; len(candidateLogs) > 0 {
					blockLogs = candidateLogs
					matchedKey = candidate
					break
				}
			}
		}
		if len(blockLogs) == 0 {
			continue
		}
		if matchedKey != "" {
			consumedClientKeys[matchedKey] = true
		}
		if nodeID != "" {
			consumedClientKeys[nodeID] = true
		}
		consumedClientKeys[strconv.Itoa(b.ID)] = true

		if playedDayID == "" && nodeID != "" {
			if pID, ok := nodeParent[nodeID]; ok {
				if dID, ok := dayIDByNodeID[pID]; ok {
					playedDayID = dID
				}
			}
		}

		graphLogs = append(graphLogs, buildGraphSessionLogsFromBlockData(nodeID, b.NodeTypeSlug, b.Data, blockLogs)...)
	}

	// Fallback for Graph-native / mobile logs referencing Graph node_id directly (e.g. RecommendedHomeGymGraph)
	for clientKey, clientLogs := range logsByClientID {
		if consumedClientKeys[clientKey] || len(clientLogs) == 0 {
			continue
		}
		node, ok := graphNodeByID[clientKey]
		if !ok {
			continue
		}
		if playedDayID == "" {
			if pID, ok := nodeParent[node.ID]; ok {
				if dID, ok := dayIDByNodeID[pID]; ok {
					playedDayID = dID
				}
			}
		}
		graphLogs = append(graphLogs, buildGraphSessionLogsFromBlockData(node.ID, node.Type, node.Data, clientLogs)...)
	}

	if playedDayID != "" {
		st, stateErr := a.graph.GetGraphState(ctx, userID, session.WorkflowID)
		if stateErr != nil {
			slog.Warn("failed to load graph state before updating current day",
				"workflow_id", session.WorkflowID,
				"session_id", session.ID,
				"user_id", userID,
				"err", stateErr,
			)
		} else if st != nil && st.CurrentDayID != playedDayID {
			st.CurrentDayID = playedDayID
			if saveErr := a.graph.SaveGraphState(ctx, userID, session.WorkflowID, st); saveErr != nil {
				slog.Warn("failed to save updated current_day_id on graph state",
					"workflow_id", session.WorkflowID,
					"session_id", session.ID,
					"user_id", userID,
					"day_id", playedDayID,
					"err", saveErr,
				)
			}
		}
	}

	evalRes, evalErr := a.graph.EvaluateSession(ctx, userID, session.WorkflowID, graphLogs)
	if evalErr != nil {
		slog.Error("failed to evaluate graph progression for completed workout session",
			"workflow_id", session.WorkflowID,
			"session_id", session.ID,
			"user_id", userID,
			"log_count", len(graphLogs),
			"err", evalErr,
		)
		return nil, fmt.Errorf("evaluate graph progression: %w", evalErr)
	}

	slog.Info("evaluated graph progression for completed workout session",
		"workflow_id", session.WorkflowID,
		"session_id", session.ID,
		"user_id", userID,
		"transitions", len(evalRes.Transitions),
		"milestones", len(evalRes.Milestones),
	)
	return evalRes, nil
}
