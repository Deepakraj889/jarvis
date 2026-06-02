# Evolution & Growth: Recursive Genetic Ecology

## Core Thesis
Evolution is not something the agent *does*. Evolution IS how the agent works at every level. Cognition, memory, and identity are evolution expressing itself in different forms.

## Everything Is a Gene
Every behavioral unit follows the same structure:
```go
type Gene struct {
    ID              [16]byte
    Kind            string  // "action" | "commitment" | "concern" | "personality" | "cognition" | "tool"
    Description     string
    Lineage         []GeneID
    Generation      int
    Alleles         map[string]interface{}
    Niche           string
    CompetitorIDs   []GeneID
    LifetimeTrials  int
    Fitness         float64  // Bayesian smoothed
    Birth           time.Time
    Alive           bool
}
```

## 7 Innovations

### 1. Fitness Function — Implicit Telemetry + Explicit Feedback

**Explicit feedback** (high weight, sparse): user praised, corrected, thanked, dismissed.

**Implicit telemetry** (lower weight but 10-100x denser): OS-level signals tracked by the daemon:
- Did user switch windows immediately after the action? (negative)
- Did user stay on the output for >5s? (positive, they're reading it)
- Did user scroll through the output? (strong positive, engaged)
- Did user copy/export the result? (strong positive, acted on it)
- Was output closed in <2s? (negative, dismissed it)
- Did user continue working without interruption? (neutral-positive)
- Did user repeat a similar request? (unsatisfied with previous answer)

No LLM involved — simple heuristic scoring in the daemon. Each implicit signal is lower weight than explicit feedback, but the density makes up for it. The gene pool never starves for signal.

### 2. Natural Selection Without LLM
Cull → tournament select → mutate/crossover → compete — all pure math. O(1. Ticks in microseconds for 10K genes. No model calls.

### 3. Gene Lineage Phylogeny
Full evolutionary history stored as compressed DAG. Agent can answer: "Show me how email triage evolved," "What was my best variant before?"

### 4. Emergent Niches via Locality Sensitive Hashing
Not predefined categories. Niches FORM when multiple behaviors compete for similar situations. Split on diversity, merge on overlap.

Implementation: **Locality Sensitive Hashing (LSH)** instead of K-Means/DBSCAN.
- LSH is O(1) per gene — genes hash into buckets based on behavior similarity
- No iterative clustering needed — reducing 10K vectors is instant
- CPU cost: near zero (binary hash operations)
- Naturally groups overlapping behaviors into the same bucket → that bucket IS the niche
- Split: when bucket gets too diverse (hash distance threshold exceeded)
- Merge: when two buckets have statistically identical distributions

### 5. Self-Funding Evolution
Each gene carries an energy cost (tokens, time, tool calls). Effective fitness = raw fitness / (1 + 0.01 * cost). Expensive genes must deliver higher value.

### 6. Recursive Meta-Evolution
Level 0: takes actions. Level 1: learns from outcomes. Level 2: improves learning strategy. Level 3: improves how it improves. Recursion depth deepens over time.

### 7. Intentional Unlearning
Capabilities not used in 60 days → retired (not deleted, hibernated). Prevents bloat. Can be revived if needed.
