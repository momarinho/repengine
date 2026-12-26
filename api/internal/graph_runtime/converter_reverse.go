package graph_runtime

import (
	"strings"
)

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

	parseRepRange := func(repsStr string) (int, int) {
		clean := strings.TrimSpace(repsStr)
		if clean == "" {
			return 0, 0
		}
		parts := strings.SplitN(clean, "-", 2)
		if len(parts) == 2 {
			minR, ok1 := ToInt(strings.TrimSpace(parts[0]))
			maxR, ok2 := ToInt(strings.TrimSpace(parts[1]))
			if ok1 && ok2 {
				return minR, maxR
			}
		}
		if single, ok := ToInt(clean); ok {
			return single, single
		}
		return 0, 0
	}

	collectDownstreamAdjustments := func(startID string) ([]*Node, map[string]float64) {
		if startID == "" {
			return nil, nil
		}
		var adjustments []*Node
		condCaps := make(map[string]float64)
		seen := map[string]bool{startID: true}
		q := []string{startID}
		for len(q) > 0 {
			curr := q[0]
			q = q[1:]
			for _, edge := range outgoingEdges[curr] {
				if seen[edge.Target] {
					continue
				}
				tgt := nodeMap[edge.Target]
				if tgt == nil {
					continue
				}
				switch tgt.Type {
				case NodeExerciseBlock, NodeExercise, NodeSuperset, NodeExerciseTimed, NodeRest, NodeDayBlock, NodeDayEnd:
					// Stop at the next workout item or day boundary
					continue
				case NodeAdjustWeight:
					adjustments = append(adjustments, tgt)
					seen[edge.Target] = true
					q = append(q, edge.Target)
				case NodeIfCondition:
					left := strings.ToLower(strings.TrimSpace(ToString(tgt.Data["left_operand"])))
					op := strings.TrimSpace(ToString(tgt.Data["operator"]))
					if strings.HasSuffix(left, ".load") && (op == ">=" || op == ">") {
						if capVal, ok := ToFloat64(tgt.Data["right_operand"]); ok && capVal > 0 {
							exKey := strings.TrimSpace(strings.TrimSuffix(left, ".load"))
							if exKey != "" {
								condCaps[exKey] = capVal
							}
						}
					}
					seen[edge.Target] = true
					q = append(q, edge.Target)
				default:
					seen[edge.Target] = true
					q = append(q, edge.Target)
				}
			}
		}
		return adjustments, condCaps
	}

	addBlock := func(slug string, data map[string]any, nodeID string) {
		cleanData := make(map[string]any, len(data)+4)
		for k, v := range data {
			cleanData[k] = v
		}
		if nodeID != "" {
			cleanData["node_id"] = nodeID
		}
		ApplyExerciseSlugsToMap(cleanData, slug)

		adjustments, condCaps := collectDownstreamAdjustments(nodeID)

		if slug == "exercise" {
			exName := strings.TrimSpace(ToString(cleanData["exercise_name"]))
			for _, adj := range adjustments {
				adjEx := strings.TrimSpace(ToString(adj.Data["exercise_name"]))
				if adjEx != "" && exName != "" && !strings.EqualFold(adjEx, exName) {
					continue
				}
				delta, _ := ToFloat64(adj.Data["delta"])
				if delta > 0 {
					cleanData["increment"] = delta
				}
				capLoad, _ := ToFloat64(adj.Data["equipment_cap"])
				if capLoad == 0 {
					capLoad, _ = ToFloat64(adj.Data["max_load"])
				}
				if capLoad == 0 {
					if condCap, ok := condCaps[strings.ToLower(exName)]; ok && condCap > 0 {
						capLoad = condCap
					}
				}
				if capLoad > 0 {
					cleanData["max_load"] = capLoad
				}
			}

			if _, hasProg := cleanData["progression"]; !hasProg {
				minR, _ := ToInt(cleanData["min_reps"])
				maxR, _ := ToInt(cleanData["max_reps"])
				if minR == 0 && maxR == 0 {
					minR, maxR = parseRepRange(ToString(cleanData["reps"]))
				}
				inc, _ := ToFloat64(cleanData["increment"])
				if inc > 0 {
					if minR > 0 {
						cleanData["min_reps"] = minR
					}
					if maxR > 0 {
						cleanData["max_reps"] = maxR
					}
					pType := ToString(cleanData["progression_type"])
					if pType == "" {
						if maxR > minR && minR > 0 {
							pType = "double"
						} else {
							pType = "linear"
						}
					}
					cleanData["progression"] = map[string]any{
						"type":      pType,
						"min_reps":  minR,
						"max_reps":  maxR,
						"increment": inc,
					}
				}
			}
		} else if slug == "superset" {
			exAName := strings.TrimSpace(ToString(cleanData["exercise_a_name"]))
			exBName := strings.TrimSpace(ToString(cleanData["exercise_b_name"]))

			for _, adj := range adjustments {
				adjEx := strings.TrimSpace(ToString(adj.Data["exercise_name"]))
				if adjEx == "" {
					continue
				}
				delta, _ := ToFloat64(adj.Data["delta"])
				capLoad, _ := ToFloat64(adj.Data["equipment_cap"])
				if capLoad == 0 {
					capLoad, _ = ToFloat64(adj.Data["max_load"])
				}
				if capLoad == 0 {
					if condCap, ok := condCaps[strings.ToLower(adjEx)]; ok && condCap > 0 {
						capLoad = condCap
					}
				}

				if exAName != "" && strings.EqualFold(adjEx, exAName) {
					if delta > 0 {
						cleanData["increment_a"] = delta
					}
					if capLoad > 0 {
						cleanData["max_load_a"] = capLoad
					}
				}
				if exBName != "" && strings.EqualFold(adjEx, exBName) {
					if delta > 0 {
						cleanData["increment_b"] = delta
					}
					if capLoad > 0 {
						cleanData["max_load_b"] = capLoad
					}
				}
			}

			if _, hasProgA := cleanData["progression_a"]; !hasProgA {
				minRA, _ := ToInt(cleanData["min_reps_a"])
				maxRA, _ := ToInt(cleanData["max_reps_a"])
				if minRA == 0 && maxRA == 0 {
					minRA, maxRA = parseRepRange(ToString(cleanData["reps_a"]))
				}
				incA, _ := ToFloat64(cleanData["increment_a"])
				if incA > 0 {
					if minRA > 0 {
						cleanData["min_reps_a"] = minRA
					}
					if maxRA > 0 {
						cleanData["max_reps_a"] = maxRA
					}
					cleanData["progression_a"] = map[string]any{
						"type":      "double",
						"min_reps":  minRA,
						"max_reps":  maxRA,
						"increment": incA,
					}
				}
			}
			if _, hasProgB := cleanData["progression_b"]; !hasProgB {
				minRB, _ := ToInt(cleanData["min_reps_b"])
				maxRB, _ := ToInt(cleanData["max_reps_b"])
				if minRB == 0 && maxRB == 0 {
					minRB, maxRB = parseRepRange(ToString(cleanData["reps_b"]))
				}
				incB, _ := ToFloat64(cleanData["increment_b"])
				if incB > 0 {
					if minRB > 0 {
						cleanData["min_reps_b"] = minRB
					}
					if maxRB > 0 {
						cleanData["max_reps_b"] = maxRB
					}
					cleanData["progression_b"] = map[string]any{
						"type":      "double",
						"min_reps":  minRB,
						"max_reps":  maxRB,
						"increment": incB,
					}
				}
			}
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
		}, day.ID)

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
					addBlock("exercise", tgtNode.Data, tgtID)
					queue = append(queue, tgtID)

				case NodeSuperset:
					visited[tgtID] = true
					addBlock("superset", tgtNode.Data, tgtID)
					queue = append(queue, tgtID)

				case NodeExerciseTimed:
					visited[tgtID] = true
					addBlock("exercise_timed", tgtNode.Data, tgtID)
					queue = append(queue, tgtID)

				case NodeRest:
					visited[tgtID] = true
					addBlock("rest", tgtNode.Data, tgtID)
					queue = append(queue, tgtID)

				case NodeWaveLoad:
					visited[tgtID] = true
					addBlock("wave", tgtNode.Data, tgtID)
					queue = append(queue, tgtID)

				case NodeDayEnd:
					visited[tgtID] = true
					// End of this day branch

				default:
					// Branching, progression, milestone, condition, or merge nodes
					// Continue traversing downstream to find exercises and rests
					visited[tgtID] = true
					queue = append(queue, tgtID)
				}
			}
		}

		// Ensure all exercise/rest/superset children of this day are included even if unreached by traversal
		for _, n := range graph.Nodes {
			if visited[n.ID] || n.ParentID != day.ID {
				continue
			}
			switch n.Type {
			case NodeExerciseBlock, NodeExercise:
				visited[n.ID] = true
				addBlock("exercise", n.Data, n.ID)
			case NodeSuperset:
				visited[n.ID] = true
				addBlock("superset", n.Data, n.ID)
			case NodeExerciseTimed:
				visited[n.ID] = true
				addBlock("exercise_timed", n.Data, n.ID)
			case NodeRest:
				visited[n.ID] = true
				addBlock("rest", n.Data, n.ID)
			case NodeWaveLoad:
				visited[n.ID] = true
				addBlock("wave", n.Data, n.ID)
			}
		}
	}

	return blocks
}
