package cognition

import (
	"context"
	"fmt"
)

type CritiqueChain struct {
	thinker ThinkerInterface
}

func NewCritiqueChain(thinker ThinkerInterface) *CritiqueChain {
	return &CritiqueChain{thinker: thinker}
}

type CritiqueResult struct {
	Solution     string `json:"solution"`
	Critique     string `json:"critique"`
	Refinement   string `json:"refinement"`
	Verification string `json:"verification"`
	Passed       bool   `json:"passed"`
	Iterations   int    `json:"iterations"`
}

func (cc *CritiqueChain) Solve(ctx context.Context, problem string, budget int) (*CritiqueResult, error) {
	result := &CritiqueResult{}

	solveReq := ThinkingRequest{
		Purpose: "solve",
		Context: fmt.Sprintf("Solve the following:\n\n%s", problem),
		Budget:  budget,
	}

	solveResp, err := cc.thinker.Think(ctx, solveReq)
	if err != nil {
		return nil, fmt.Errorf("solve: %w", err)
	}
	result.Solution = solveResp.Decision
	result.Iterations = 1

	return cc.refine(ctx, problem, result, budget, 3)
}

func (cc *CritiqueChain) refine(ctx context.Context, problem string, result *CritiqueResult, budget int, maxIterations int) (*CritiqueResult, error) {
	for i := 0; i < maxIterations; i++ {
		critiqueReq := ThinkingRequest{
			Purpose: "critique",
			Context: fmt.Sprintf("Critique this solution:\n\nProblem: %s\n\nSolution: %s", problem, result.Solution),
			Budget:  budget / 2,
		}
		critiqueResp, err := cc.thinker.Think(ctx, critiqueReq)
		if err != nil {
			return nil, fmt.Errorf("critique: %w", err)
		}
		result.Critique = critiqueResp.Decision

		refineReq := ThinkingRequest{
			Purpose: "refine",
			Context: fmt.Sprintf("Refine this solution based on the critique:\n\nProblem: %s\n\nOriginal: %s\n\nCritique: %s",
				problem, result.Solution, result.Critique),
			Budget: budget,
		}
		refineResp, err := cc.thinker.Think(ctx, refineReq)
		if err != nil {
			return nil, fmt.Errorf("refine: %w", err)
		}
		result.Refinement = refineResp.Decision

		verifyReq := ThinkingRequest{
			Purpose: "verify",
			Context: fmt.Sprintf("Verify this refined solution:\n\nProblem: %s\n\nSolution: %s",
				problem, result.Refinement),
			Budget: budget / 2,
		}
		verifyResp, err := cc.thinker.Think(ctx, verifyReq)
		if err != nil {
			return nil, fmt.Errorf("verify: %w", err)
		}
		result.Verification = verifyResp.Decision

		result.Iterations++

		if stringsContains(result.Verification, "correct") ||
			stringsContains(result.Verification, "verified") ||
			stringsContains(result.Verification, "valid") {
			result.Passed = true
			result.Solution = result.Refinement
			return result, nil
		}

		result.Solution = result.Refinement
	}

	result.Passed = false
	return result, nil
}

func stringsContains(s, substr string) bool {
	return len(s) >= len(substr) && containsString(s, substr)
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

type NullCritiqueChain struct{}

func NewNullCritiqueChain() *NullCritiqueChain {
	return &NullCritiqueChain{}
}

func (n *NullCritiqueChain) Solve(_ context.Context, problem string, _ int) (*CritiqueResult, error) {
	return &CritiqueResult{
		Solution:     fmt.Sprintf("Solution for: %s (via null critique chain)", problem),
		Critique:     "no critique (null mode)",
		Refinement:   "no refinement needed",
		Verification: "verified (null mode)",
		Passed:       true,
		Iterations:   1,
	}, nil
}

func (n *NullCritiqueChain) SolveWithSchema(_ context.Context, problem string, _ interface{}, _ int) (*CritiqueResult, error) {
	return n.Solve(context.Background(), problem, 0)
}

func (cc *CritiqueChain) SolveWithSchema(ctx context.Context, problem string, schema interface{}, budget int) (*CritiqueResult, error) {
	return cc.Solve(ctx, problem, budget)
}
