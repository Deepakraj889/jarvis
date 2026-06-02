# Architecture: Autonomy & Proactivity

## Core Design
The agent is NOT a tick loop. It has an **internal drive system** that generates its own work.

## Three Pillars of Autonomy
1. **Internal Drive System** — Self-generated concerns, curiosities, goals
2. **Self-Model** — Knowledge about itself, user, capabilities, gaps
3. **Meta-Cognition** — Reflection on behavior, generates new concerns

## Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                   ORCHESTRATOR (async event loop)             │
│                                                               │
│  ┌──────────────────────────────────────────────────────────┐│
│  │                      EVENT BUS                           ││
│  │  External events (email, file, time) IDENTICAL           ││
│  │  to internal events (curiosity, concern, goal)           ││
│  └──────────┬───────────────────────────────────────────────┘│
│    ┌────────┴────────┐                                       │
│    ▼                 ▼                                       │
│  ┌──────────┐  ┌──────────────┐                              │
│  │ SENSORS  │  │    DRIVE     │  ← Self-generated events    │
│  │ (passive)│  │   SYSTEM     │                              │
│  │          │  │              │    ┌──────────────────┐      │
│  │ • IMAP   │  │ • Concerns   │    │  META-COGNITION  │      │
│  │ • File   │  │ • Goals      │───→│  Reflects on     │      │
│  │ • Time   │  │ • Gaps       │    │  behavior,       │      │
│  │ • System │  │ • Curiosity  │    │  generates       │      │
│  │          │  │ • Habits     │    │  new drives      │      │
│  └────┬─────┘  └──────┬───────┘    └──────────────────┘      │
│       ▼               ▼                                      │
│  ┌──────────────────────────────────────────────────────┐    │
│  │               DECISION ENGINE                        │    │
│  │  Scores ALL events (internal + external) by priority │    │
│  └──────────────────────┬───────────────────────────────┘    │
│                         ▼                                     │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              ACTION EXECUTOR                         │    │
│  │  Execute plan → observe outcome → feed to memory     │    │
│  └──────────────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────────────┘
```

## Event Loop (True Version)
```go
func (a *Agent) Run(ctx context.Context) {
    for {
        select {
        case ext := <-a.externalEvents:
            a.processEvent(ext)
        case internal := <-a.internalEvents:
            a.processEvent(internal)
        case <-a.metaCognitionTick:
            if a.state.IdleSince > 5*time.Minute {
                a.metaCognize()
            }
        case <-ctx.Done():
            return
        }
    }
}
```

## Implementation Priority
**LLM integration first, Tauri shell second.** The agent daemon must work headless before the UI connects. The Tauri shell is a visual client — it connects at the end. Parallel tracks: Track A builds the agent core (phases 0-3), Track B builds the UI shell (phase 5). They integrate during phase 7.

## Key Components
- **Concerns**: Periodic attention items (email check, maintenance) — auto-generated
- **Curiosities**: Knowledge gaps to fill — self-discovered
- **Goals**: Self-assigned missions — from meta-cognition
- **Meta-cognition**: Runs when idle, reflects on patterns, generates new concerns
