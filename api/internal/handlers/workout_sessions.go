package handlers

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	apperrors "github.com/momarinho/rep_engine/internal/errors"
	graphruntime "github.com/momarinho/rep_engine/internal/graph_runtime"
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
