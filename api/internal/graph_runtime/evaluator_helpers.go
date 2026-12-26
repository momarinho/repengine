package graph_runtime

import (
	"math"
	"strings"
)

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
