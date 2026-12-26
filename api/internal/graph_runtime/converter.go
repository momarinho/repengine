package graph_runtime

import (
	"fmt"
	"strings"
)

// LegacyBlock mirrors a block stored in workflow_blocks.
type LegacyBlock struct {
	ID           int            `json:"id"`
	NodeTypeSlug string         `json:"node_type_slug"`
	Position     int            `json:"position"`
	Data         map[string]any `json:"data"`
}

// ConvertBlocksToGraph converts legacy v1 sequential workflow blocks into an executable v2 WorkflowGraph.
func ConvertBlocksToGraph(workflowName, description string, blocks []LegacyBlock) *WorkflowGraph {
	graph := &WorkflowGraph{
		Version:     "2.0",
		Name:        workflowName,
		Description: description,
		Nodes:       make([]Node, 0),
		Edges:       make([]Edge, 0),
		Variables:   make(map[string]any),
	}

	startX := 80.0
	startY := 200.0
	columnWidth := 380.0
	branchColumnWidth := 740.0
	columnGap := 100.0
	nodeWidth := 320.0
	nodeSpacingY := 44.0

	startNode := Node{
		ID:   "node_start",
		Type: NodeStart,
		Position: Position{
			X: startX + (columnWidth-200.0)/2.0,
			Y: 22.0,
		},
		Data: map[string]any{
			"equipment_caps": map[string]any{
				"barbell": 72.0,
			},
		},
	}
	graph.Nodes = append(graph.Nodes, startNode)

	currentDayIndex := 0
	var currentDayNodeID string
	var lastNodeID string = "node_start"
	var currentChildY float64 = startY + 150.0
	var currentDayNodeIdx int = -1
	currentDayX := startX
	dayHasBranch := false

	// Helper to add edge with explicit sourceHandle
	edgeCounter := 1
	addEdgeHandle := func(src, tgt, handle string) {
		if handle == "" {
			handle = "output"
		}
		graph.Edges = append(graph.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCounter),
			Source:       src,
			Target:       tgt,
			SourceHandle: handle,
			TargetHandle: "input",
		})
		edgeCounter++
	}
	addEdge := func(src, tgt string) {
		addEdgeHandle(src, tgt, "output")
	}

	closeCurrentDay := func() {
		if currentDayNodeID == "" {
			return
		}
		endID := fmt.Sprintf("node_day_end_%d", currentDayIndex)
		childX := currentDayX + (columnWidth-nodeWidth)/2.0
		childY := currentChildY
		currentChildY += 108.0 + nodeSpacingY

		endNode := Node{
			ID:       endID,
			Type:     NodeDayEnd,
			ParentID: currentDayNodeID,
			Position: Position{X: childX, Y: childY},
			Data: map[string]any{
				"label":       fmt.Sprintf("Day %d Complete", currentDayIndex),
				"advance_day": true,
			},
		}
		graph.Nodes = append(graph.Nodes, endNode)
		if lastNodeID != "" && lastNodeID != endID {
			addEdge(lastNodeID, endID)
		}
		lastNodeID = endID

		dayWidth := columnWidth
		if dayHasBranch {
			dayWidth = branchColumnWidth
		}
		totalHeight := currentChildY - startY + 30.0
		if totalHeight < 480.0 {
			totalHeight = 480.0
		}
		if currentDayNodeIdx >= 0 && currentDayNodeIdx < len(graph.Nodes) {
			graph.Nodes[currentDayNodeIdx].Data["width"] = dayWidth
			graph.Nodes[currentDayNodeIdx].Data["height"] = totalHeight
		}
		currentDayX += dayWidth + columnGap
	}

	ensureDayBlock := func(title, subtitle string) string {
		closeCurrentDay()

		currentDayIndex++
		dayID := fmt.Sprintf("day_%d", currentDayIndex)
		nodeID := fmt.Sprintf("node_day_%d", currentDayIndex)
		currentChildY = startY + 150.0
		dayHasBranch = false

		dayX := currentDayX
		dayY := startY

		dName := title
		if dName == "" {
			dName = fmt.Sprintf("Day %d", currentDayIndex)
		}

		dayNode := Node{
			ID:       nodeID,
			Type:     NodeDayBlock,
			Position: Position{X: dayX, Y: dayY},
			Data: map[string]any{
				"day_id":            dayID,
				"name":              dName,
				"subtitle":          subtitle,
				"width":             columnWidth,
				"height":            480.0,
				"estimated_minutes": 60,
			},
		}
		currentDayNodeIdx = len(graph.Nodes)
		graph.Nodes = append(graph.Nodes, dayNode)

		if lastNodeID != "" {
			addEdge(lastNodeID, nodeID)
		}
		lastNodeID = nodeID
		currentDayNodeID = nodeID
		return nodeID
	}

	// Helper to append Flow Control + Progression branches after an exercise/superset
	progCounter := 1
	appendProgressionChain := func(exName string, sets int, reps string, inc float64, maxLoad float64, failSeq string, minAmrap int) {
		if exName == "" || (inc <= 0 && failSeq == "" && minAmrap <= 0) {
			return
		}
		dayHasBranch = true
		pIdx := progCounter
		progCounter++

		mainX := currentDayX + (columnWidth-nodeWidth)/2.0
		sideX := mainX + nodeWidth + 50.0
		mergeTargets := make([]string, 0, 3)

		// Optional equipment cap check before progression
		if maxLoad > 0 {
			capID := fmt.Sprintf("node_cap_%d", pIdx)
			mileID := fmt.Sprintf("node_mile_%d", pIdx)
			capY := currentChildY
			currentChildY += 126.0 + nodeSpacingY

			graph.Nodes = append(graph.Nodes, Node{
				ID:       capID,
				Type:     NodeIfCondition,
				ParentID: currentDayNodeID,
				Position: Position{X: mainX, Y: capY},
				Data: map[string]any{
					"name":          fmt.Sprintf("%s >= %gkg?", exName, maxLoad),
					"left_operand":  fmt.Sprintf("%s.load", exName),
					"operator":      ">=",
					"right_operand": maxLoad,
				},
			})
			addEdge(lastNodeID, capID)

			graph.Nodes = append(graph.Nodes, Node{
				ID:       mileID,
				Type:     NodeMilestone,
				ParentID: currentDayNodeID,
				Position: Position{X: sideX, Y: capY + 130.0},
				Data: map[string]any{
					"title":       fmt.Sprintf("%s %gkg Cap Reached!", exName, maxLoad),
					"description": "Equipment cap reached. Expand reps or transition variation.",
				},
			})
			addEdgeHandle(capID, mileID, "true")
			mergeTargets = append(mergeTargets, mileID)
			lastNodeID = capID
		}

		// Condition/check node
		checkID := fmt.Sprintf("node_chk_%d", pIdx)
		succID := fmt.Sprintf("node_adj_ok_%d", pIdx)
		failID := fmt.Sprintf("node_adj_fail_%d", pIdx)
		mergeID := fmt.Sprintf("node_merge_%d", pIdx)

		chkY := currentChildY
		adjY := chkY + 100.0 + nodeSpacingY
		mergeY := adjY + 108.0 + nodeSpacingY
		currentChildY = mergeY + 94.0 + nodeSpacingY

		var succHandle, failHandle string
		if minAmrap > 0 {
			graph.Nodes = append(graph.Nodes, Node{
				ID:       checkID,
				Type:     NodeIfCondition,
				ParentID: currentDayNodeID,
				Position: Position{X: mainX, Y: chkY},
				Data: map[string]any{
					"name":          fmt.Sprintf("%s AMRAP >= %d?", exName, minAmrap),
					"left_operand":  "signal.amrap_reps",
					"operator":      ">=",
					"right_operand": minAmrap,
				},
			})
			succHandle = "true"
			failHandle = "false"
		} else {
			graph.Nodes = append(graph.Nodes, Node{
				ID:       checkID,
				Type:     NodeIfFailed,
				ParentID: currentDayNodeID,
				Position: Position{X: mainX, Y: chkY},
				Data: map[string]any{
					"name":          fmt.Sprintf("Hit %dx%s %s?", sets, reps, exName),
					"exercise_name": exName,
				},
			})
			succHandle = "success"
			failHandle = "failed"
		}

		if maxLoad > 0 {
			addEdgeHandle(lastNodeID, checkID, "false")
		} else {
			addEdge(lastNodeID, checkID)
		}

		// Success branch: increment load
		graph.Nodes = append(graph.Nodes, Node{
			ID:       succID,
			Type:     NodeAdjustWeight,
			ParentID: currentDayNodeID,
			Position: Position{X: mainX, Y: adjY},
			Data: map[string]any{
				"exercise_name": exName,
				"delta":         inc,
				"equipment_cap": maxLoad,
			},
		})
		addEdgeHandle(checkID, succID, succHandle)
		mergeTargets = append(mergeTargets, succID)

		// Fail branch: change stage (if GZCLP fail_sequence) or repeat load
		if failSeq != "" {
			nextStage := "stage_2"
			nextSets := sets
			nextReps := reps
			parts := strings.Split(failSeq, "->")
			if len(parts) > 1 {
				nextStage = strings.TrimSpace(parts[1])
				if sParts := strings.SplitN(strings.ToLower(nextStage), "x", 2); len(sParts) == 2 {
					if sv, ok := ToInt(strings.TrimSpace(sParts[0])); ok && sv > 0 {
						nextSets = sv
					}
					nextReps = strings.TrimSpace(sParts[1])
				}
			}
			graph.Nodes = append(graph.Nodes, Node{
				ID:       failID,
				Type:     NodeChangeStage,
				ParentID: currentDayNodeID,
				Position: Position{X: sideX, Y: adjY},
				Data: map[string]any{
					"exercise_name": exName,
					"new_stage":     nextStage,
					"sets":          nextSets,
					"reps":          nextReps,
				},
			})
		} else {
			graph.Nodes = append(graph.Nodes, Node{
				ID:       failID,
				Type:     NodeAdjustWeight,
				ParentID: currentDayNodeID,
				Position: Position{X: sideX, Y: adjY},
				Data: map[string]any{
					"exercise_name": exName,
					"delta":         0.0,
					"equipment_cap": maxLoad,
					"notes":         "Repeat load next session",
				},
			})
		}
		addEdgeHandle(checkID, failID, failHandle)
		mergeTargets = append(mergeTargets, failID)

		graph.Nodes = append(graph.Nodes, Node{
			ID:       mergeID,
			Type:     NodeMerge,
			ParentID: currentDayNodeID,
			Position: Position{X: mainX, Y: mergeY},
			Data: map[string]any{
				"name": fmt.Sprintf("%s Progression Done", exName),
			},
		})
		for _, mt := range mergeTargets {
			addEdge(mt, mergeID)
		}
		lastNodeID = mergeID
	}

	for i, b := range blocks {
		slug := strings.ToLower(b.NodeTypeSlug)
		switch slug {
		case "section":
			kind := ToString(b.Data["kind"])
			if kind == "day" || kind == "" || currentDayNodeID == "" {
				title := ToString(b.Data["title"])
				subtitle := ToString(b.Data["subtitle"])
				ensureDayBlock(title, subtitle)
			}

		case "exercise", "linear_progression":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			childY := currentChildY
			currentChildY += 145.0 + nodeSpacingY

			nodeID := fmt.Sprintf("node_ex_%d", i+1)
			exName := ToString(b.Data["exercise_name"])
			sets, _ := ToInt(b.Data["sets"])
			if sets <= 0 {
				sets = 3
			}
			reps := ToString(b.Data["reps"])
			if reps == "" {
				reps = "5"
			}
			targetLoad, _ := ToFloat64(b.Data["target_load"])
			if targetLoad == 0 {
				targetLoad, _ = ToFloat64(b.Data["load"])
			}
			if targetLoad == 0 {
				targetLoad, _ = ToFloat64(b.Data["load_value"])
			}
			unit := ToString(b.Data["load_unit"])
			if unit == "" {
				unit = "kg"
			}
			restSec, _ := ToInt(b.Data["rest_seconds"])
			if restSec <= 0 {
				restSec = 90
			}
			notes := ToString(b.Data["notes"])

			// Extract progression rules to convert into explicit Flow/Progression nodes
			inc, _ := ToFloat64(b.Data["increment"])
			maxLoad, _ := ToFloat64(b.Data["max_load"])
			progType := strings.ToLower(ToString(b.Data["progression_type"]))
			failSeq := ""
			minAmrap := 0
			if prog, ok := b.Data["progression"].(map[string]any); ok && prog != nil {
				if pType := strings.ToLower(ToString(prog["type"])); pType != "" {
					progType = pType
				}
				if v, ok := ToFloat64(prog["increment"]); ok && v > 0 {
					inc = v
				}
				if v, ok := ToFloat64(prog["max_load"]); ok && v > 0 {
					maxLoad = v
				}
				if fs := ToString(prog["fail_sequence"]); fs != "" {
					failSeq = fs
				}
				if am, ok := ToInt(prog["min_amrap_reps"]); ok && am > 0 {
					minAmrap = am
				}
			}
			if progType == "none" {
				inc = 0
				failSeq = ""
				minAmrap = 0
			}

			exData := map[string]any{
				"exercise_name": exName,
				"sets":          sets,
				"reps":          reps,
				"target_load":   targetLoad,
				"load_unit":     unit,
				"rest_seconds":  restSec,
				"notes":         notes,
			}
			if exSlug := ToString(b.Data["exercise_slug"]); exSlug != "" {
				exData["exercise_slug"] = exSlug
			} else {
				ApplyExerciseSlugsToMap(exData, "exercise")
			}

			exNode := Node{
				ID:       nodeID,
				Type:     NodeExerciseBlock,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     exData,
			}
			graph.Nodes = append(graph.Nodes, exNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

			if inc > 0 || failSeq != "" || minAmrap > 0 {
				appendProgressionChain(exName, sets, reps, inc, maxLoad, failSeq, minAmrap)
			}

		case "superset":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			childY := currentChildY
			currentChildY += 140.0 + nodeSpacingY

			nodeID := fmt.Sprintf("node_super_%d", i+1)
			exAName := ToString(b.Data["exercise_a_name"])
			exBName := ToString(b.Data["exercise_b_name"])
			sets, _ := ToInt(b.Data["sets"])
			if sets <= 0 {
				sets = 3
			}
			repsA := ToString(b.Data["reps_a"])
			repsB := ToString(b.Data["reps_b"])
			startLoadA, _ := ToFloat64(b.Data["start_load_a"])
			startLoadB, _ := ToFloat64(b.Data["start_load_b"])
			unitA := ToString(b.Data["load_unit_a"])
			if unitA == "" {
				unitA = "kg"
			}
			unitB := ToString(b.Data["load_unit_b"])
			if unitB == "" {
				unitB = "kg"
			}
			restSec, _ := ToInt(b.Data["rest_seconds"])
			if restSec <= 0 {
				restSec = 90
			}

			incA, _ := ToFloat64(b.Data["increment_a"])
			maxLoadA, _ := ToFloat64(b.Data["max_load_a"])
			if progA, ok := b.Data["progression_a"].(map[string]any); ok && progA != nil {
				if v, ok := ToFloat64(progA["increment"]); ok && v > 0 {
					incA = v
				}
				if v, ok := ToFloat64(progA["max_load"]); ok && v > 0 {
					maxLoadA = v
				}
			}
			incB, _ := ToFloat64(b.Data["increment_b"])
			maxLoadB, _ := ToFloat64(b.Data["max_load_b"])
			if progB, ok := b.Data["progression_b"].(map[string]any); ok && progB != nil {
				if v, ok := ToFloat64(progB["increment"]); ok && v > 0 {
					incB = v
				}
				if v, ok := ToFloat64(progB["max_load"]); ok && v > 0 {
					maxLoadB = v
				}
			}

			superTitle := ToString(b.Data["name"])
			if superTitle == "" && exAName != "" && exBName != "" {
				superTitle = fmt.Sprintf("Superset: %s & %s", exAName, exBName)
			}

			superData := map[string]any{
				"name":            superTitle,
				"exercise_a_name": exAName,
				"exercise_b_name": exBName,
				"sets":            sets,
				"reps_a":          repsA,
				"reps_b":          repsB,
				"start_load_a":    startLoadA,
				"start_load_b":    startLoadB,
				"load_unit_a":     unitA,
				"load_unit_b":     unitB,
				"rest_seconds":    restSec,
				"notes":           ToString(b.Data["notes"]),
			}
			if slugA := ToString(b.Data["exercise_a_slug"]); slugA != "" {
				superData["exercise_a_slug"] = slugA
			}
			if slugB := ToString(b.Data["exercise_b_slug"]); slugB != "" {
				superData["exercise_b_slug"] = slugB
			}
			ApplyExerciseSlugsToMap(superData, NodeSuperset)

			superNode := Node{
				ID:       nodeID,
				Type:     NodeSuperset,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     superData,
			}
			graph.Nodes = append(graph.Nodes, superNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

			if incA > 0 {
				appendProgressionChain(exAName, sets, repsA, incA, maxLoadA, "", 0)
			}
			if incB > 0 {
				appendProgressionChain(exBName, sets, repsB, incB, maxLoadB, "", 0)
			}

		case "wave":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			dayHasBranch = true
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			sideX := childX + nodeWidth + 50.0
			exName := ToString(b.Data["exercise_name"])
			restSec, _ := ToInt(b.Data["rest_seconds"])
			if restSec <= 0 {
				restSec = 180
			}
			w1Reps := ToString(b.Data["week_1_reps"])
			if w1Reps == "" {
				w1Reps = "5/5/5+"
			}

			waveY := currentChildY
			currentChildY += 108.0 + nodeSpacingY
			waveID := fmt.Sprintf("node_wave_%d", i+1)
			waveData := make(map[string]any, len(b.Data)+3)
			for k, v := range b.Data {
				waveData[k] = v
			}
			waveData["base_variable"] = fmt.Sprintf("%s_TM", exName)
			waveData["percentage"] = 85.0
			waveData["round_to"] = 2.5

			graph.Nodes = append(graph.Nodes, Node{
				ID:       waveID,
				Type:     NodeWaveLoad,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: waveY},
				Data:     waveData,
			})
			addEdge(lastNodeID, waveID)

			exY := currentChildY
			currentChildY += 145.0 + nodeSpacingY
			exID := fmt.Sprintf("node_wave_ex_%d", i+1)
			waveExData := map[string]any{
				"exercise_name": exName,
				"sets":          3,
				"reps":          w1Reps,
				"target_load":   0.0,
				"load_unit":     "kg",
				"rest_seconds":  restSec,
				"notes":         ToString(b.Data["notes"]),
			}
			if exSlug := ToString(b.Data["exercise_slug"]); exSlug != "" {
				waveExData["exercise_slug"] = exSlug
			} else {
				ApplyExerciseSlugsToMap(waveExData, "exercise")
			}
			ApplyExerciseSlugsToMap(waveData, "wave")

			graph.Nodes = append(graph.Nodes, Node{
				ID:       exID,
				Type:     NodeExerciseBlock,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: exY},
				Data:     waveExData,
			})
			addEdge(waveID, exID)

			// 5/3/1 end-of-cycle Training Max adjustment
			chkID := fmt.Sprintf("node_wave_chk_%d", i+1)
			tmOkID := fmt.Sprintf("node_wave_tm_ok_%d", i+1)
			tmFailID := fmt.Sprintf("node_wave_tm_fail_%d", i+1)
			mergeID := fmt.Sprintf("node_wave_merge_%d", i+1)

			chkY := currentChildY
			tmY := chkY + 100.0 + nodeSpacingY
			mergeY := tmY + 108.0 + nodeSpacingY
			currentChildY = mergeY + 94.0 + nodeSpacingY

			graph.Nodes = append(graph.Nodes, Node{
				ID:       chkID,
				Type:     NodeIfFailed,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: chkY},
				Data: map[string]any{
					"name":          fmt.Sprintf("Hit %s 5/3/1 Targets?", exName),
					"exercise_name": exName,
				},
			})
			addEdge(exID, chkID)

			graph.Nodes = append(graph.Nodes, Node{
				ID:       tmOkID,
				Type:     NodeAdjustTM,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: tmY},
				Data: map[string]any{
					"lift_name": exName,
					"delta":     2.5,
				},
			})
			addEdgeHandle(chkID, tmOkID, "success")

			graph.Nodes = append(graph.Nodes, Node{
				ID:       tmFailID,
				Type:     NodeAdjustTM,
				ParentID: currentDayNodeID,
				Position: Position{X: sideX, Y: tmY},
				Data: map[string]any{
					"lift_name": exName,
					"delta":     0.0,
					"notes":     "Maintain Training Max",
				},
			})
			addEdgeHandle(chkID, tmFailID, "failed")

			graph.Nodes = append(graph.Nodes, Node{
				ID:       mergeID,
				Type:     NodeMerge,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: mergeY},
				Data: map[string]any{
					"name": fmt.Sprintf("%s Wave Done", exName),
				},
			})
			addEdge(tmOkID, mergeID)
			addEdge(tmFailID, mergeID)
			lastNodeID = mergeID

		case "deload":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			childY := currentChildY
			currentChildY += 108.0 + nodeSpacingY

			nodeID := fmt.Sprintf("node_deload_%d", i+1)
			deloadNode := Node{
				ID:       nodeID,
				Type:     NodeDeload,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, deloadNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "exercise_timed":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			childY := currentChildY
			currentChildY += 105.0 + nodeSpacingY

			nodeID := fmt.Sprintf("node_timed_%d", i+1)
			timedData := make(map[string]any, len(b.Data)+1)
			for k, v := range b.Data {
				timedData[k] = v
			}
			ApplyExerciseSlugsToMap(timedData, "exercise_timed")
			timedNode := Node{
				ID:       nodeID,
				Type:     NodeExerciseTimed,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     timedData,
			}
			graph.Nodes = append(graph.Nodes, timedNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "rest":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			childX := currentDayX + (columnWidth-nodeWidth)/2.0
			childY := currentChildY
			currentChildY += 108.0 + nodeSpacingY

			nodeID := fmt.Sprintf("node_rest_%d", i+1)
			restNode := Node{
				ID:       nodeID,
				Type:     NodeRest,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, restNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID
		}
	}

	// Close the final day
	closeCurrentDay()

	return graph
}

// ConvertGraphToBlocks extracts legacy sequential blocks from a WorkflowGraph for bidirectional sync.
