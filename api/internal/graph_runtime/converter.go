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

	startNode := Node{
		ID:   "node_start",
		Type: NodeStart,
		Position: Position{X: 100, Y: 100},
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

	posX := 100.0
	posY := 100.0
	spacingX := 220.0
	spacingY := 120.0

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

	ensureDayBlock := func(title, subtitle string) string {
		currentDayIndex++
		dayID := fmt.Sprintf("day_%d", currentDayIndex)
		nodeID := fmt.Sprintf("node_day_%d", currentDayIndex)
		posX += spacingX
		posY = 100.0 + float64(currentDayIndex-1)*spacingY*3

		dName := title
		if dName == "" {
			dName = fmt.Sprintf("Day %d", currentDayIndex)
		}

		dayNode := Node{
			ID:       nodeID,
			Type:     NodeDayBlock,
			Position: Position{X: posX, Y: posY},
			Data: map[string]any{
				"day_id":   dayID,
				"name":     dName,
				"subtitle": subtitle,
			},
		}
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
			posX += spacingX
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
				Position: Position{X: posX, Y: posY},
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
			posX += spacingX
			nodeID := fmt.Sprintf("node_super_%d", i+1)
			superNode := Node{
				ID:       nodeID,
				Type:     NodeSuperset,
				Position: Position{X: posX, Y: posY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, superNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "exercise_timed":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			posX += spacingX
			nodeID := fmt.Sprintf("node_timed_%d", i+1)
			timedNode := Node{
				ID:       nodeID,
				Type:     NodeExerciseTimed,
				Position: Position{X: posX, Y: posY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, timedNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID

		case "rest":
			if currentDayNodeID == "" {
				ensureDayBlock("Day 1", "")
			}
			posX += spacingX
			nodeID := fmt.Sprintf("node_rest_%d", i+1)
			restNode := Node{
				ID:       nodeID,
				Type:     NodeRest,
				Position: Position{X: posX, Y: posY},
				Data:     b.Data,
			}
			graph.Nodes = append(graph.Nodes, restNode)
			addEdge(lastNodeID, nodeID)
			lastNodeID = nodeID
		}
	}

	// Terminate with dayEnd if we have an active day
	if currentDayNodeID != "" {
		posX += spacingX
		dayEndNode := Node{
			ID:       fmt.Sprintf("node_day_end_%d", currentDayIndex),
			Type:     NodeDayEnd,
			Position: Position{X: posX, Y: posY},
			Data: map[string]any{
				"advance_day": true,
			},
		}
		graph.Nodes = append(graph.Nodes, dayEndNode)
		addEdge(lastNodeID, dayEndNode.ID)
	}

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

