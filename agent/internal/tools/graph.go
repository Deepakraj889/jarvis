package tools

import (
	"context"
	"fmt"
	"sync"
)

type ExecutionGraph struct {
	nodes map[string]*ExecNode
	mu    sync.Mutex
}

type ExecNode struct {
	ToolName  string
	Input     map[string]interface{}
	DependsOn []string
	Result    *Result
}

func NewExecutionGraph() *ExecutionGraph {
	return &ExecutionGraph{
		nodes: make(map[string]*ExecNode),
	}
}

func (g *ExecutionGraph) AddNode(id string, toolName string, input map[string]interface{}, deps []string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.nodes[id] = &ExecNode{
		ToolName:  toolName,
		Input:     input,
		DependsOn: deps,
	}
}

func (g *ExecutionGraph) Execute(ctx context.Context, registry *Registry) (map[string]*Result, error) {
	g.mu.Lock()
	nodes := make(map[string]*ExecNode)
	for k, v := range g.nodes {
		nodes[k] = v
	}
	g.mu.Unlock()

	order, err := topologicalSort(nodes)
	if err != nil {
		return nil, fmt.Errorf("execution graph: %w", err)
	}

	results := make(map[string]*Result)
	sem := make(chan struct{}, 5)

	for _, level := range order {
		var wg sync.WaitGroup
		errCh := make(chan error, len(level))
		resMu := sync.Mutex{}

		for _, id := range level {
			node := nodes[id]
			for _, dep := range node.DependsOn {
				if _, ok := results[dep]; !ok {
					errCh <- fmt.Errorf("node %q: dependency %q not executed", id, dep)
					continue
				}
			}

			wg.Add(1)
			go func(nid string, n *ExecNode) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				result, err := registry.Execute(ctx, n.ToolName, n.Input)
				resMu.Lock()
				if err != nil {
					results[nid] = &Result{Success: false, Error: err.Error()}
					errCh <- err
				} else {
					results[nid] = result
					n.Result = result
				}
				resMu.Unlock()
			}(id, node)
		}

		wg.Wait()
		close(errCh)

		for err := range errCh {
			if err != nil {
				return results, err
			}
		}
	}

	return results, nil
}

func topologicalSort(nodes map[string]*ExecNode) ([][]string, error) {
	inDegree := make(map[string]int)
	deps := make(map[string][]string)
	processed := make(map[string]bool)

	for id, node := range nodes {
		if _, ok := inDegree[id]; !ok {
			inDegree[id] = 0
		}
		for _, dep := range node.DependsOn {
			if _, exists := nodes[dep]; !exists {
				return nil, fmt.Errorf("dependency %q for node %q not found", dep, id)
			}
			deps[dep] = append(deps[dep], id)
			inDegree[id]++
		}
	}

	var levels [][]string
	for len(processed) < len(nodes) {
		var batch []string
		for id := range nodes {
			if !processed[id] && inDegree[id] == 0 {
				batch = append(batch, id)
			}
		}
		if len(batch) == 0 {
			return nil, fmt.Errorf("cycle detected in execution graph")
		}

		for _, id := range batch {
			processed[id] = true
			for _, child := range deps[id] {
				inDegree[child]--
			}
		}

		levels = append(levels, batch)
	}

	return levels, nil
}
