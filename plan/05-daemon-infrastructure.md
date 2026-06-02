# Daemon Infrastructure: Cell-Based Resilience

## Architecture
```
TOP-LEVEL SUPERVISOR
  ├── CELL SUPERVISOR (one per sub-agent)
  │     ├── Cell Monitor (heartbeats every 5s)
  │     ├── Crash Budget Tracker
  │     └── Restart Strategy (one_for_one)
  ├── RESOURCE SUPERVISOR
  │     ├── Memory Governor (soft: 1.5GB, hard: 2GB)
  │     ├── CPU Governor (50% user active, 80% idle)
  │     └── File Descriptor Monitor
  ├── PERSISTENCE SUPERVISOR
  │     ├── SQLite Writer
  │     ├── Memory-Mapped File Handler
  │     └── Write-Ahead Log
  └── WATCHDOG SUPERVISOR
        ├── L1: 10s event loop tick check → SIGURG
        ├── L2: 30s L1 response check → SIGQUIT + graceful shutdown
        └── L3: 60s process-level → kill -9, OS restart
```

## Cell-Based Architecture
Each sub-agent runs in its own **cell** — isolated memory space, own event queue, own supervision. Crash stays inside the cell.

## Graceful Degradation Matrix
Every component has a full → partial → down state. Agent self-classifies and adapts behavior.

## Crash-Only Design
Every state mutation goes through WAL (write-ahead log). Any crash at any time leaves zero corruption.

## State Persistence
On shutdown: flush T1→T2, save active concerns/goals, write state file. On crash recovery: WAL replay, resume in <3s.

## Health Check Endpoint
`GET http://localhost:9735/health` → JSON with agent status, sub-agent states, LLM endpoint health, memory usage.

## Watchdog Chain
Three independent timers with escalating force. No frozen agent possible.

## Self-Profiling & Auto-Tuning
Agent profiles itself: hot paths, memory alloc sites, contention, GC impact. Auto-tunes config.

## Zero-Downtime Update
1. Fork shadow process connected to same event bus
2. Shadow boots and loads state
3. Drain old process
4. Redirect events to shadow
5. Kill old process → zero downtime
