# Cognition: Native Thinking Orchestrator

## Core Thesis
Model's native thinking is already superhuman. Our job is to orchestrate multiple thinking calls into a system smarter than any single call.

## 8 Innovations

### 1. Reasoning DAG with Deterministic Validator
Not single calls — a directed acyclic graph of thinking calls with data dependencies. Each node is focused, has a targeted budget, and can run in parallel.

```go
type ReasoningDAG struct {
    Nodes []DAGNode{
        ID           uint64
        Purpose      string    // "analyze" | "verify" | "critique" | "synthesize"
        Dependencies []uint64
        Budget       int
        Context      string
    }
}
```

**DAG Validator runs BEFORE execution:**
- Kahn's algorithm for topological sort check
- Detects: cycles (A→B→A), orphan nodes (no path to root), dangling dependencies
- If cycle detected: strips the cyclic edge, forces warning into agent's context window
- If orphan detected: connects it to root or removes it
- Zero chance of deadlock in the parallel execution engine

### 2. Progressive Context Compilation
Strip everything non-essential before the thinking model sees it. Core question + evidence + constraints + options + tools + compressed memories ≈ 500 tokens.

### 3. Parallel Thinking Ensemble
For high-stakes: spawn standard + skeptic + creative + hindsight perspectives in parallel. Synthesize consensus. Catches what no single call would.

### 4. Adaptive Budget Scaling (Phase 1, Not Phase 6)
Learns optimal thinking token budget per problem type. **Moved to Phase 1** because budget decisions must work from day one.

Router dynamically assigns budgets based on real-time complexity estimation of the prompt — not static config:
- Complexity score: (token_count × 0.3) + (tool_count × 0.2) + (ambiguity_signals × 0.5)
- Budget = base_budget × complexity_multiplier
- Constrained by: endpoint max tokens, remaining daily quota, user's patience
- Learned adjustment: if confidence was low with budget X, try X×1.5 next time

### 5. Thinking Trace Mining
Parse the `thinking` field (when available) for: alternatives considered, abandoned paths, certainty signals, knowledge gaps, mind changes, blind spots. Feed back into self-model.

### 6. Multi-Pass Self-Critique Chain
SOLVE → CRITIQUE → REFINE → VERIFY as separate thinking calls with focused budgets. Each pass concentrates on its specific goal.

### 7. Reasoning Debt 2.0
When can't think deeply right now → queue a pre-compiled thinking call. Executes during next idle. Context already assembled; just needs model.

### 8. Cognitive State Tracking
Active chains, pending debts, tokens consumed today, budget remaining, load level. Agent self-regulates — throttles if overloaded, switches to cheaper model if budget running low.
