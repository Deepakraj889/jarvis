package cognition

import (
	"context"
	"fmt"
	"sync"
)

type DAGNode struct {
	ID             uint64          `json:"id"`
	Purpose        string          `json:"purpose"`
	Dependencies   []uint64        `json:"dependencies"`
	ThinkingBudget int             `json:"thinking_budget"`
	Context        string          `json:"context"`
	Result         *ThinkingResult `json:"result,omitempty"`
	Status         string          `json:"status"`
}

type ReasoningDAG struct {
	mu      sync.Mutex
	Nodes   []DAGNode `json:"nodes"`
	State   string    `json:"state"`
	thinker ThinkerInterface
}

func NewReasoningDAG(thinker ThinkerInterface) *ReasoningDAG {
	return &ReasoningDAG{
		Nodes:   make([]DAGNode, 0),
		State:   "building",
		thinker: thinker,
	}
}

func (dag *ReasoningDAG) AddNode(purpose string, deps []uint64, budget int, context string) uint64 {
	dag.mu.Lock()
	defer dag.mu.Unlock()

	id := uint64(len(dag.Nodes) + 1)
	node := DAGNode{
		ID:             id,
		Purpose:        purpose,
		Dependencies:   deps,
		ThinkingBudget: budget,
		Context:        context,
		Status:         "pending",
	}
	dag.Nodes = append(dag.Nodes, node)
	return id
}

func (dag *ReasoningDAG) Validate() error {
	dag.mu.Lock()
	defer dag.mu.Unlock()

	inDegree := make(map[uint64]int)
	for _, node := range dag.Nodes {
		if _, ok := inDegree[node.ID]; !ok {
			inDegree[node.ID] = 0
		}
		for _, dep := range node.Dependencies {
			found := false
			for _, n := range dag.Nodes {
				if n.ID == dep {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("node %d depends on non-existent node %d", node.ID, dep)
			}
			inDegree[node.ID]++
		}
	}

	visited := make(map[uint64]bool)
	var queue []uint64
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		visited[current] = true

		for _, node := range dag.Nodes {
			for _, dep := range node.Dependencies {
				if dep == current {
					inDegree[node.ID]--
					if inDegree[node.ID] == 0 {
						queue = append(queue, node.ID)
					}
				}
			}
		}
	}

	if len(visited) != len(dag.Nodes) {
		return fmt.Errorf("cycle detected: %d of %d nodes reachable", len(visited), len(dag.Nodes))
	}

	return nil
}

func hasDependents(id uint64, nodes []DAGNode) bool {
	for _, n := range nodes {
		for _, dep := range n.Dependencies {
			if dep == id {
				return true
			}
		}
	}
	return false
}

func (dag *ReasoningDAG) Execute(ctx context.Context) error {
	if err := dag.Validate(); err != nil {
		dag.State = "failed"
		return fmt.Errorf("validation failed: %w", err)
	}

	dag.State = "executing"

	topoOrder := dag.topologicalSort()

	for _, nodeID := range topoOrder {
		select {
		case <-ctx.Done():
			dag.State = "failed"
			return ctx.Err()
		default:
		}

		node := dag.findNode(nodeID)
		if node == nil {
			continue
		}

		req := ThinkingRequest{
			Purpose: node.Purpose,
			Context: node.Context,
			Budget:  node.ThinkingBudget,
		}

		result, err := dag.thinker.Think(ctx, req)
		if err != nil {
			node.Status = "failed"
			return fmt.Errorf("node %d failed: %w", node.ID, err)
		}

		node.Result = result
		node.Status = "completed"
	}

	dag.State = "complete"
	return nil
}

func (dag *ReasoningDAG) ExecuteParallel(ctx context.Context, maxParallel int) error {
	if err := dag.Validate(); err != nil {
		dag.State = "failed"
		return fmt.Errorf("validation failed: %w", err)
	}

	dag.State = "executing"

	var wg sync.WaitGroup
	errCh := make(chan error, len(dag.Nodes))
	sem := make(chan struct{}, maxParallel)

	for _, node := range dag.Nodes {
		wg.Add(1)
		go func(n DAGNode) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			select {
			case <-ctx.Done():
				errCh <- ctx.Err()
				return
			default:
			}

			req := ThinkingRequest{
				Purpose: n.Purpose,
				Context: n.Context,
				Budget:  n.ThinkingBudget,
			}

			result, err := dag.thinker.Think(ctx, req)
			if err != nil {
				errCh <- fmt.Errorf("node %d failed: %w", n.ID, err)
				return
			}

			dag.mu.Lock()
			for i := range dag.Nodes {
				if dag.Nodes[i].ID == n.ID {
					dag.Nodes[i].Result = result
					dag.Nodes[i].Status = "completed"
					break
				}
			}
			dag.mu.Unlock()
		}(node)
	}

	wg.Wait()
	close(errCh)

	var errs []error
	for err := range errCh {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		dag.State = "failed"
		return fmt.Errorf("parallel execution errors: %v", errs)
	}

	dag.State = "complete"
	return nil
}

func (dag *ReasoningDAG) Synthesize() string {
	dag.mu.Lock()
	defer dag.mu.Unlock()

	if len(dag.Nodes) == 0 {
		return ""
	}

	output := ""
	for _, node := range dag.Nodes {
		if node.Result != nil {
			output += fmt.Sprintf("## %s\n%s\n\n", node.Purpose, node.Result.Decision)
		}
	}
	return output
}

func (dag *ReasoningDAG) topologicalSort() []uint64 {
	inDegree := make(map[uint64]int)
	for _, node := range dag.Nodes {
		if _, ok := inDegree[node.ID]; !ok {
			inDegree[node.ID] = 0
		}
		for range node.Dependencies {
			inDegree[node.ID]++
		}
	}

	var queue []uint64
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	var order []uint64
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		order = append(order, current)

		for _, node := range dag.Nodes {
			for _, dep := range node.Dependencies {
				if dep == current {
					inDegree[node.ID]--
					if inDegree[node.ID] == 0 {
						queue = append(queue, node.ID)
					}
				}
			}
		}
	}

	return order
}

func (dag *ReasoningDAG) findNode(id uint64) *DAGNode {
	for i := range dag.Nodes {
		if dag.Nodes[i].ID == id {
			return &dag.Nodes[i]
		}
	}
	return nil
}
