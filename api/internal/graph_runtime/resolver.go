package graph_runtime

import (
	"fmt"
	"math"
	"strings"
)

// NodeContext stores pending modifier context to propagate across nodes (e.g. waveLoad, warmupSets).
type NodeContext struct {
	CalculatedLoad float64
	HasCalcLoad    bool
	Warmups        []WarmupSet
}

// ResolveDay produces a linearized workout prescription for the player.
func ResolveDay(graph *WorkflowGraph, state *GraphState, dayID string) (*ResolvedWorkoutDay, error) {
	if err := ValidateGraph(graph); err != nil {
		return nil, fmt.Errorf("invalid graph: %w", err)
	}

	if state == nil {
		state = &GraphState{
			CurrentDayID:   "day_1",
			CycleCount:     1,
			WeekCount:      1,
			Variables:      make(map[string]any),
			TrainingMaxes:  make(map[string]float64),
			ExerciseStates: make(map[string]ExerciseState),
		}
	}

	nodeMap := make(map[string]*Node, len(graph.Nodes))
	for i := range graph.Nodes {
		nodeMap[graph.Nodes[i].ID] = &graph.Nodes[i]
	}

	outgoingEdges := make(map[string][]Edge)
	for _, edge := range graph.Edges {
		outgoingEdges[edge.Source] = append(outgoingEdges[edge.Source], edge)
	}

	// 1. Locate the dayBlock node
	var targetDayNode *Node
	effectiveDayID := dayID
	if effectiveDayID == "" {
		effectiveDayID = state.CurrentDayID
	}

	for _, n := range graph.Nodes {
		if n.Type == NodeDayBlock {
			dID := ToString(n.Data["day_id"])
			if dID == "" {
				dID = n.ID
			}
			if dID == effectiveDayID || n.ID == effectiveDayID {
				targetDayNode = &n
				break
			}
		}
	}

	// If not found by specific day ID, pick the first dayBlock
	if targetDayNode == nil {
		for _, n := range graph.Nodes {
			if n.Type == NodeDayBlock {
				targetDayNode = &n
				break
			}
		}
	}

	if targetDayNode == nil {
		return nil, fmt.Errorf("no dayBlock found for day %s", effectiveDayID)
	}

	resDayID := ToString(targetDayNode.Data["day_id"])
	if resDayID == "" {
		resDayID = targetDayNode.ID
	}

	resolvedDay := &ResolvedWorkoutDay{
		DayID:            resDayID,
		DayName:          ToString(targetDayNode.Data["name"]),
		Subtitle:         ToString(targetDayNode.Data["subtitle"]),
		EstimatedMinutes: 0,
		Items:            make([]ResolvedWorkoutItem, 0),
	}
	if est, ok := ToInt(targetDayNode.Data["estimated_minutes"]); ok {
		resolvedDay.EstimatedMinutes = est
	}

	// Global equipment caps from start node if defined
	equipmentCaps := make(map[string]float64)
	sharedExercises := SharedExerciseNamesInGraph(graph)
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

	// 2. Traversal queue starting from dayBlock
	visited := make(map[string]int)
	queue := []string{targetDayNode.ID}
	steps := 0
	const maxTraversalSteps = 500

	nodeCtx := make(map[string]NodeContext)

	for len(queue) > 0 {
		steps++
		if steps > maxTraversalSteps {
			return nil, ErrInfiniteLoopDetected
		}

		currentID := queue[0]
		queue = queue[1:]

		visited[currentID]++
		if visited[currentID] > 50 {
			return nil, ErrInfiniteLoopDetected
		}

		currentNode := nodeMap[currentID]
		if currentNode == nil {
			continue
		}

		ctx := nodeCtx[currentID]

		// Process current node
		switch currentNode.Type {
		case NodeDayBlock:
			// Just route to next
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}

		case NodeExerciseBlock, NodeExercise:
			item := buildResolvedExercise(currentNode, state, resDayID, sharedExercises, equipmentCaps, ctx)
			resolvedDay.Items = append(resolvedDay.Items, item)
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}

		case NodeSuperset:
			item := buildResolvedSuperset(currentNode, state, resDayID, sharedExercises, equipmentCaps)
			resolvedDay.Items = append(resolvedDay.Items, item)
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}

		case NodeExerciseTimed:
			dur, _ := ToInt(currentNode.Data["duration"])
			exName := ToString(currentNode.Data["exercise_name"])
			exSlug := ToString(currentNode.Data["exercise_slug"])
			if exSlug == "" {
				exSlug = ResolveExerciseSlug(exName)
			}
			item := ResolvedWorkoutItem{
				NodeID:       currentNode.ID,
				Type:         "exercise_timed",
				ExerciseName: exName,
				ExerciseSlug: exSlug,
				Duration:     dur,
				Notes:        ToString(currentNode.Data["notes"]),
			}
			resolvedDay.Items = append(resolvedDay.Items, item)
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}

		case NodeRest:
			dur, _ := ToInt(currentNode.Data["duration"])
			if dur == 0 {
				dur, _ = ToInt(currentNode.Data["duration_seconds"])
			}
			if dur == 0 {
				dur, _ = ToInt(currentNode.Data["rest_seconds"])
			}
			item := ResolvedWorkoutItem{
				NodeID:      currentNode.ID,
				Type:        "rest",
				RestSeconds: dur,
			}
			resolvedDay.Items = append(resolvedDay.Items, item)
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}

		case NodeWaveLoad:
			// Computes load: percentage of TM rounded to round_to
			pct, _ := ToFloat64(currentNode.Data["percentage"])
			baseVar := ToString(currentNode.Data["base_variable"])
			roundTo, ok := ToFloat64(currentNode.Data["round_to"])
			if !ok || roundTo <= 0 {
				roundTo = 2.5
			}
			tm := state.TrainingMaxes[baseVar]
			if tm == 0 {
				if v, ok := ToFloat64(state.Variables[baseVar]); ok {
					tm = v
				}
			}
			calcLoad := (tm * pct) / 100.0
			calcLoad = math.Round(calcLoad/roundTo) * roundTo

			// Propagate to target nodes
			for _, edge := range outgoingEdges[currentID] {
				tCtx := nodeCtx[edge.Target]
				tCtx.CalculatedLoad = calcLoad
				tCtx.HasCalcLoad = true
				nodeCtx[edge.Target] = tCtx
				queue = append(queue, edge.Target)
			}

		case NodeWarmupSets:
			// Injects warmups
			var warmups []WarmupSet
			if rawSets, ok := currentNode.Data["sets_distribution"].([]any); ok {
				for i, s := range rawSets {
					if m, ok := s.(map[string]any); ok {
						p, _ := ToFloat64(m["pct"])
						r, _ := ToInt(m["reps"])
						warmups = append(warmups, WarmupSet{
							SetNumber:  i + 1,
							Percentage: p,
							Reps:       r,
						})
					}
				}
			}
			for _, edge := range outgoingEdges[currentID] {
				tCtx := nodeCtx[edge.Target]
				tCtx.Warmups = warmups
				nodeCtx[edge.Target] = tCtx
				queue = append(queue, edge.Target)
			}

		case NodeSwitchCase:
			varKey := ToString(currentNode.Data["variable_key"])
			val := ToString(state.Variables[varKey])
			// Match case
			foundMatch := false
			for _, edge := range outgoingEdges[currentID] {
				if strings.EqualFold(edge.SourceHandle, val) {
					queue = append(queue, edge.Target)
					foundMatch = true
					break
				}
			}
			if !foundMatch {
				for _, edge := range outgoingEdges[currentID] {
					if edge.SourceHandle == "default" || edge.SourceHandle == "" {
						queue = append(queue, edge.Target)
						break
					}
				}
			}

		case NodeIfCondition:
			matched := evaluateConditionNode(currentNode, state, nil)
			for _, edge := range outgoingEdges[currentID] {
				if (matched && (edge.SourceHandle == "true" || edge.SourceHandle == "success" || edge.SourceHandle == "")) ||
					(!matched && (edge.SourceHandle == "false" || edge.SourceHandle == "failed")) {
					queue = append(queue, edge.Target)
				}
			}

		case NodeIfFailed:
			// Pre-workout: follow the success / default / output branch to prescribe workout items
			for _, edge := range outgoingEdges[currentID] {
				h := strings.ToLower(edge.SourceHandle)
				if h == "success" || h == "output" || h == "" || h == "default" {
					queue = append(queue, edge.Target)
				}
			}

		case NodeDayEnd:
			// End of day path reached
			continue

		default:
			// Passthrough nodes like merge, milestone, programSetup
			for _, edge := range outgoingEdges[currentID] {
				queue = append(queue, edge.Target)
			}
		}
	}

	return resolvedDay, nil
}

func buildResolvedExercise(node *Node, state *GraphState, dayID string, sharedExercises map[string]bool, equipmentCaps map[string]float64, ctx NodeContext) ResolvedWorkoutItem {
	exName := ToString(node.Data["exercise_name"])
	sets, _ := ToInt(node.Data["sets"])
	if sets == 0 {
		sets = 3
	}
	reps := ToString(node.Data["reps"])
	if reps == "" {
		reps = "5"
	}
	minReps, _ := ToInt(node.Data["min_reps"])
	maxReps, _ := ToInt(node.Data["max_reps"])
	rest, _ := ToInt(node.Data["rest_seconds"])
	rpe, _ := ToFloat64(node.Data["target_rpe"])
	unit := ToString(node.Data["load_unit"])
	if unit == "" {
		unit = "kg"
	}
	notes := ToString(node.Data["notes"])

	targetLoad, _ := ToFloat64(node.Data["target_load"])
	if !nodeHasLoad(node.Data) {
		if l, ok := ToFloat64(node.Data["load"]); ok {
			targetLoad = l
		}
	}
	if ctx.HasCalcLoad {
		targetLoad = ctx.CalculatedLoad
	}

	// Consult user progression state (strictly isolated by workout day when shared)
	if exState, exists := GetDayExerciseState(state, dayID, exName, sharedExercises); exists {
		if exState.Load > 0 {
			targetLoad = exState.Load
		}
		if exState.Sets > 0 {
			sets = exState.Sets
		}
		if exState.Reps != "" {
			reps = exState.Reps
		}
		if exState.MinReps > 0 {
			minReps = exState.MinReps
		}
		if exState.MaxReps > 0 {
			maxReps = exState.MaxReps
		}
	}

	// Check equipment cap
	eqCap, _ := ToFloat64(node.Data["max_load"])
	if eqCap == 0 {
		eqCap, _ = ToFloat64(node.Data["equipment_cap"])
	}
	if eqCap == 0 {
		// check global equipment caps
		if c, ok := equipmentCaps["barbell"]; ok && strings.Contains(strings.ToLower(exName), "barbell") {
			eqCap = c
		}
	}

	atCap := false
	if eqCap > 0 && targetLoad >= eqCap {
		targetLoad = eqCap
		atCap = true
	}

	// Warmup sets calculation with actual target load
	var computedWarmups []WarmupSet
	if len(ctx.Warmups) > 0 {
		for _, w := range ctx.Warmups {
			wLoad := math.Round((targetLoad*w.Percentage/100.0)/2.5) * 2.5
			computedWarmups = append(computedWarmups, WarmupSet{
				SetNumber:  w.SetNumber,
				Percentage: w.Percentage,
				Load:       wLoad,
				Reps:       w.Reps,
			})
		}
	}

	exSlug := ToString(node.Data["exercise_slug"])
	if exSlug == "" {
		exSlug = ResolveExerciseSlug(exName)
	}

	return ResolvedWorkoutItem{
		NodeID:         node.ID,
		Type:           "exercise",
		ExerciseName:   exName,
		ExerciseSlug:   exSlug,
		TargetLoad:     targetLoad,
		LoadUnit:       unit,
		Sets:           sets,
		TargetReps:     reps,
		MinReps:        minReps,
		MaxReps:        maxReps,
		TargetRPE:      rpe,
		RestSeconds:    rest,
		Notes:          notes,
		EquipmentCap:   eqCap,
		AtEquipmentCap: atCap,
		WarmupSets:     computedWarmups,
	}
}

func buildResolvedSuperset(node *Node, state *GraphState, dayID string, sharedExercises map[string]bool, equipmentCaps map[string]float64) ResolvedWorkoutItem {
	exAName := ToString(node.Data["exercise_a_name"])
	exBName := ToString(node.Data["exercise_b_name"])
	sets, _ := ToInt(node.Data["sets"])
	if sets == 0 {
		sets = 3
	}
	repsA := ToString(node.Data["reps_a"])
	repsB := ToString(node.Data["reps_b"])
	minRepsA, _ := ToInt(node.Data["min_reps_a"])
	maxRepsA, _ := ToInt(node.Data["max_reps_a"])
	minRepsB, _ := ToInt(node.Data["min_reps_b"])
	maxRepsB, _ := ToInt(node.Data["max_reps_b"])
	rest, _ := ToInt(node.Data["rest_seconds"])
	unitA := ToString(node.Data["load_unit_a"])
	unitB := ToString(node.Data["load_unit_b"])
	if unitA == "" {
		unitA = "kg"
	}
	if unitB == "" {
		unitB = "kg"
	}

	loadA, _ := ToFloat64(node.Data["start_load_a"])
	loadB, _ := ToFloat64(node.Data["start_load_b"])

	if exStateA, exists := GetDayExerciseState(state, dayID, exAName, sharedExercises); exists {
		if exStateA.Load > 0 {
			loadA = exStateA.Load
		}
		if exStateA.Sets > sets {
			sets = exStateA.Sets
		}
		if exStateA.Reps != "" {
			repsA = exStateA.Reps
		}
		if exStateA.MinReps > 0 {
			minRepsA = exStateA.MinReps
		}
		if exStateA.MaxReps > 0 {
			maxRepsA = exStateA.MaxReps
		}
	}
	if exStateB, exists := GetDayExerciseState(state, dayID, exBName, sharedExercises); exists {
		if exStateB.Load > 0 {
			loadB = exStateB.Load
		}
		if exStateB.Sets > sets {
			sets = exStateB.Sets
		}
		if exStateB.Reps != "" {
			repsB = exStateB.Reps
		}
		if exStateB.MinReps > 0 {
			minRepsB = exStateB.MinReps
		}
		if exStateB.MaxReps > 0 {
			maxRepsB = exStateB.MaxReps
		}
	}

	capA, _ := ToFloat64(node.Data["max_load_a"])
	capB, _ := ToFloat64(node.Data["max_load_b"])

	atCapA := false
	if capA > 0 && loadA >= capA {
		loadA = capA
		atCapA = true
	}
	atCapB := false
	if capB > 0 && loadB >= capB {
		loadB = capB
		atCapB = true
	}

	exASlug := ToString(node.Data["exercise_a_slug"])
	if exASlug == "" {
		exASlug = ResolveExerciseSlug(exAName)
	}
	exBSlug := ToString(node.Data["exercise_b_slug"])
	if exBSlug == "" {
		exBSlug = ResolveExerciseSlug(exBName)
	}

	return ResolvedWorkoutItem{
		NodeID:          node.ID,
		Type:            "superset",
		ExerciseAName:   exAName,
		ExerciseASlug:   exASlug,
		ExerciseBName:   exBName,
		ExerciseBSlug:   exBSlug,
		TargetLoadA:     loadA,
		TargetLoadB:     loadB,
		LoadUnitA:       unitA,
		LoadUnitB:       unitB,
		Sets:            sets,
		RepsA:           repsA,
		RepsB:           repsB,
		MinRepsA:        minRepsA,
		MaxRepsA:        maxRepsA,
		MinRepsB:        minRepsB,
		MaxRepsB:        maxRepsB,
		EquipmentCapA:   capA,
		EquipmentCapB:   capB,
		AtEquipmentCapA: atCapA,
		AtEquipmentCapB: atCapB,
		RestSeconds:     rest,
		Notes:           ToString(node.Data["notes"]),
	}
}

func nodeHasLoad(data map[string]any) bool {
	_, ok := data["target_load"]
	return ok
}
