package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	graphruntime "github.com/momarinho/rep_engine/internal/graph_runtime"
)

type fakeGraphService struct {
	getWorkflowGraphFunc func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error)
	saveWorkflowGraphFunc func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph) error
	getGraphStateFunc    func(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error)
	saveGraphStateFunc   func(ctx context.Context, userID, workflowID int, state *graphruntime.GraphState) error
	resolveDayFunc       func(ctx context.Context, userID, workflowID int, dayID string) (*graphruntime.ResolvedWorkoutDay, error)
	evaluateSessionFunc  func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error)
}

func (f *fakeGraphService) GetWorkflowGraph(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error) {
	if f.getWorkflowGraphFunc == nil {
		panic("unexpected call to GetWorkflowGraph")
	}
	return f.getWorkflowGraphFunc(ctx, userID, workflowID)
}

func (f *fakeGraphService) SaveWorkflowGraph(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph) error {
	if f.saveWorkflowGraphFunc == nil {
		panic("unexpected call to SaveWorkflowGraph")
	}
	return f.saveWorkflowGraphFunc(ctx, userID, workflowID, graph)
}

func (f *fakeGraphService) GetGraphState(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error) {
	if f.getGraphStateFunc == nil {
		panic("unexpected call to GetGraphState")
	}
	return f.getGraphStateFunc(ctx, userID, workflowID)
}

func (f *fakeGraphService) SaveGraphState(ctx context.Context, userID, workflowID int, state *graphruntime.GraphState) error {
	if f.saveGraphStateFunc == nil {
		panic("unexpected call to SaveGraphState")
	}
	return f.saveGraphStateFunc(ctx, userID, workflowID, state)
}

func (f *fakeGraphService) ResolveDay(ctx context.Context, userID, workflowID int, dayID string) (*graphruntime.ResolvedWorkoutDay, error) {
	if f.resolveDayFunc == nil {
		panic("unexpected call to ResolveDay")
	}
	return f.resolveDayFunc(ctx, userID, workflowID, dayID)
}

func (f *fakeGraphService) EvaluateSession(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error) {
	if f.evaluateSessionFunc == nil {
		panic("unexpected call to EvaluateSession")
	}
	return f.evaluateSessionFunc(ctx, userID, workflowID, logs)
}

func TestGetWorkflowGraph_Handler(t *testing.T) {
	h := NewApp(Dependencies{
		Graph: &fakeGraphService{
			getWorkflowGraphFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error) {
				if userID != 42 || workflowID != 99 {
					t.Fatalf("unexpected userID or workflowID: %d, %d", userID, workflowID)
				}
				return &graphruntime.WorkflowGraph{
					Version: "2.0",
					Name:    "Test Graph",
					Nodes: []graphruntime.Node{
						{ID: "start", Type: "start"},
					},
				}, nil
			},
		},
	})

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", 42)
		return c.Next()
	})
	app.Get("/workflows/:id/graph", h.GetWorkflowGraph)

	req := httptest.NewRequest("GET", "/workflows/99/graph", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var graph graphruntime.WorkflowGraph
	if err := json.NewDecoder(resp.Body).Decode(&graph); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if graph.Name != "Test Graph" {
		t.Fatalf("expected Test Graph, got %s", graph.Name)
	}
}

func TestResolveGraphDay_Handler(t *testing.T) {
	h := NewApp(Dependencies{
		Graph: &fakeGraphService{
			resolveDayFunc: func(ctx context.Context, userID, workflowID int, dayID string) (*graphruntime.ResolvedWorkoutDay, error) {
				if dayID != "day_2" {
					t.Fatalf("expected day_2, got %s", dayID)
				}
				return &graphruntime.ResolvedWorkoutDay{
					DayID:   "day_2",
					DayName: "Lower Body",
				}, nil
			},
		},
	})

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", 42)
		return c.Next()
	})
	app.Get("/workflows/:id/graph/resolve-day", h.ResolveGraphDay)

	req := httptest.NewRequest("GET", "/workflows/99/graph/resolve-day?day_id=day_2", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var resolved graphruntime.ResolvedWorkoutDay
	if err := json.NewDecoder(resp.Body).Decode(&resolved); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resolved.DayID != "day_2" || resolved.DayName != "Lower Body" {
		t.Fatalf("unexpected resolved day: %+v", resolved)
	}
}

func TestEvaluateGraphSession_Handler(t *testing.T) {
	h := NewApp(Dependencies{
		Graph: &fakeGraphService{
			evaluateSessionFunc: func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error) {
				if len(logs) != 1 || logs[0].ExerciseName != "Squat" {
					t.Fatalf("unexpected logs: %+v", logs)
				}
				return &graphruntime.EvaluationResult{
					NextState: &graphruntime.GraphState{
						CurrentDayID: "day_2",
					},
					Transitions: []graphruntime.TransitionRecord{
						{Action: "adjustWeight", Rationale: "Squat +2.5kg"},
					},
				}, nil
			},
		},
	})

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", 42)
		return c.Next()
	})
	app.Post("/workflows/:id/graph/evaluate-session", h.EvaluateGraphSession)

	body := `{"logs":[{"exercise_name":"Squat","actual_load":60.0,"sets_completed":3,"failed":false}]}`
	req := httptest.NewRequest("POST", "/workflows/99/graph/evaluate-session", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var evalRes graphruntime.EvaluationResult
	if err := json.NewDecoder(resp.Body).Decode(&evalRes); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(evalRes.Transitions) != 1 || evalRes.Transitions[0].Action != "adjustWeight" {
		t.Fatalf("unexpected eval transitions: %+v", evalRes.Transitions)
	}
}
