package graph_runtime

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const floatEpsilon = 1e-6

// EvaluateSession executes post-workout progression logic and returns the updated state.
func EvaluateSession(graph *WorkflowGraph, state *GraphState, logs []WorkoutSessionLog) (*EvaluationResult, error) {
	if err := ValidateGraph(graph); err != nil {
		return nil, fmt.Errorf("invalid graph: %w", err)
	}

	// Clone state so we don't mutate input in place
	nextState := cloneGraphState(state)
	nextState.UpdatedAt = time.Now()

	nodeMap := make(map[string]*Node, len(graph.Nodes))
	for i := range graph.Nodes {
		nodeMap[graph.Nodes[i].ID] = &graph.Nodes[i]
	}

	outgoingEdges := make(map[string][]Edge)
	for _, edge := range graph.Edges {
		outgoingEdges[edge.Source] = append(outgoingEdges[edge.Source], edge)
	}

	// Index logs by exerciseNodeID and lowercase exerciseName
	logsByNodeID := make(map[string]*WorkoutSessionLog)
	logsByName := make(map[string]*WorkoutSessionLog)
	for i := range logs {
		l := &logs[i]
		if l.ExerciseNodeID != "" {
			logsByNodeID[l.ExerciseNodeID] = l
		}
		if l.ExerciseName != "" {
			logsByName[strings.ToLower(strings.TrimSpace(l.ExerciseName))] = l
		}
	}

	// Global equipment caps from start node
	equipmentCaps := make(map[string]float64)
	for _, n := range graph.Nodes {
		if n.Type == NodeStart {
			if caps, ok := n.Data["equipment_caps"].(map[string]any); ok {
				for eq, v := range caps {
					if capVal, ok := ToFloat64(v); ok {
						equipmentCaps[strings.ToLower(eq)] = capVal
					}
				}
			}
		}
	}

	// Find the day block matching the session
	var dayNode *Node
	effectiveDayID := nextState.CurrentDayID
	for _, n := range graph.Nodes {
		if n.Type == NodeDayBlock {
			dID := ToString(n.Data["day_id"])
			if dID == "" {
				dID = n.ID
			}
			if dID == effectiveDayID || n.ID == effectiveDayID {
				dayNode = &n
				break
			}
		}
	}
	if dayNode == nil {
		for _, n := range graph.Nodes {
			if n.Type == NodeDayBlock {
				dayNode = &n
				break
			}
		}
	}

	if dayNode == nil {
		return nil, fmt.Errorf("no dayBlock found to evaluate")
	}

	resolvedDayID := ToString(dayNode.Data["day_id"])
	if resolvedDayID == "" {
		resolvedDayID = dayNode.ID
	}
	sharedExercises := SharedExerciseNamesInGraph(graph)

	result := &EvaluationResult{
		NextState:   nextState,
		Transitions: make([]TransitionRecord, 0),
		Milestones:  make([]string, 0),
	}

	// Traversal context
	type EvalContext struct {
		ActiveSignal *WorkoutSessionLog
		ExerciseName string
	}

	isExerciseLogged := func(exName string, ctx EvalContext) bool {
		clean := strings.ToLower(strings.TrimSpace(exName))
		if clean != "" {
			if _, ok := logsByName[clean]; ok {
				return true
			}
			if ctx.ActiveSignal != nil && strings.EqualFold(strings.TrimSpace(ctx.ActiveSignal.ExerciseName), clean) {
				return true
			}
			return false
		}
		return ctx.ActiveSignal != nil
	}

	queue := []struct {
		NodeID string
		Ctx    EvalContext
	}{
		{NodeID: dayNode.ID, Ctx: EvalContext{}},
	}

	visitedCounts := make(map[string]int)
	totalSteps := 0
	const maxEvaluationSteps = 500

	for len(queue) > 0 {
		totalSteps++
		if totalSteps > maxEvaluationSteps {
			return nil, ErrInfiniteLoopDetected
		}

		item := queue[0]
		queue = queue[1:]

		currentID := item.NodeID
		ctx := item.Ctx

		visitedCounts[currentID]++
		if visitedCounts[currentID] > 52 {
			return nil, ErrInfiniteLoopDetected
		}

		node := nodeMap[currentID]
		if node == nil {
			continue
		}

		switch node.Type {
		case NodeDayBlock:
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeExerciseBlock, NodeExercise:
			exName := ToString(node.Data["exercise_name"])
			var log *WorkoutSessionLog
			if l, ok := logsByNodeID[node.ID]; ok {
				log = l
			} else if l, ok := logsByName[strings.ToLower(strings.TrimSpace(exName))]; ok {
				log = l
			}

			// Update exercise state counters (scoped per day when shared)
			exState, _ := GetDayExerciseState(nextState, resolvedDayID, exName, sharedExercises)
			if log != nil {
				if log.ActualLoad > 0 {
					exState.Load = log.ActualLoad
				}
				if log.Failed {
					exState.ConsecutiveFailures++
					exState.ConsecutiveSuccesses = 0
				} else {
					exState.ConsecutiveSuccesses++
					exState.ConsecutiveFailures = 0
				}
				SetDayExerciseState(nextState, resolvedDayID, exName, exState, sharedExercises)
			}

			newCtx := EvalContext{
				ActiveSignal: log,
				ExerciseName: exName,
			}

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: newCtx})
			}

		case NodeSuperset:
			exAName := ToString(node.Data["exercise_a_name"])
			exBName := ToString(node.Data["exercise_b_name"])

			var logA, logB *WorkoutSessionLog
			if l, ok := logsByName[strings.ToLower(strings.TrimSpace(exAName))]; ok {
				logA = l
			}
			if l, ok := logsByName[strings.ToLower(strings.TrimSpace(exBName))]; ok {
				logB = l
			}

			if logA != nil {
				stA, _ := GetDayExerciseState(nextState, resolvedDayID, exAName, sharedExercises)
				if logA.ActualLoad > 0 {
					stA.Load = logA.ActualLoad
				}
				if logA.Failed {
					stA.ConsecutiveFailures++
					stA.ConsecutiveSuccesses = 0
				} else {
					stA.ConsecutiveSuccesses++
					stA.ConsecutiveFailures = 0
				}
				SetDayExerciseState(nextState, resolvedDayID, exAName, stA, sharedExercises)
			}

			if logB != nil {
				stB, _ := GetDayExerciseState(nextState, resolvedDayID, exBName, sharedExercises)
				if logB.ActualLoad > 0 {
					stB.Load = logB.ActualLoad
				}
				if logB.Failed {
					stB.ConsecutiveFailures++
					stB.ConsecutiveSuccesses = 0
				} else {
					stB.ConsecutiveSuccesses++
					stB.ConsecutiveFailures = 0
				}
				SetDayExerciseState(nextState, resolvedDayID, exBName, stB, sharedExercises)
			}

			activeLog := logB
			activeName := exBName
			if activeLog == nil {
				activeLog = logA
				activeName = exAName
			}

			newCtx := EvalContext{
				ActiveSignal: activeLog,
				ExerciseName: activeName,
			}

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: newCtx})
			}

		case NodeIfFailed:
			targetEx := ToString(node.Data["exercise_name"])
			var matchingLog *WorkoutSessionLog
			if targetEx != "" {
				matchingLog = logsByName[strings.ToLower(strings.TrimSpace(targetEx))]
			}
			if matchingLog == nil && ctx.ActiveSignal != nil {
				if targetEx == "" || strings.EqualFold(strings.TrimSpace(ctx.ActiveSignal.ExerciseName), strings.TrimSpace(targetEx)) {
					matchingLog = ctx.ActiveSignal
				}
			}

			if matchingLog == nil {
				// Exercise was not logged in this session: follow the repeat/neutral edge without falsely triggering progression.
				routed := false
				for _, edge := range outgoingEdges[currentID] {
					handle := strings.ToLower(edge.SourceHandle)
					if handle == "failed" || handle == "false" || handle == "" || handle == "output" {
						queue = append(queue, struct {
							NodeID string
							Ctx    EvalContext
						}{NodeID: edge.Target, Ctx: ctx})
						routed = true
					}
				}
				if !routed {
					for _, edge := range outgoingEdges[currentID] {
						queue = append(queue, struct {
							NodeID string
							Ctx    EvalContext
						}{NodeID: edge.Target, Ctx: ctx})
					}
				}
				break
			}

			isFailed := matchingLog.Failed
			for _, edge := range outgoingEdges[currentID] {
				handle := strings.ToLower(edge.SourceHandle)
				if (isFailed && (handle == "failed" || handle == "true")) ||
					(!isFailed && (handle == "success" || handle == "false" || handle == "" || handle == "output")) {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: edge.Target, Ctx: ctx})
				}
			}

		case NodeIfCondition:
			condTrue := evaluateConditionNode(node, nextState, ctx.ActiveSignal)
			for _, edge := range outgoingEdges[currentID] {
				handle := strings.ToLower(edge.SourceHandle)
				if (condTrue && (handle == "true" || handle == "success" || handle == "")) ||
					(!condTrue && (handle == "false" || handle == "failed")) {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: edge.Target, Ctx: ctx})
				}
			}

		case NodeSwitchCase:
			varKey := ToString(node.Data["variable_key"])
			val := ToString(nextState.Variables[varKey])
			if val == "" && ctx.ActiveSignal != nil {
				val = ToString(ctx.ActiveSignal.AMRAPReps)
			}
			foundMatch := false
			for _, edge := range outgoingEdges[currentID] {
				if strings.EqualFold(edge.SourceHandle, val) {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: edge.Target, Ctx: ctx})
					foundMatch = true
					break
				}
			}
			if !foundMatch {
				for _, edge := range outgoingEdges[currentID] {
					if edge.SourceHandle == "default" || edge.SourceHandle == "" {
						queue = append(queue, struct {
							NodeID string
							Ctx    EvalContext
						}{NodeID: edge.Target, Ctx: ctx})
						break
					}
				}
			}

		case NodeAdjustWeight:
			exName := ToString(node.Data["exercise_name"])
			if exName == "" {
				exName = ctx.ExerciseName
			}
			if !isExerciseLogged(exName, ctx) {
				result.Transitions = append(result.Transitions, TransitionRecord{
					NodeID:    node.ID,
					NodeType:  node.Type,
					Action:    "skipUnlogged",
					Rationale: fmt.Sprintf("Skipped weight adjustment for %s (not logged in session)", exName),
				})
				for _, edge := range outgoingEdges[currentID] {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: edge.Target, Ctx: ctx})
				}
				break
			}
			delta, _ := ToFloat64(node.Data["delta"])
			capLoad, _ := ToFloat64(node.Data["equipment_cap"])
			if capLoad == 0 {
				capLoad, _ = ToFloat64(node.Data["max_load"])
			}
			if capLoad == 0 {
				if c, ok := equipmentCaps["barbell"]; ok && strings.Contains(strings.ToLower(exName), "barbell") {
					capLoad = c
				}
			}

			exState, _ := GetDayExerciseState(nextState, resolvedDayID, exName, sharedExercises)
			newLoad := exState.Load + delta
			atCap := false
			if capLoad > 0 && newLoad >= capLoad {
				newLoad = capLoad
				atCap = true
			}
			exState.Load = newLoad
			exState.AtEquipmentCap = atCap
			SetDayExerciseState(nextState, resolvedDayID, exName, exState, sharedExercises)

			rationale := fmt.Sprintf("Adjusted weight for %s to %.1f kg (delta: %+.1f kg, at_cap: %t)", exName, newLoad, delta, atCap)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "adjustWeight",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeAdjustTM:
			lift := ToString(node.Data["lift_name"])
			delta, _ := ToFloat64(node.Data["delta"])
			currentTM := nextState.TrainingMaxes[lift]
			newTM := currentTM + delta
			if minVal, ok := ToFloat64(node.Data["min_value"]); ok && newTM < minVal {
				newTM = minVal
			}
			if maxVal, ok := ToFloat64(node.Data["max_value"]); ok && newTM > maxVal {
				newTM = maxVal
			}
			nextState.TrainingMaxes[lift] = newTM

			rationale := fmt.Sprintf("Adjusted Training Max for %s: %.1f -> %.1f kg (%+.1f kg)", lift, currentTM, newTM, delta)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "adjustTM",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeChangeStage:
			exName := ToString(node.Data["exercise_name"])
			if exName == "" {
				exName = ctx.ExerciseName
			}
			if !isExerciseLogged(exName, ctx) {
				for _, edge := range outgoingEdges[currentID] {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: edge.Target, Ctx: ctx})
				}
				break
			}
			newStage := ToString(node.Data["new_stage"])
			exState, _ := GetDayExerciseState(nextState, resolvedDayID, exName, sharedExercises)
			exState.Stage = newStage
			if sets, ok := ToInt(node.Data["sets"]); ok && sets > 0 {
				exState.Sets = sets
			}
			if reps := ToString(node.Data["reps"]); reps != "" {
				exState.Reps = reps
			}
			exState.ConsecutiveFailures = 0
			exState.ConsecutiveSuccesses = 0
			SetDayExerciseState(nextState, resolvedDayID, exName, exState, sharedExercises)

			rationale := fmt.Sprintf("Changed stage for %s to %s (sets: %d, reps: %s)", exName, newStage, exState.Sets, exState.Reps)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "changeStage",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeAdjustState:
			varName := ToString(node.Data["variable_name"])
			op := ToString(node.Data["operation"])
			val := node.Data["value"]
			applyStateOperation(nextState.Variables, varName, op, val)

			rationale := fmt.Sprintf("Adjusted state variable %s (%s %v)", varName, op, val)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "adjustState",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeDeload:
			exName := ToString(node.Data["exercise_name"])
			redPct, _ := ToFloat64(node.Data["reduction_percentage"])
			if redPct <= 0 {
				redPct = 15.0 // default 15% reduction (85% reset)
			}
			factor := (100.0 - redPct) / 100.0

			if exName != "" && exName != "all" {
				exState, _ := GetDayExerciseState(nextState, resolvedDayID, exName, sharedExercises)
				newLoad := math.Round((exState.Load*factor)/2.5) * 2.5
				exState.Load = newLoad
				exState.ConsecutiveFailures = 0
				SetDayExerciseState(nextState, resolvedDayID, exName, exState, sharedExercises)
			} else {
				// Reduce all TMs
				for k, tm := range nextState.TrainingMaxes {
					nextState.TrainingMaxes[k] = math.Round((tm*factor)/2.5) * 2.5
				}
			}

			rationale := fmt.Sprintf("Deload applied: %.0f%% reduction (factor: %.2f)", redPct, factor)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "deload",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeTestMax:
			exName := ToString(node.Data["exercise_name"])
			if exName == "" {
				exName = ctx.ExerciseName
			}
			formula := ToString(node.Data["formula"])
			if formula == "" {
				formula = "epley"
			}
			var est1RM float64
			if ctx.ActiveSignal != nil && ctx.ActiveSignal.AMRAPReps > 0 && ctx.ActiveSignal.ActualLoad > 0 {
				// Epley formula: weight * (1 + reps / 30)
				est1RM = ctx.ActiveSignal.ActualLoad * (1.0 + float64(ctx.ActiveSignal.AMRAPReps)/30.0)
				est1RM = math.Round(est1RM/2.5) * 2.5
				nextState.TrainingMaxes[exName] = est1RM
			}

			rationale := fmt.Sprintf("Tested max for %s: calculated 1RM = %.1f kg using %s", exName, est1RM, formula)
			result.Transitions = append(result.Transitions, TransitionRecord{
				NodeID:    node.ID,
				NodeType:  node.Type,
				Action:    "testMax",
				Rationale: rationale,
			})

			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeMilestone:
			title := ToString(node.Data["title"])
			if title != "" {
				result.Milestones = append(result.Milestones, title)
			}
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}

		case NodeLoopEnd:
			loopVar := ToString(node.Data["loop_variable"])
			if loopVar == "" {
				loopVar = "cycle_count"
			}
			currVal, _ := ToInt(nextState.Variables[loopVar])
			endVal, _ := ToInt(node.Data["end_value"])
			if endVal == 0 {
				endVal, _ = ToInt(node.Data["max_iterations"])
			}
			step, _ := ToInt(node.Data["step"])
			if step == 0 {
				step = 1
			}

			currVal += step
			nextState.Variables[loopVar] = currVal

			if currVal <= endVal {
				// Branch back to loopStart
				loopStartNodeID := ToString(node.Data["loop_start_node_id"])
				if loopStartNodeID != "" {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: loopStartNodeID, Ctx: ctx})
				}
			} else {
				// Exit loop
				exitNodeID := ToString(node.Data["exit_node_id"])
				if exitNodeID != "" {
					queue = append(queue, struct {
						NodeID string
						Ctx    EvalContext
					}{NodeID: exitNodeID, Ctx: ctx})
				}
			}

		case NodeDayEnd:
			adv, _ := node.Data["advance_day"].(bool)
			nextDay := ToString(node.Data["next_day_id"])
			if adv {
				if nextDay != "" {
					nextState.CurrentDayID = nextDay
				}
			}
			// End of execution path for this day
			continue

		default:
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, struct {
					NodeID string
					Ctx    EvalContext
				}{NodeID: edge.Target, Ctx: ctx})
			}
		}
	}

	return result, nil
}

func evaluateConditionNode(node *Node, state *GraphState, signal *WorkoutSessionLog) bool {
	leftOpKey := ToString(node.Data["left_operand"])
	operator := ToString(node.Data["operator"])
	rightVal := node.Data["right_operand"]

	leftVal := resolveOperand(leftOpKey, state, signal)
	return compareValues(leftVal, operator, rightVal)
}

func resolveOperand(key string, state *GraphState, signal *WorkoutSessionLog) any {
	clean := strings.TrimSpace(key)
	if strings.HasPrefix(clean, "signal.") && signal != nil {
		prop := strings.TrimPrefix(clean, "signal.")
		switch strings.ToLower(prop) {
		case "rpe":
			return signal.RPE
		case "rir":
			return signal.RIR
		case "failed":
			return signal.Failed
		case "amrap_reps":
			return signal.AMRAPReps
		case "sets_completed":
			return signal.SetsCompleted
		case "actual_load":
			return signal.ActualLoad
		case "target_load":
			return signal.TargetLoad
		}
	}
	if strings.HasPrefix(clean, "vars.") {
		prop := strings.TrimPrefix(clean, "vars.")
		return state.Variables[prop]
	}
	if strings.Contains(clean, ".load") {
		ex := strings.TrimSuffix(clean, ".load")
		if scoped := ScopedExerciseStateKey(state.CurrentDayID, ex); scoped != "" {
			if es, exists := state.ExerciseStates[scoped]; exists && es.Load > 0 {
				return es.Load
			}
		}
		if es, exists := state.ExerciseStates[ex]; exists && es.Load > 0 {
			return es.Load
		}
		for k, es := range state.ExerciseStates {
			if strings.EqualFold(k, ex) && es.Load > 0 {
				return es.Load
			}
		}
	}
	if v, exists := state.Variables[clean]; exists {
		return v
	}
	if tm, exists := state.TrainingMaxes[clean]; exists {
		return tm
	}
	if f, ok := ToFloat64(clean); ok {
		return f
	}
	return clean
}

func compareValues(left any, operator string, right any) bool {
	// Numeric comparison with floatEpsilon
	leftNum, leftIsNum := ToFloat64(left)
	rightNum, rightIsNum := ToFloat64(right)

	if leftIsNum && rightIsNum {
		switch operator {
		case "==":
			return math.Abs(leftNum-rightNum) < floatEpsilon
		case "!=":
			return math.Abs(leftNum-rightNum) >= floatEpsilon
		case "<":
			return leftNum < rightNum-floatEpsilon
		case "<=":
			return leftNum <= rightNum+floatEpsilon
		case ">":
			return leftNum > rightNum+floatEpsilon
		case ">=":
			return leftNum >= rightNum-floatEpsilon
		}
	}

	// String / Bool comparison
	leftStr := ToString(left)
	rightStr := ToString(right)
	switch operator {
	case "==":
		return strings.EqualFold(leftStr, rightStr)
	case "!=":
		return !strings.EqualFold(leftStr, rightStr)
	}

	return false
}

func applyStateOperation(vars map[string]any, key, op string, val any) {
	switch strings.ToLower(op) {
	case "set":
		vars[key] = val
	case "increment":
		curr, _ := ToFloat64(vars[key])
		delta, _ := ToFloat64(val)
		vars[key] = curr + delta
	case "decrement":
		curr, _ := ToFloat64(vars[key])
		delta, _ := ToFloat64(val)
		vars[key] = curr - delta
	case "toggle":
		if b, ok := vars[key].(bool); ok {
			vars[key] = !b
		} else {
			vars[key] = true
		}
	}
}

func cloneGraphState(s *GraphState) *GraphState {
	if s == nil {
		return &GraphState{
			Variables:      make(map[string]any),
			TrainingMaxes:  make(map[string]float64),
			ExerciseStates: make(map[string]ExerciseState),
			History:        make([]map[string]any, 0),
		}
	}

	cloned := &GraphState{
		CurrentDayID:   s.CurrentDayID,
		CycleCount:     s.CycleCount,
		WeekCount:      s.WeekCount,
		Variables:      make(map[string]any, len(s.Variables)),
		TrainingMaxes:  make(map[string]float64, len(s.TrainingMaxes)),
		ExerciseStates: make(map[string]ExerciseState, len(s.ExerciseStates)),
		History:        make([]map[string]any, len(s.History)),
		UpdatedAt:      s.UpdatedAt,
	}

	for k, v := range s.Variables {
		cloned.Variables[k] = v
	}
	for k, v := range s.TrainingMaxes {
		cloned.TrainingMaxes[k] = v
	}
	for k, v := range s.ExerciseStates {
		cloned.ExerciseStates[k] = v
	}
	copy(cloned.History, s.History)

	return cloned
}
