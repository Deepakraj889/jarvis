# Debugging & Observability: The Panopticon

## Core Problem
You can't pause an autonomous agent, can't step through genes, and can't reproduce failures (LLM non-determinism + gene evolution = unique every time). Solution: **post-mortem debugging with perfect replay.**

## 7 Observability Layers

### 1. Chained Event Spool
Every significant event is written to an append-only spool with hash-chain integrity (SHA-256 of previous entry → force tamper detection). ~10MB/day compressed, 7 days hot + 30 days cold.

### 2. Cognition Trace
Every thinking DAG is recorded: all thinking calls, budgets, context hashes, responses, confidence, selected actions, rejected paths. Replay the agent's full reasoning after the fact.

### 3. Gene Pool Snapshots
Frozen view every hour + on user request + before/after immune therapy. Shows: niche landscape, top genes, fitness distribution, immune status. ~50KB each.

### 4. User Interaction Timeline
Not a chat log — a structured timeline linking user interactions to the agent's internal state at the time. Every user message tied to active genes, cognition trace, agent mood.

### 5. Natural Language Query Interface
```bash
jarvisctl explain                  # Last user-facing decision
jarvisctl trace <eventID>          # Show cognition trace
jarvisctl gene-pool                # Current gene pool snapshot
jarvisctl health                   # Full health report
jarvisctl snapshot compare A B     # Diff two snapshots
jarvisctl drift                    # 30-day evolution report
```

### 6. Crisis Viewer
Automatic on anomaly: triggers → user experience → agent state → cognition trace → root cause (specific gene + mutation) → fix applied. One command shows everything.

### 7. Drift Monitor
Weekly report: gene pool evolution (fitness trends, niche changes, turnover), behavior shifts (user engagement changes), performance trends (latency, token efficiency), recommendations.

## Independent Auditor
A separate subsystem (no LLM, hardcoded rules, read-only spool access) diagnoses the agent's mistakes independently. If agent and auditor agree → high confidence. If they disagree → flagged for user review.

## Speculative Debug Cache
Common queries are precomputed and answered at zero token cost. Rare queries use LLM once, then cache the pattern. >99% of debug queries hit cache after 1 week.

## Proactive Alerting
- Info: in daily summary
- Warning: next convenient moment
- Critical: immediate
Throttled: max 1/hour, max 3/day. Never bombards user.
