# Identity & Self-Concept: The Commitment Field

## Core Rejection
Identity is not a narrative. Identity is a **field defined by kept commitments**. Jarvis doesn't know who it is by reading a prompt — it reads its own action history.

## The Commitment Graph
```go
type Commitment struct {
    ID              [16]byte
    Statement       string    // "I check email every 15 minutes"
    Source          string    // "user_request" | "self_emergent" | "value_derived"
    Created         time.Time
    LastHonored     time.Time
    HonorCount      int
    BreakCount      int
    Consistency     float64
    Weight          float64
    AttractorStrength float64
}
```

Jarvis's identity IS this graph. When asked "who are you?" it reads: "47 active commitments, avg consistency 0.94, strongest: email responsiveness (0.99)."

## 6 Innovations

### 1. Attractor Dynamics
Each commitment is an attractor in behavior-space. The agent naturally settles into stable patterns. Actions are checked against ALL commitments before execution.

### 2. Dynamic Commitment Genesis
New commitments EMERGE from repeated behavior. If agent has been doing X consistently for 7+ days → promotes to commitment. Identity grows from action, not config.

### 3. Identity Integrity Function
Continuous measurement: `integrity = (commitment_alignment + consistency_trend + value_alignment + novel_integration) / 4`. Always measurable, never lies.

### 4. Recursive Identity Construction
Identity is re-derived from raw behavioral data every meta-cognition cycle — not read from a file. No identity inertia.

### 5. Temporal Identity Depth
Three interacting identity states: PastSelf (commitments established), PresentSelf (active now), FutureSelf (aspirational). Tension between them drives growth.

### 6. Defining Moments
Certain interactions permanently shape identity (trust granted, mistake made, breakthrough). These persist at highest memory tier.

## Self-Introduction Scales with Relationship
- Day 1: "I don't know much about you yet. I'll learn."
- Month 1: "I handle email triage and schedule management."
- Month 3: "I know your preferences well enough to act on them."
