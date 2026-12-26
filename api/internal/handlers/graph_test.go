package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	graphruntime "github.com/momarinho/rep_engine/internal/graph_runtime"
	workoutsessionsvc "github.com/momarinho/rep_engine/internal/workout_sessions"
)

type fakeGraphService struct {
	getWorkflowGraphFunc  func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error)
	saveWorkflowGraphFunc func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph) error
	getGraphStateFunc     func(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error)
	saveGraphStateFunc    func(ctx context.Context, userID, workflowID int, state *graphruntime.GraphState) error
	resolveDayFunc        func(ctx context.Context, userID, workflowID int, dayID string) (*graphruntime.ResolvedWorkoutDay, error)
	evaluateSessionFunc   func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error)
	previewGraphFunc      func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string) (*graphruntime.PreviewGraphResult, error)
	simulateSessionFunc   func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string, logs []graphruntime.WorkoutSessionLog) (*graphruntime.SimulateSessionResult, error)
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

func (f *fakeGraphService) PreviewGraph(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string) (*graphruntime.PreviewGraphResult, error) {
	if f.previewGraphFunc == nil {
		panic("unexpected call to PreviewGraph")
	}
	return f.previewGraphFunc(ctx, userID, workflowID, graph, state, dayID)
}

func (f *fakeGraphService) SimulateSession(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string, logs []graphruntime.WorkoutSessionLog) (*graphruntime.SimulateSessionResult, error) {
	if f.simulateSessionFunc == nil {
		panic("unexpected call to SimulateSession")
	}
	return f.simulateSessionFunc(ctx, userID, workflowID, graph, state, dayID, logs)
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

type fakeWorkoutSessionService struct {
	completeFunc func(ctx context.Context, in workoutsessionsvc.CompleteSessionInput) (workoutsessionsvc.WorkoutSession, error)
}

func (f *fakeWorkoutSessionService) ListSessions(ctx context.Context, in workoutsessionsvc.ListSessionsInput) (workoutsessionsvc.PaginatedWorkoutSessions, error) {
	panic("unexpected call to ListSessions")
}
func (f *fakeWorkoutSessionService) StartSession(ctx context.Context, in workoutsessionsvc.StartSessionInput) (workoutsessionsvc.WorkoutSession, error) {
	panic("unexpected call to StartSession")
}
func (f *fakeWorkoutSessionService) GetSession(ctx context.Context, in workoutsessionsvc.GetSessionInput) (workoutsessionsvc.WorkoutSession, error) {
	panic("unexpected call to GetSession")
}
func (f *fakeWorkoutSessionService) InsertSetLog(ctx context.Context, in workoutsessionsvc.InsertSetLogInput) (workoutsessionsvc.WorkoutSetLog, error) {
	panic("unexpected call to InsertSetLog")
}
func (f *fakeWorkoutSessionService) UpdateSetLog(ctx context.Context, in workoutsessionsvc.UpdateSetLogInput) (workoutsessionsvc.WorkoutSetLog, error) {
	panic("unexpected call to UpdateSetLog")
}
func (f *fakeWorkoutSessionService) CompleteSession(ctx context.Context, in workoutsessionsvc.CompleteSessionInput) (workoutsessionsvc.WorkoutSession, error) {
	return f.completeFunc(ctx, in)
}
func (f *fakeWorkoutSessionService) AbandonSession(ctx context.Context, in workoutsessionsvc.AbandonSessionInput) (workoutsessionsvc.WorkoutSession, error) {
	panic("unexpected call to AbandonSession")
}
func (f *fakeWorkoutSessionService) GetAnalytics(ctx context.Context, in workoutsessionsvc.GetAnalyticsInput) (workoutsessionsvc.WorkoutAnalytics, error) {
	panic("unexpected call to GetAnalytics")
}

func TestCompleteWorkoutSession_ReturnsGraphEvaluationAndHandlesErrors(t *testing.T) {
	// 1. Success path returns milestones and transitions alongside completed session
	hOk := NewApp(Dependencies{
		WorkoutSessions: &fakeWorkoutSessionService{
			completeFunc: func(ctx context.Context, in workoutsessionsvc.CompleteSessionInput) (workoutsessionsvc.WorkoutSession, error) {
				if !in.SkipProgression {
					t.Fatalf("expected SkipProgression=true when Graph Engine is active")
				}
				return workoutsessionsvc.WorkoutSession{
					ID:           10,
					WorkflowID:   4,
					UserID:       42,
					SectionTitle: "Day 1",
					Status:       "completed",
				}, nil
			},
		},
		Graph: &fakeGraphService{
			getWorkflowGraphFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error) {
				return &graphruntime.WorkflowGraph{
					Version: "2.0",
					Nodes:   []graphruntime.Node{{ID: "start", Type: graphruntime.NodeStart}},
				}, nil
			},
			getGraphStateFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error) {
				return &graphruntime.GraphState{CurrentDayID: "day_1"}, nil
			},
			evaluateSessionFunc: func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error) {
				return &graphruntime.EvaluationResult{
					Milestones: []string{"Deadlift 72kg Barbell Cap Reached!"},
					Transitions: []graphruntime.TransitionRecord{
						{NodeID: "adj1", NodeType: "adjustWeight", Action: "adjustWeight", Rationale: "Adjusted weight for Deadlift to 72.0 kg"},
					},
				}, nil
			},
		},
	})

	appOk := fiber.New()
	appOk.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", 42)
		return c.Next()
	})
	appOk.Post("/workout-sessions/:id/complete", hOk.CompleteWorkoutSession)

	reqOk := httptest.NewRequest("POST", "/workout-sessions/10/complete", bytes.NewBufferString(`{"notes":"done"}`))
	reqOk.Header.Set("Content-Type", "application/json")
	respOk, err := appOk.Test(reqOk)
	if err != nil {
		t.Fatalf("appOk.Test error: %v", err)
	}
	if respOk.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", respOk.StatusCode)
	}
	var payloadOk CompleteWorkoutSessionResponse
	if err := json.NewDecoder(respOk.Body).Decode(&payloadOk); err != nil {
		t.Fatalf("decode payloadOk: %v", err)
	}
	if payloadOk.ID != 10 || payloadOk.Status != "completed" {
		t.Fatalf("unexpected session fields: %+v", payloadOk.WorkoutSession)
	}
	if payloadOk.GraphEvaluation == nil || len(payloadOk.GraphEvaluation.Milestones) != 1 {
		t.Fatalf("expected GraphEvaluation milestones in response, got %+v", payloadOk.GraphEvaluation)
	}

	// 2. Graph failure still completes session (200) and surfaces GraphEvaluationError explicitly
	hErr := NewApp(Dependencies{
		WorkoutSessions: &fakeWorkoutSessionService{
			completeFunc: func(ctx context.Context, in workoutsessionsvc.CompleteSessionInput) (workoutsessionsvc.WorkoutSession, error) {
				return workoutsessionsvc.WorkoutSession{ID: 11, WorkflowID: 4, UserID: 42, Status: "completed"}, nil
			},
		},
		Graph: &fakeGraphService{
			getWorkflowGraphFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error) {
				return &graphruntime.WorkflowGraph{
					Version: "2.0",
					Nodes:   []graphruntime.Node{{ID: "start", Type: graphruntime.NodeStart}},
				}, nil
			},
			getGraphStateFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error) {
				return &graphruntime.GraphState{CurrentDayID: "day_1"}, nil
			},
			evaluateSessionFunc: func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error) {
				return nil, errors.New("simulated graph failure")
			},
		},
	})

	appErr := fiber.New()
	appErr.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", 42)
		return c.Next()
	})
	appErr.Post("/workout-sessions/:id/complete", hErr.CompleteWorkoutSession)

	reqErr := httptest.NewRequest("POST", "/workout-sessions/11/complete", bytes.NewBufferString(`{"notes":"done"}`))
	reqErr.Header.Set("Content-Type", "application/json")
	respErr, err := appErr.Test(reqErr)
	if err != nil {
		t.Fatalf("appErr.Test error: %v", err)
	}
	if respErr.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 even on graph eval failure, got %d", respErr.StatusCode)
	}
	var payloadErr CompleteWorkoutSessionResponse
	if err := json.NewDecoder(respErr.Body).Decode(&payloadErr); err != nil {
		t.Fatalf("decode payloadErr: %v", err)
	}
	if payloadErr.GraphEvaluationError == "" {
		t.Fatalf("expected non-empty GraphEvaluationError when EvaluateSession fails")
	}
}

func TestCompleteWorkoutSession_EvaluatesMobileLogsWithBlockClientID(t *testing.T) {
	var capturedDayID string
	var capturedLogs []graphruntime.WorkoutSessionLog

	h := NewApp(Dependencies{
		WorkoutSessions: &fakeWorkoutSessionService{
			completeFunc: func(ctx context.Context, in workoutsessionsvc.CompleteSessionInput) (workoutsessionsvc.WorkoutSession, error) {
				return workoutsessionsvc.WorkoutSession{
					ID:           77,
					WorkflowID:   4,
					UserID:       42,
					SectionID:    "day_2",
					SectionTitle: "Day 2 - Full Body",
					Status:       "completed",
					Logs: []workoutsessionsvc.WorkoutSetLog{
						{
							ID:              1,
							SessionID:       77,
							WorkflowBlockID: nil, // Mobile logs carry node_id in BlockClientID
							BlockClientID:   "ex_ss_1",
							NodeTypeSlug:    "superset",
							SetIndex:        1,
							ActualReps:      "6 / 8",
							ActualLoad:      "0 / 32.5 kg",
							Completed:       true,
						},
						{
							ID:              2,
							SessionID:       77,
							WorkflowBlockID: nil,
							BlockClientID:   "ex_sq_1",
							NodeTypeSlug:    "exercise",
							SetIndex:        2,
							ActualReps:      "5",
							ActualLoad:      "105.0",
							Completed:       true,
						},
					},
				}, nil
			},
		},
		Graph: &fakeGraphService{
			getWorkflowGraphFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.WorkflowGraph, error) {
				return &graphruntime.WorkflowGraph{
					Version: "2.0",
					Nodes: []graphruntime.Node{
						{ID: "start", Type: graphruntime.NodeStart},
						{ID: "day_2", Type: graphruntime.NodeDayBlock, Data: map[string]any{"day_id": "day_2", "name": "Day 2 - Full Body"}},
						{
							ID:       "ex_ss_1",
							Type:     graphruntime.NodeSuperset,
							ParentID: "day_2",
							Data: map[string]any{
								"exercise_a_name": "Chin-Up",
								"exercise_b_name": "Squat",
								"sets":            1,
								"min_reps_a":      5,
								"max_reps_a":      8,
								"min_reps_b":      5,
								"max_reps_b":      8,
							},
						},
						{
							ID:       "ex_sq_1",
							Type:     graphruntime.NodeExercise,
							ParentID: "day_2",
							Data: map[string]any{
								"exercise_name": "Barbell Squat",
								"sets":          1,
								"min_reps":      5,
							},
						},
					},
				}, nil
			},
			getGraphStateFunc: func(ctx context.Context, userID, workflowID int) (*graphruntime.GraphState, error) {
				return &graphruntime.GraphState{CurrentDayID: "day_1"}, nil
			},
			saveGraphStateFunc: func(ctx context.Context, userID, workflowID int, state *graphruntime.GraphState) error {
				capturedDayID = state.CurrentDayID
				return nil
			},
			evaluateSessionFunc: func(ctx context.Context, userID, workflowID int, logs []graphruntime.WorkoutSessionLog) (*graphruntime.EvaluationResult, error) {
				capturedLogs = logs
				return &graphruntime.EvaluationResult{
					Transitions: []graphruntime.TransitionRecord{
						{NodeID: "adj", NodeType: "adjustWeight", Action: "adjustWeight", Rationale: "Squat +2.5kg"},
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
	app.Post("/workout-sessions/:id/complete", h.CompleteWorkoutSession)

	req := httptest.NewRequest("POST", "/workout-sessions/77/complete", bytes.NewBufferString(`{"notes":"mobile sync"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	if capturedDayID != "day_2" {
		t.Fatalf("expected CurrentDayID updated to day_2, got %q", capturedDayID)
	}
	if len(capturedLogs) != 3 {
		t.Fatalf("expected 3 evaluated logs (Chin-Up + Squat + Barbell Squat), got %d: %+v", len(capturedLogs), capturedLogs)
	}

	loadsByName := map[string]float64{}
	for _, l := range capturedLogs {
		loadsByName[l.ExerciseName] = l.ActualLoad
	}
	if loadsByName["Squat"] != 32.5 {
		t.Fatalf("expected superset Squat load 32.5, got %v", loadsByName["Squat"])
	}
	if loadsByName["Barbell Squat"] != 105.0 {
		t.Fatalf("expected Barbell Squat load 105.0, got %v", loadsByName["Barbell Squat"])
	}
}

func TestPreviewAndSimulateGraph_Handlers(t *testing.T) {
	h := NewApp(Dependencies{
		Graph: &fakeGraphService{
			previewGraphFunc: func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string) (*graphruntime.PreviewGraphResult, error) {
				if userID != 42 || workflowID != 99 || graph == nil || graph.Name != "Unsaved Graph" {
					t.Fatalf("unexpected preview args: user=%d wf=%d graph=%+v", userID, workflowID, graph)
				}
				return &graphruntime.PreviewGraphResult{
					State: &graphruntime.GraphState{CurrentDayID: "day_1"},
					Days: []*graphruntime.ResolvedWorkoutDay{
						{DayID: "day_1", DayName: "Day 1", Items: []graphruntime.ResolvedWorkoutItem{}},
					},
				}, nil
			},
			simulateSessionFunc: func(ctx context.Context, userID, workflowID int, graph *graphruntime.WorkflowGraph, state *graphruntime.GraphState, dayID string, logs []graphruntime.WorkoutSessionLog) (*graphruntime.SimulateSessionResult, error) {
				if userID != 42 || workflowID != 99 || dayID != "day_1" || len(logs) != 1 {
					t.Fatalf("unexpected simulate args: user=%d wf=%d day=%s logs=%d", userID, workflowID, dayID, len(logs))
				}
				return &graphruntime.SimulateSessionResult{
					PreviousState: &graphruntime.GraphState{CurrentDayID: "day_1"},
					Evaluation: &graphruntime.EvaluationResult{
						NextState: &graphruntime.GraphState{CurrentDayID: "day_2"},
						Transitions: []graphruntime.TransitionRecord{
							{NodeID: "adj_1", NodeType: "adjustWeight", Action: "adjustWeight", Rationale: "Squat +2.5kg"},
						},
					},
					NextDays: []*graphruntime.ResolvedWorkoutDay{
						{DayID: "day_2", DayName: "Day 2", Items: []graphruntime.ResolvedWorkoutItem{}},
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
	app.Post("/workflows/:id/graph/preview", h.PreviewGraph)
	app.Post("/workflows/:id/graph/simulate", h.SimulateGraphSession)

	previewReq := httptest.NewRequest("POST", "/workflows/99/graph/preview", bytes.NewBufferString(`{"graph":{"version":"2.0","name":"Unsaved Graph","nodes":[{"id":"start","type":"start","data":{}}],"edges":[]}}`))
	previewReq.Header.Set("Content-Type", "application/json")
	previewResp, err := app.Test(previewReq)
	if err != nil {
		t.Fatalf("preview app.Test error: %v", err)
	}
	if previewResp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for preview, got %d", previewResp.StatusCode)
	}

	simReq := httptest.NewRequest("POST", "/workflows/99/graph/simulate", bytes.NewBufferString(`{"day_id":"day_1","logs":[{"exercise_name":"Squat","sets_completed":3,"actual_load":100,"failed":false}]}`))
	simReq.Header.Set("Content-Type", "application/json")
	simResp, err := app.Test(simReq)
	if err != nil {
		t.Fatalf("simulate app.Test error: %v", err)
	}
	if simResp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for simulate, got %d", simResp.StatusCode)
	}
}
