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
	startY := 100.0
	columnWidth := 380.0
	columnGap := 80.0
	nodeWidth := 300.0
	nodeSpacingY := 130.0

	startNode := Node{
		ID:   "node_start",
		Type: NodeStart,
		Position: Position{
			X: startX + (columnWidth-200.0)/2.0,
			Y: 30.0,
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
	var currentChildIndex int
	var currentDayNodeIdx int = -1

	// Helper to add edge
	edgeCounter := 1
	addEdge := func(src, tgt string) {
		graph.Edges = append(graph.Edges, Edge{
			ID:           fmt.Sprintf("e_%d", edgeCounter),
			Source:       src,
			Target:       tgt,
			SourceHandle: "output",
			TargetHandle: "input",
		})
		edgeCounter++
	}

	closeCurrentDay := func() {
		if currentDayNodeID == "" {
			return
		}
		endID := fmt.Sprintf("node_day_end_%d", currentDayIndex)
		dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
		childX := dayX + (columnWidth-nodeWidth)/2.0
		childY := startY + 85.0 + float64(currentChildIndex)*nodeSpacingY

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

		totalHeight := childY - startY + 50.0
		if totalHeight < 480.0 {
			totalHeight = 480.0
		}
		if currentDayNodeIdx >= 0 && currentDayNodeIdx < len(graph.Nodes) {
			graph.Nodes[currentDayNodeIdx].Data["width"] = columnWidth
			graph.Nodes[currentDayNodeIdx].Data["height"] = totalHeight
		}
	}

	ensureDayBlock := func(title, subtitle string) string {
		closeCurrentDay()

		currentDayIndex++
		dayID := fmt.Sprintf("day_%d", currentDayIndex)
		nodeID := fmt.Sprintf("node_day_%d", currentDayIndex)
		currentChildIndex = 0

		dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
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

		case "exercise":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
			childX := dayX + (columnWidth-nodeWidth)/2.0
			childY := startY + 85.0 + float64(currentChildIndex)*nodeSpacingY
			currentChildIndex++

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
			maxLoad, _ := ToFloat64(b.Data["max_load"])
			inc, _ := ToFloat64(b.Data["increment"])
			if inc <= 0 {
				inc = 2.5
			}
			minReps, _ := ToInt(b.Data["min_reps"])
			maxReps, _ := ToInt(b.Data["max_reps"])

			exNode := Node{
				ID:       nodeID,
				Type:     NodeExerciseBlock,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data: map[string]any{
					"exercise_name":    exName,
					"sets":             sets,
					"reps":             reps,
					"min_reps":         minReps,
					"max_reps":         maxReps,
					"target_load":      targetLoad,
					"load_unit":        unit,
					"rest_seconds":     restSec,
					"notes":            notes,
					"max_load":         maxLoad,
					"increment":        inc,
					"progression_type": ToString(b.Data["progression_type"]),
				},
			}
			graph.Nodes = append(graph.Nodes, exNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "superset":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
			childX := dayX + (columnWidth-nodeWidth)/2.0
			childY := startY + 85.0 + float64(currentChildIndex)*nodeSpacingY
			currentChildIndex++

			nodeID := fmt.Sprintf("node_super_%d", i+1)
			superNode := Node{
				ID:       nodeID,
				Type:     NodeSuperset,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, superNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "exercise_timed":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
			childX := dayX + (columnWidth-nodeWidth)/2.0
			childY := startY + 85.0 + float64(currentChildIndex)*nodeSpacingY
			currentChildIndex++

			nodeID := fmt.Sprintf("node_timed_%d", i+1)
			timedNode := Node{
				ID:       nodeID,
				Type:     NodeExerciseTimed,
				ParentID: currentDayNodeID,
				Position: Position{X: childX, Y: childY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, timedNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "rest":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			dayX := startX + float64(currentDayIndex-1)*(columnWidth+columnGap)
			childX := dayX + (columnWidth-nodeWidth)/2.0
			childY := startY + 85.0 + float64(currentChildIndex)*nodeSpacingY
			currentChildIndex++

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
func ConvertGraphToBlocks(graph *WorkflowGraph) []LegacyBlock {
	if graph == nil || len(graph.Nodes) == 0 {
		return nil
	}

	nodeMap := make(map[string]*Node, len(graph.Nodes))
	for i := range graph.Nodes {
		nodeMap[graph.Nodes[i].ID] = &graph.Nodes[i]
	}

	outgoingEdges := make(map[string][]Edge)
	for _, edge := range graph.Edges {
		outgoingEdges[edge.Source] = append(outgoingEdges[edge.Source], edge)
	}

	// Find all dayBlock nodes
	var dayNodes []*Node
	for i := range graph.Nodes {
		if graph.Nodes[i].Type == NodeDayBlock {
			dayNodes = append(dayNodes, &graph.Nodes[i])
		}
	}

	var blocks []LegacyBlock
	pos := 0

	addBlock := func(slug string, data map[string]any) {
		cleanData := make(map[string]any, len(data))
		for k, v := range data {
			cleanData[k] = v
		}
		blocks = append(blocks, LegacyBlock{
			NodeTypeSlug: slug,
			Position:     pos,
			Data:         cleanData,
		})
		pos++
	}

	visited := make(map[string]bool)

	for _, day := range dayNodes {
		dayTitle := ToString(day.Data["name"])
		if dayTitle == "" {
			dayTitle = ToString(day.Data["day_id"])
		}
		if dayTitle == "" {
			dayTitle = "Workout Day"
		}
		daySubtitle := ToString(day.Data["subtitle"])

		addBlock("section", map[string]any{
			"kind":     "day",
			"title":    dayTitle,
			"subtitle": daySubtitle,
		})

		// Traverse forward from dayBlock
		queue := []string{day.ID}
		for len(queue) > 0 {
			currID := queue[0]
			queue = queue[1:]

			for _, edge := range outgoingEdges[currID] {
				tgtID := edge.Target
				if visited[tgtID] {
					continue
				}
				tgtNode := nodeMap[tgtID]
				if tgtNode == nil {
					continue
				}

				switch tgtNode.Type {
				case NodeExerciseBlock, NodeExercise:
					visited[tgtID] = true
					addBlock("exercise", tgtNode.Data)
					queue = append(queue, tgtID)

				case NodeSuperset:
					visited[tgtID] = true
					addBlock("superset", tgtNode.Data)
					queue = append(queue, tgtID)

				case NodeExerciseTimed:
					visited[tgtID] = true
					addBlock("exercise_timed", tgtNode.Data)
					queue = append(queue, tgtID)

				case NodeRest:
					visited[tgtID] = true
					addBlock("rest", tgtNode.Data)
					queue = append(queue, tgtID)

				case NodeDayEnd:
					visited[tgtID] = true
					// End of this day branch

				case NodeIfFailed, NodeIfCondition, NodeSwitchCase, NodeMerge:
					// Branching nodes: continue traversing downstream exercises
					visited[tgtID] = true
					queue = append(queue, tgtID)
				}
			}
		}
	}

	return blocks
}

