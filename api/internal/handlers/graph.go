package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	apperrors "github.com/momarinho/rep_engine/internal/errors"
	graphruntime "github.com/momarinho/rep_engine/internal/graph_runtime"
)

// GetWorkflowGraph handles GET /workflows/:id/graph
func (a *App) GetWorkflowGraph(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	graph, serviceErr := a.graph.GetWorkflowGraph(ctx, userID, workflowID)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	return c.JSON(graph)
}

// SaveWorkflowGraph handles PUT /workflows/:id/graph
func (a *App) SaveWorkflowGraph(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var graph graphruntime.WorkflowGraph
	if err := c.BodyParser(&graph); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid json payload"))
	}

	serviceErr := a.graph.SaveWorkflowGraph(ctx, userID, workflowID, &graph)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(serviceErr.Error()))
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

// GetGraphState handles GET /workflows/:id/graph/state
func (a *App) GetGraphState(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	state, serviceErr := a.graph.GetGraphState(ctx, userID, workflowID)
	if serviceErr != nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	return c.JSON(state)
}

// SaveGraphState handles PUT /workflows/:id/graph/state
func (a *App) SaveGraphState(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var state graphruntime.GraphState
	if err := c.BodyParser(&state); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid json payload"))
	}

	serviceErr := a.graph.SaveGraphState(ctx, userID, workflowID, &state)
	if serviceErr != nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

// ResolveGraphDay handles GET /workflows/:id/graph/resolve-day
func (a *App) ResolveGraphDay(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	dayID := c.Query("day_id")

	resolved, serviceErr := a.graph.ResolveDay(ctx, userID, workflowID, dayID)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(serviceErr.Error()))
	}

	return c.JSON(resolved)
}

type EvaluateSessionRequest struct {
	Logs []graphruntime.WorkoutSessionLog `json:"logs"`
}

// EvaluateGraphSession handles POST /workflows/:id/graph/evaluate-session
func (a *App) EvaluateGraphSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req EvaluateSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid json payload"))
	}

	result, serviceErr := a.graph.EvaluateSession(ctx, userID, workflowID, req.Logs)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(serviceErr.Error()))
	}

	return c.JSON(result)
}

type PreviewGraphRequest struct {
	Graph *graphruntime.WorkflowGraph `json:"graph,omitempty"`
	State *graphruntime.GraphState    `json:"state,omitempty"`
	DayID string                      `json:"day_id,omitempty"`
}

// PreviewGraph handles POST /workflows/:id/graph/preview (dry-run resolution of saved or unsaved graph).
func (a *App) PreviewGraph(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req PreviewGraphRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid json payload"))
		}
	}

	result, serviceErr := a.graph.PreviewGraph(ctx, userID, workflowID, req.Graph, req.State, req.DayID)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(serviceErr.Error()))
	}

	return c.JSON(result)
}

type SimulateGraphRequest struct {
	Graph *graphruntime.WorkflowGraph      `json:"graph,omitempty"`
	State *graphruntime.GraphState         `json:"state,omitempty"`
	DayID string                           `json:"day_id,omitempty"`
	Logs  []graphruntime.WorkoutSessionLog `json:"logs"`
}

// SimulateGraphSession handles POST /workflows/:id/graph/simulate (dry-run evaluation without persisting state).
func (a *App) SimulateGraphSession(c *fiber.Ctx) error {
	ctx, cancel := withTimeout(c.UserContext())
	defer cancel()

	if a.graph == nil {
		return apperrors.WriteAppError(c, apperrors.ErrInternal())
	}

	userID := c.Locals("user_id").(int)
	workflowID, err := parseWorkflowID(c)
	if err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(err.Error()))
	}

	var req SimulateGraphRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest("invalid json payload"))
	}

	result, serviceErr := a.graph.SimulateSession(ctx, userID, workflowID, req.Graph, req.State, req.DayID, req.Logs)
	if serviceErr != nil {
		if errors.Is(serviceErr, graphruntime.ErrWorkflowNotFound) {
			return apperrors.WriteAppError(c, apperrors.ErrWorkflowNotFound())
		}
		if errors.Is(serviceErr, graphruntime.ErrUnauthorized) {
			return apperrors.WriteAppError(c, apperrors.ErrForbidden())
		}
		return apperrors.WriteAppError(c, apperrors.ErrBadRequest(serviceErr.Error()))
	}

	return c.JSON(result)
}
