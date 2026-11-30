package graph_runtime

import (
	"errors"
	"fmt"
)

var (
	ErrNilGraph             = errors.New("graph is nil")
	ErrEmptyGraph           = errors.New("graph has no nodes")
	ErrMissingStartNode     = errors.New("graph must contain a 'start' node")
	ErrMultipleStartNodes   = errors.New("graph cannot contain more than one 'start' node")
	ErrUnknownNodeType      = errors.New("unknown node type")
	ErrDuplicateNodeID      = errors.New("duplicate node id")
	ErrMissingNodeID        = errors.New("node missing id")
	ErrInvalidEdgeReference = errors.New("edge references non-existent node")
	ErrIllegalCycleDetected = errors.New("illegal cycle detected in graph without loop bounds")
	ErrInfiniteLoopDetected = errors.New("evaluation exceeded maximum loop iterations")
)

// ValidateGraph performs structural and topological checks on a workflow graph.
func ValidateGraph(graph *WorkflowGraph) error {
	if graph == nil {
		return ErrNilGraph
	}
	if len(graph.Nodes) == 0 {
		return ErrEmptyGraph
	}

	nodeMap := make(map[string]*Node, len(graph.Nodes))
	startNodeCount := 0

	for i := range graph.Nodes {
		node := &graph.Nodes[i]
		if node.ID == "" {
			return ErrMissingNodeID
		}
		if _, exists := nodeMap[node.ID]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateNodeID, node.ID)
		}
		if !IsKnownNodeType(node.Type) {
			return fmt.Errorf("%w: %s (in node %s)", ErrUnknownNodeType, node.Type, node.ID)
		}
		if node.Type == NodeStart {
			startNodeCount++
		}
		nodeMap[node.ID] = node
	}

	if startNodeCount == 0 {
		return ErrMissingStartNode
	}
	if startNodeCount > 1 {
		return ErrMultipleStartNodes
	}

	// Validate Edges
	adj := make(map[string][]string, len(graph.Nodes))
	for _, edge := range graph.Edges {
		if _, exists := nodeMap[edge.Source]; !exists {
			return fmt.Errorf("%w: source %s in edge %s", ErrInvalidEdgeReference, edge.Source, edge.ID)
		}
		if _, exists := nodeMap[edge.Target]; !exists {
			return fmt.Errorf("%w: target %s in edge %s", ErrInvalidEdgeReference, edge.Target, edge.ID)
		}
		adj[edge.Source] = append(adj[edge.Source], edge.Target)
	}

	// Cycle detection with loop exception:
	// Cycles are permitted ONLY if a back-edge is from `loopEnd` to `loopStart`.
	visited := make(map[string]int) // 0: unvisited, 1: visiting (in stack), 2: visited

	var dfs func(nodeID string) error
	dfs = func(nodeID string) error {
		visited[nodeID] = 1 // in stack
		for _, nextID := range adj[nodeID] {
			if visited[nextID] == 1 {
				// Encountered a back-edge. Check if it's a legitimate bounded loop.
				srcNode := nodeMap[nodeID]
				tgtNode := nodeMap[nextID]
				if srcNode.Type == NodeLoopEnd && tgtNode.Type == NodeLoopStart {
					// Allowed bounded loop
					continue
				}
				return fmt.Errorf("%w: between %s and %s", ErrIllegalCycleDetected, nodeID, nextID)
			}
			if visited[nextID] == 0 {
				if err := dfs(nextID); err != nil {
					return err
				}
			}
		}
		visited[nodeID] = 2 // completed
		return nil
	}

	for id := range nodeMap {
		if visited[id] == 0 {
			if err := dfs(id); err != nil {
				return err
			}
		}
	}

	return nil
}
