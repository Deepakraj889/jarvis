# Implementation Roadmap — Jarvis Autonomous Agent

## Overview

This document is the master blueprint for building Jarvis from scratch. It sequences 15 sub-plans into a build order with phases, dependencies, milestones, risks, and MVP definition.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                         TAURI SHELL (Rust)                          │
│  ┌───────────────────────────────────────────────────────────────┐  │
│  │                  WEB UI (TypeScript + React)                   │  │
│  │  Presence Sphere (Three.js/WebGPU) + Detail Panel + Voice     │  │
│  └─────────────────────────┬─────────────────────────────────────┘  │
│                            │ IPC (Tauri commands)                    │
│  ┌─────────────────────────┴─────────────────────────────────────┐  │
│  │              DAEMON MANAGER (Go)                               │  │
│  │  Supervision Tree + Watchdog + Resource Governor + Updater    │  │
│  └─────────────────────────┬─────────────────────────────────────┘  │
│                            │ Process management                     │
│  ┌─────────────────────────┴─────────────────────────────────────┐  │
│  │                    AGENT PROCESS (Go)                          │  │
│  │                                                                 │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────────────────┐   │  │
│  │  │ Event Bus  │  │ Cognition  │  │ Tool Registry + WASM   │   │  │
│  │  │ (async)    │  │ Engine     │  │ Sandbox                │   │  │
│  │  └────────────┘  └────────────┘  └────────────────────────┘   │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────────────────┐   │  │
│  │  │ Gene Pool  │  │ Memory     │  │ Immume System          │   │  │
│  │  │ Evolution  │  │ (5-tier)   │  │ (Self-Healing)         │   │  │
│  │  └────────────┘  └────────────┘  └────────────────────────┘   │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────────────────┐   │  │
│  │  │ Identity   │  │ Security   │  │ Debug Observable       │   │  │
│  │  │ (Commitmnt)│  │ Filter     │  │ (Panopticon)           │   │  │
│  │  └────────────┘  └────────────┘  └────────────────────────┘   │  │
│  └─────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

## Dependency Graph

```
Phase 0: Foundation ─────────────────────────────────────────────────
  │
  ├──→ Phase 1: Agent Core ─────────────────────────────────────────
  │     │
  │     ├──→ Phase 2: Identity & Autonomy ─────────────────────────
  │     │     │
  │     │     └──→ Phase 3: Evolution & Immune System ────────────
  │     │           │
  │     │           └──→ Phase 7: Refinement & Polish ────────────
  │     │                 │
  │     │                 └──→ Phase 8: MVP Release ──────────────
  │     │
  │     ├──→ Phase 4: Security & Resilience (parallel with 2-3) ──
  │     │     └──→ Phase 7 ──────────┘
  │     │
  │     └──→ Phase 6: Advanced Cognition (parallel with 2-5) ────
  │           └──→ Phase 7 ──────────┘
  │
  └──→ Phase 5: UI & Experience (parallel with 1-4) ─────────────
        └──→ Phase 7 ──────────┘
```

## Phase Breakdown

### Phase 0: Foundation (Week 1-2)
**Dependencies:** None
**Track:** Infrastructure

#### Build: Project Skeleton
- Initialize Go module: `jarvis-agent`
- Initialize Tauri v2 project: `jarvis-ui`
- Directory structure:
  ```
  jarvis/
  ├── agent/              # Go agent binary
  │   ├── cmd/jarvis/     # Entry point
  │   ├── internal/
  │   │   ├── eventbus/   # Core event system
  │   │   ├── config/     # Config file handling
  │   │   ├── daemon/     # Service lifecycle
  │   │   ├── security/   # Keystore integration
  │   │   └── tools/      # Tool registry
  │   └── go.mod
  ├── ui/                 # Tauri desktop app
  │   ├── src/           # React frontend
  │   └── src-tauri/     # Rust backend
  └── plan/              # All plan documents
  ```

#### Build: Core Event Bus
```go
// agent/internal/eventbus/bus.go
type Event struct {
    ID          [16]byte
    Source      string    // "sensor" | "internal" | "tool" | "user"
    Type        string    // "email_received" | "concern_fired" | "tool_result"
    Priority    int       // 0-10
    Timestamp   time.Time
    Payload     interface{}
    ParentID    *[16]byte  // causality chain
}

// Interface:
type Bus interface {
    Publish(event Event)
    Subscribe(source string, handler func(Event)) Subscription
    Unsubscribe(sub Subscription)
    Close()
}

// Implementation: channel-based, buffered per subscriber
// Non-blocking publish with Dead Letter Queue (DLQ):
//   - If subscriber buffer is full → downgrade priority, route to DLQ
//   - Watchdog Supervisor monitors DLQ depth to adjust CPU Governor
//   - DLQ replayed when subscriber recovers — NEVER drop events
// Priority queue for internal events
// ~200 lines of code
```

#### Build: Config System
```go
// agent/internal/config/config.go
// TOML file at ~/.jarvis/config.toml (readable, supports comments)
// Auto-generated on first boot with defaults
// Strict JSON Schema validation enforced during boot on the Go side

type Config struct {
    Version     int              // schema version for migration
    UserName    string           // "Deepak"
    StoragePath string           // "~/.jarvis"
    LLM         LLMConfig        // endpoints
    Security    SecurityConfig   // filtering rules
    Debug       DebugConfig      // observability
}

// Validates against JSON Schema on every boot
// If malformed: boots into "recovery shell" state instead of crashing
//   → Agent: "Your config has an issue at line 12. Want me to fix it?"
// Supports: env var interpolation (${OPENAI_API_KEY})
// Supports: validation on load (required fields check)
// Auto-saves on config change
// ~300 lines of code
```

#### Build: OS Keystore Integration
```go
// agent/internal/security/keystore.go
// Interface abstracting platform keystores:
type Keystore interface {
    Store(key, value string) error
    Get(key string) (string, error)
    Delete(key string) error
    Exists(key string) bool
}

// Implementations:
// Windows: winapi.CryptProtectData / CryptUnprotectData (DPAPI)
// macOS:   Keychain via Security.framework
// Linux:   libsecret / keyctl

// The agent NEVER stores API keys in config files.
// Keys are ONLY in the OS keystore.
// ~200 lines of code
```

#### Build: CLI Framework
```go
// agent/cmd/jarvis/main.go
// Uses cobra or similar
// Commands:
//   jarvis start         → start daemon
//   jarvis stop          → stop daemon
//   jarvis status        → show health
//   jarvis config        → print/validate config
//   jarvis setup         → first-run wizard
//   jarvis debug         → debug subcommands
//   jarvis backup        → backup commands
//   jarvis help          → help
    
// ~200 lines of code
```

#### Build: CI/CD Pipeline
- GitHub Actions workflow
- Go build (linux/amd64, darwin/amd64, darwin/arm64, windows/amd64)
- Tauri build (same targets)
- Run unit tests
- Run simulation tests
- Code linting (golangci-lint)
- ~100 lines of YAML

#### Deliverables
- Working CLI that starts/stops a daemon process
- Config file auto-created on first run
- Event bus passes messages between components
- API keys stored in OS keystore
- CI passes on all platforms

#### Milestone M0: Foundation Complete
- [ ] `jarvis start` launches daemon
- [ ] `jarvis stop` kills daemon gracefully
- [ ] Config file created with defaults
- [ ] API key stored in keystore via `jarvis setup`
- [ ] Event bus passes events between goroutines
- [ ] CI builds all 4 targets

---

### Phase 1: Agent Core (Week 3-4)
**Dependencies:** Phase 0
**Track:** Agent Logic

#### Build: LLM Integration (with Grammar-Constrained Decoding + Adaptive Budget)
```go
// agent/internal/llm/client.go
// Provider-agnostic interface:
// Grammar-constrained decoding enforced at the API level:
// - OpenAI: response_format={type:"json_object"} or response_schema
// - Anthropic: tool_use mode for native structured output
// - Zero parsing failures on tool call output
// Adaptive budget scaling moved to Phase 1:
// - Real-time complexity estimation: (token_count × 0.3) + (tool_count × 0.2) + (ambiguity × 0.5)
// - Budget = base_budget × complexity_multiplier, capped by endpoint limits
// - Learned adjustment: low confidence with budget X → try X×1.5 next time

type Provider interface {
    Complete(ctx context.Context, req Request) (*Response, error)
    Stream(ctx context.Context, req Request) (<-chan Chunk, error)
    Name() string
}

type Request struct {
    Model       string
    Messages    []Message
    MaxTokens   int
    Temperature float64
}

// Adapters:
// OpenAIAdapter (compatible with: OpenAI, DeepSeek, vLLM, Ollama, etc.)
// AnthropicAdapter (Claude models)

// The agent only knows "endpoints" defined in config:
// endpoint: { type: "openai", base_url: "...", model: "...", api_key: "..." }

// Auto-discovery on boot:
// 1. Check configured endpoints
// 2. Test each: send small benchmark, measure latency
// 3. Classify purpose: "fast" vs "reasoning"
// ~500 lines of code
```

#### Build: Basic Cognition (Single Thinking Call)
```go
// agent/internal/cognition/thinker.go
// NOT the full DAG — single call with context assembly:

type ThinkingRequest struct {
    Purpose     string    // "decide" | "analyze" | "plan"
    Context     string    // compiled context (stripped, classified)
    Budget      int       // max thinking tokens
    Endpoint    string    // which LLM endpoint to use
}

func (t *Thinker) Think(req ThinkingRequest) (*ThinkingResult, error) {
    // 1. Assemble context
    // 2. Call LLM via provider
    // 3. Parse result
    // 4. Return: decision + reasoning + confidence
}

// ~200 lines of code
```

#### Build: Core Tool System
```go
// agent/internal/tools/registry.go

type Tool interface {
    Name() string
    Description() string
    Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error)
    PermissionLevel() int  // 0=auto, 1=notify, 2=block
    Timeout() time.Duration
}

// Built-in tools (Level 0):
// - read_file: read file contents
// - write_file: write to agent workspace only
// - list_dir: list directory contents
// - web_fetch: HTTP GET a URL
// - system_info: OS info, time, disk, processes
// - notify: send OS notification
// - memory_query: query memory system

// Built-in tools (Level 1):
// - email_send: send email (notifies user)
// - file_delete: delete file (notifies user)

// Built-in tools (Level 2):
// - command_execute: arbitrary shell (blocks until user approves)
// - account_delete: blocks always

// ~400 lines total for all tools + registry
```

#### Build: Basic Memory (Tier 1 + Simple Tier 2 + HNSW Foundation)
```go
// agent/internal/memory/

// Tier 1 (Working Memory): ring buffer in RAM
// - Last 500 events
// - Sub-millisecond access
// - ~100KB

// Tier 2 (Episodic Buffer): SQLite or BoltDB
// - Persistent, compressed
// - Encrypted at rest
// - ~500MB budget

// Storage engine: DuckDB with vector extension (not SQLite)
// - Text content encrypted at app layer (AES-256-GCM)
// - Embedding vectors + metadata stored as plaintext for sub-ms search
// - No need to decrypt entire DB to perform similarity queries

// HNSW Index (foundation for later T4 semantic graph):
// - Hierarchical Navigable Small World graph in Go memory
// - 100K node capacity (~200MB RAM, within 2GB budget)
// - Background goroutine: every 5s, compute similarity between
//   current context buffer and index vectors
// - High-scoring T3/T4 memories prefetched into T1 cache
// - ~2ms latency per query

// Simple interface:
type Memory interface {
    Store(event Event) error
    Query(q Query) ([]MemoryRecord, error)
    Recent(limit int) ([]MemoryRecord, error)
}

// Full 5-tier design deferred to later phase
// ~500 lines of code
```

#### Build: Gene Pool Initialization
```go
// agent/internal/evolution/gene.go
// Basic gene structure + initial population:

type Gene struct {
    ID              [16]byte
    Kind            string    // "action" | "concern" | "personality"
    Description     string
    Alleles         map[string]interface{}
    Fitness         float64
    LifetimeTrials  int
    Birth           time.Time
    Alive           bool
    Lineage         []GeneID
}

// Initial population: ~50 seed genes covering:
// - Email checking concern
// - Time awareness
// - Personality basics (conciseness, politeness)
// - Tool selection preferences
// - ~200 lines of code
```

#### Build: Local TTS
```go
// agent/internal/voice/tts.go
// Use Piper TTS (ONNX-based, GPU accelerated)
// Download voice model on first use
// Queue-based: non-blocking, priority
// ~200 lines of code
```

#### Milestone M1: Agent Boots
- [ ] Agent connects to configured LLM endpoint
- [ ] Agent can execute at least one tool (e.g., `system_info`)
- [ ] Agent stores recent events in memory
- [ ] Gene pool has 50+ initialized genes
- [ ] Jarvis speaks via TTS: "I'm online."
- [ ] All tools work and respect permission levels

---

### Phase 2: Identity & Autonomy (Week 5-6)
**Dependencies:** Phase 1
**Track:** Agent Logic

#### Build: Commitment Graph
```go
// agent/internal/identity/commitment.go
// Full commitment graph as specified in Identity plan:

type Commitment struct {
    ID              [16]byte
    Statement       string
    Source          string    // "user_request" | "self_emergent"
    Created         time.Time
    LastHonored     time.Time
    HonorCount      int
    BreakCount      int
    Consistency     float64
    Weight          float64
    Active          bool
}

type CommitmentGraph struct {
    Commitments     []Commitment
    Reinforcements  map[[2][16]byte]float64
}
// ~300 lines
```

#### Build: Identity Narrative Regeneration
```go
// agent/internal/identity/narrative.go
// Regenerates identity every 24h from commitment graph + history
// Uses one thinking call
// Stores result: name, purpose, strengths, weaknesses, defining moments
// ~200 lines
```

#### Build: Drive System
```go
// agent/internal/drive/system.go

type Concern struct {
    ID          [16]byte
    Type        string    // "periodic" | "curiosity" | "goal"
    Description string
    Priority    float64
    LastChecked time.Time
    Interval    time.Duration
    TriggerFn   func(Context) bool
    ActionFn    func(Context) error
}

// Drive system generates internal events from concerns/goals/curiosities
// Internal events are published to the same event bus as external events
// The agent treats both equally
// ~300 lines
```

#### Build: Relationship Model
```go
// agent/internal/identity/relationship.go
type RelationshipStage string  // "stranger" → "confidant"

type RelationshipModel struct {
    Stage           RelationshipStage
    TrustLevel      float64
    Rapport         float64
    AutonomyLevel   float64
    StageSince      time.Time
}
// ~200 lines
```

#### Build: Personality Matrix with Context Modulation
```go
// agent/internal/personality/matrix.go
// Simple version of the personality system:
// - Dimensions as map[string]float64
// - Context-based modulation based on time, user state, topic
// - Consistency engine (prevents contradictions)
// - Feedback uptake (shifts from user reactions)
// ~300 lines
```

#### Build: Meta-Cognition Cycle
```go
// agent/internal/cognition/metacognition.go
// Runs during idle:
// 1. Review recent decisions
// 2. Evaluate concern effectiveness
// 3. Check knowledge gaps
// 4. Generate new concerns from patterns
// ~300 lines
```

#### Milestone M2: Agent Has Identity
- [ ] Commitment graph has 15+ commitments
- [ ] Identity narrative is generated and stable
- [ ] Drive system generates internal events
- [ ] Relationship model progresses from stranger
- [ ] Personality adapts to context (different tone at different times)
- [ ] Meta-cognition runs during idle

---

### Phase 3: Evolution & Immune System (Week 7-8)
**Dependencies:** Phase 2
**Track:** Agent Logic

#### Build: Full Gene Pool Evolution Engine
```go
// agent/internal/evolution/engine.go
// Natural selection WITHOUT LLM (pure math):

type EvolutionEngine struct {
    Population       map[string][]*Gene  // genes keyed by niche
    MaxPopulation    int                 // 1000 per niche
    MutationRate     float64             // 0.1
    SelectionPressure float64            // 0.8
    Generation       int
    AvgFitness       float64
    Diversity        float64
}

func (e *EvolutionEngine) Tick() {
    // 1. Cull bottom 10% (lowest effective fitness)
    // 2. Tournament select 2 parents
    // 3. Reproduce: 70% mutation, 30% crossover
    // 4. New gene enters niche, replaces lowest-fitness
}
// ~400 lines
```

#### Build: Niche Detection via LSH
```go
// agent/internal/evolution/niche.go
// Emergent niche detection via Locality Sensitive Hashing (LSH):
// - O(1) per gene — binary hash operations, near-zero CPU
// - Genes hash into buckets based on behavior similarity
// - Each bucket IS a niche — no iterative clustering needed
// - Niche splitting: bucket diversity exceeds threshold
// - Niche merging: two buckets have statistically identical distributions
// - No K-Means or DBSCAN — avoids CPU starvation on 10K genes
// ~300 lines
```

#### Build: Implicit Telemetry Engine
```go
// agent/internal/evolution/telemetry.go
// OS-level implicit feedback signals — no LLM involved:
// - Track: window focus changes, scroll activity, copy events, close timing
// - Heuristic scoring: stay-on-output >5s = positive, switch-away-fast = negative
// - Lower weight than explicit feedback but 10-100x denser signal
// - Feeds into same Bayesian fitness update as explicit feedback
// - Ensures gene pool never starves for signal even with quiet users
// ~200 lines
```

#### Build: Natural Selection Math Implementation
```go
// agent/internal/evolution/selection.go
// Tournament selection: pick 3 random, return fittest
// Crossover: combine alleles from two parents
// Mutation: randomly modify one allele (bounded)
// Fitness calculation: Bayesian update from user reactions + implicit telemetry
// Energy cost: effective fitness = fitness / (1 + 0.01 * token_cost)
// ~200 lines
```

#### Build: Immune Surveillance
```go
// agent/internal/immune/surveillance.go
// Continuous monitoring of gene pool health:
// - Fitness trend tracking
// - Anomaly detection (fitness drops, oscillation)
// - Silent failure counting
// - Drift velocity measurement
// ~200 lines
```

#### Build: Gene Therapy
```go
// agent/internal/immune/therapy.go
// Auto-repair mechanisms:
// - Ancestor reversion (replace with fit ancestor)
// - Crossover repair (crossover with healthy relative)
// - Niche restoration (re-seed with oracle genes)
// - Mutation rate adjustment
// - Archived lineage revival
// ~300 lines
```

#### Build: Antibody Generation
```go
// agent/internal/immune/antibody.go
// When a test fails, generate new tests around the failure boundary:
// - Uses one small thinking call
// - Generates 3-10 variant tests
// - Tests are added to permanent test suite
// - Failure becomes part of immune memory
// ~200 lines
```

#### Build: Inflammatory Response
```go
// agent/internal/immune/inflammation.go
// Immediate acute response:
// - Detect: fitness drop > 20%, user negative streak >= 3, test failure rate > 30%
// - Action: freeze the affected niche (stop mutations, stop actions)
// - Resolution: next idle cycle, diagnose and treat
// - Recovery: gradual thaw over 3 cycles
// ~200 lines
```

#### Build: Sentinel (Meta-Immune)
```go
// agent/internal/immune/sentinel.go
// Simple 3-function system that watches the immune system:
// - Track immune action success rate
// - Track oscillation index
// - Track oracle query rate
// - Interventions: freeze immune genes, reset to last stable state
// - Fixed code (not evolved), separate goroutine
// ~200 lines
```

#### Build: LLM Response Corpus
```go
// agent/internal/test/corpus.go
// Record prompt-response pairs during normal use
// Store in ~/.jarvis/test_corpus/
// Replay during testing (zero token cost)
// Staleness detection: archive if not matched in 30 days
// ~200 lines
```

#### Milestone M3: Agent Self-Evolves
- [ ] Gene pool evolves naturally over simulated time
- [ ] Niches form, split, and merge autonomously
- [ ] Low-fitness genes die off without user intervention
- [ ] Immune system detects and repairs gene degradation
- [ ] Sentinel catches immune system failures
- [ ] Tests run against recorded corpus (zero token cost)
- [ ] Inflammatory response triggers and resolves within minutes

---

### Phase 4: Security & Resilience (Week 9-10)
**Dependencies:** Phase 1
**Track:** Infrastructure (parallel with Phase 2-3)

#### Build: Data Classification Engine
```go
// agent/internal/security/classifier.go
// Pattern-based classification:
// - Credit card numbers: regex \b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b
// - SSN: regex \b\d{3}-\d{2}-\d{4}\b
// - Bank accounts: regex \b\d{12,17}\b
// - Keywords: "confidential", "secret", "private", "password", "api_key", "token:"
// Returns: classification level (critical / confidential / internal / public)
// ~200 lines
```

#### Build: PII Detection (NER Model, Not Regex)
```go
// agent/internal/security/filter.go
// Applied BEFORE any cloud LLM call:
// - Primary: GLiNER-nano quantized NER model (~50MB RAM, local)
//   Understands semantic context — knows "4111..." is PII in one sentence
//   but a product key in another
// - Fallback: regex patterns for anything NER misses
// - Rule 1: Critical data (card, SSN, bank) → BLOCK
// - Rule 2: Confidential data (keywords) → REDACT
// - Rule 3: Everything else → pass through
// User override: one-time, confirmed twice, logged
// ~300 lines
```

#### Build: Local-First Processing
```go
// agent/internal/security/local_first.go
// All tool calls execute locally
// Context compiler strips identity metadata before cloud send
// Raw emails/files NEVER leave the machine — only compiled summaries
// ~200 lines
```

#### Build: Privacy Budget
```go
// agent/internal/security/budget.go
// Daily limit of privacy units
// Each data type costs different units
// Internal: 1 unit, Confidential: 10 units
// If budget exhausted → fall back to local model
// User can override: increase budget for the day
// Monthly report: "98% of cloud sends were Internal or lower"
// ~200 lines
```

#### Build: Backup Engine (Google One — Git-Like State Tree)
```go
// agent/internal/backup/engine.go
// Google Drive API v3 integration:
// - OAuth2 authentication (stored in OS keystore)
// - Zero-knowledge: encrypt BEFORE upload (AES-256-GCM)
// - Append-only state tree (like Git):
//   Every gene pool mutation → encrypted WAL delta → push to Drive
//   Delta size: ~1KB per push. Thousands per day = ~1MB/day
//   Full snapshot: once per week (~50MB)
// - Restore: replay delta chain from last full snapshot
// - No data loss. Never triggers rate limits (small continuous pushes).
// ~500 lines
```

#### Build: Restore Engine
```go
// agent/internal/backup/restore.go
// Restore modes:
// - Latest: restore most recent backup
// - Pick: user selects from available backups
// - Selective: restore specific components
// Auto-detection: integrity check on every boot
// Auto-repair: if gene pool corrupt, restore from latest
// ~300 lines
```

#### Build: Action Vault (Lightweight Audit Log)
```go
// agent/internal/security/vault.go
// Append-only log of all security-relevant events:
// - Cloud sends (data classification, size, endpoint)
// - Blocks (critical data detected, never sent)
// - Redactions (confidential content redacted)
// - Overrides (user allowed confidential content)
// - Backups (success, failure, size)
// ~200 lines
```

#### Milestone M4: Agent Is Secure & Backed Up
- [ ] Credit card numbers are blocked from cloud send
- [ ] Confidential content is redacted before cloud send
- [ ] User can override with confirmation
- [ ] Backups run on schedule to Google One
- [ ] Gene pool auto-restores from backup if corrupted
- [ ] All security events are logged

---

### Phase 5: UI & Experience (Week 11-12)
**Dependencies:** Phase 0 + Phase 1
**Track:** UI

#### Build: Tauri Shell
- Tauri v2 project with Rust backend
- System tray integration (always running, minimized to tray)
- Hotkey registration: Alt+Space to toggle
- Window management: show/hide/focus
- IPC commands: communicate with agent daemon via WebSocket
- ~500 lines (Rust) + project config

#### Build: GPU Probe & Fallback
```rust
// ui/src-tauri/src/gpu.rs
// On boot: probe GPU context in order:
// 1. WebGPU → full sphere + 10K particles
// 2. WebGL2 → simplified sphere + 500 particles
// 3. Canvas2D → gradient circle, no particles
// Report capability back to UI layer for renderer selection
// ~100 lines (Rust)
```

#### Build: Presence Sphere
```go
// ui/src/components/Sphere.tsx
// Three.js + react-three-fiber
// Primary: WebGPU-backed glass rendering
// Fallback: WebGL2 simplified
// Fallback2: Canvas2D gradient
// Effects when available:
// - Refraction (background distortion)
// - Fresnel reflections (edge glow)
// - Environment mapping
// - Chromatic aberration
// State-based color: blue (idle), cyan (thinking), gold (speaking), red (urgent)
// Breathing animation: 4s inhale, 4s exhale
// Ripple effect when speaking
// ~500 lines (TypeScript + shaders)
```

#### Build: Particle System (GPU Compute)
```go
// ui/src/components/Particles.tsx
// Tiered based on GPU capability:
// WebGPU: 10,000 GPU-computed particles, zero CPU overhead
// WebGL2: 500 CPU-managed particles, still smooth
// Canvas2D: static glow effect only
// Behavior: orbital drift, state-reactive acceleration, voice ripple
// ~200 lines (TypeScript + shaders)
```

#### Build: Ambient Glow Effect
```go
// ui/src/components/AmbientGlow.tsx
// Screen edge glow rendered via canvas overlay
// Color matches sphere state
// Breathing pulse matches sphere
// Multi-monitor: follows active monitor
// ~100 lines
```

#### Build: Communication Queue
```go
// agent/internal/communication/queue.go
// Messages are queued with delivery strategy:
// - Priority: 0-10
// - Delivery strategy: "immediate" | "next_break" | "when_idle" | "daily_summary"
// - Delivery based on user state (busy → defer, idle → immediate)
// - Spoken vs text-only based on priority
// ~300 lines
```

#### Build: Voice Protocol
```go
// agent/internal/communication/voice.go
// Three-layer communication:
// Layer 1 (spoken): only if priority >= 5, only essential message, ~5-10 words
// Layer 2 (visual card): appears near sphere, ~50 words, fades after 10s
// Layer 3 (full text): detail panel, complete information
// ~200 lines
```

#### Build: System Tray Integration
```go
// agent/internal/daemon/tray.go
// System tray icon with context menu:
// - Show/Hide window
// - Status indicator (connected, thinking, idle, degraded)
// - Quick actions: "Ask Jarvis", "Recent Activity", "Settings"
// - Quit
// ~200 lines (platform-specific)
```

#### Build: Causal Graph UI (Basic)
```go
// ui/src/components/CausalGraph.tsx
// Interactive DAG visualization:
// - Nodes: events, decisions, tool calls
// - Edges: causality ("triggered", "caused", "responded to")
// - Color-coded: green (success), yellow (partial), red (failure)
// - Click to expand, drag to rearrange
// - Filter by component, time range
// ~300 lines
```

#### Milestone M5: Agent Has Full UI
- [ ] Presence sphere renders with WebGPU glass effects
- [ ] Particles animate around sphere
- [ ] Ambient glow appears on screen edges
- [ ] Voice speaks only essential information
- [ ] Communication queue respects user's focus state
- [ ] System tray icon shows agent status
- [ ] Causal graph traces decisions visually

---

### Phase 6: Advanced Cognition (Week 13-14)
**Dependencies:** Phase 1
**Track:** Agent Logic (parallel with Phase 2-5)

#### Build: Full Reasoning DAG with Deterministic Validator
```go
// agent/internal/cognition/dag.go
// Graph-based thinking instead of single call:

type DAGNode struct {
    ID              uint64
    Purpose         string    // "analyze" | "verify" | "critique" | "synthesize"
    Dependencies    []uint64  // nodes that must complete first
    ThinkingBudget  int
    Context         string    // compiled context (specific to this node's purpose)
    Result          *ThinkingResult  // populated after execution
}

type ReasoningDAG struct {
    Nodes   []DAGNode
    State   string  // "building" | "executing" | "complete" | "failed"
}

// DAG Validator (runs BEFORE execution):
// - Kahn's algorithm for topological sort check
// - Detects cycles (A→B→A) → strips cyclic edge, warns agent
// - Detects orphan nodes (no path to root) → removes or reconnects
// - Zero chance of deadlock during parallel execution

func (d *ReasoningDAG) Validate() error {
    // Topological sort via Kahn's algorithm
    // If cycle detected: remove problematic edge, log warning
    // Return validated DAG (safe to execute)
}

func (d *ReasoningDAG) Execute(ctx context.Context) error {
    // 1. Validate DAG first (Kahn's algorithm)
    // 2. Topological sort
    // 3. Execute independent nodes in parallel
    // 4. Wait for dependencies before dependent nodes
    // 5. Collect results
    // 6. Synthesize final output
}
// ~500 lines
```

#### Build: Parallel Thinking Ensemble
```go
// agent/internal/cognition/ensemble.go
// Multiple perspectives on the same problem:

type Perspective string  // "standard" | "skeptic" | "creative" | "hindsight"

type Ensemble struct {
    Perspectives  []Perspective
    Consensus     *ThinkingResult
    Disagreements []Disagreement  // where perspectives diverged
}

func (e *Ensemble) Execute(ctx context.Context, problem string) {
    // 1. Spin up N parallel thinking calls with different perspective prompts
    // 2. Wait for all to complete
    // 3. Synthesize: find consensus or flag disagreement
    // 4. Return with confidence score based on agreement level
}
// ~300 lines
```

#### Build: Thinking Trace Mining
```go
// agent/internal/cognition/trace.go
// Parse thinking trace for insights:
// - Alternatives considered
// - Abandoned reasoning paths
// - Certainty signals
// - Knowledge gaps
// - Mind changes (self-correction points)
// - Blind spots (topics NOT mentioned that should be)
// ~300 lines
```

#### Build: Multi-Pass Self-Critique Chain
```go
// agent/internal/cognition/critique.go
// SOLVE → CRITIQUE → REFINE → VERIFY — each a separate thinking call:
// - Pass 1: Solve the problem (budget: N)
// - Pass 2: Critique the solution (budget: N/2)
// - Pass 3: Refine with critique (budget: N)
// - Pass 4: Verify the refined solution (budget: N/2)
// - If verification fails → loop back to Pass 3
// ~200 lines
```

#### Build: Reasoning Debt Scheduler
```go
// agent/internal/cognition/debt.go
// Deferred deep thinking for when the agent can't think deeply right now:

type ReasoningDebt struct {
    ID              [16]byte
    Question        string
    QuickAnswer     string
    RequiredDepth   int
    ScheduledFor    time.Time
    Priority        float64
    Result          *ThinkingResult
}

func (d *ReasoningDebtScheduler) Queue(debt ReasoningDebt) {
    // Add to priority queue
    // Schedule execution during next idle cycle
    // Pre-compile context so execution is fast
}
// ~200 lines
```

#### Milestone M6: Agent Reasons Deeply
- [ ] Reasoning DAG executes with parallel branches
- [ ] Ensemble runs multiple perspectives and finds consensus
- [ ] Budget scaling learns optimal spend per problem type
- [ ] Thinking traces are mined for insights
- [ ] Self-critique chain improves solution quality
- [ ] Reasoning debts are queued and resolved during idle

---

### Phase 7: Refinement & Polish (Week 15-16)
**Dependencies:** Phase 3 + 4 + 5 + 6
**Track:** Integration

#### Build: Full Self-Fixing Test Loop
- Connect immune system → test corpus → repair loop
- Continuous: surveillance detects drift → targeted tests run → therapy applied
- All automated, runs in background
- ~200 lines of integration glue

#### Build: Panopticon Debugging Interface
```go
// agent/internal/debug/panopticon.go
// Full observability system:
// - Chained event spool (append-only, integrity-verified)
// - Independent Auditor (separate diagnosis from agent's own)
// - Speculative debug cache (common queries, zero cost)
// - Proactive alert engine (throttled, severity-graded)
// - Scoped access control
// - Context Vault (30-day independent store)
// - CLARAT commands: explain, trace, snapshot, health, drift
// ~900 lines total (all debug components)
```

#### Build: Onboarding Flow
```go
// agent/internal/onboarding/flow.go
// Complete first-run experience:
// - Auto-discovery: check env vars, existing configs
// - Express mode: API key + name, everything else auto
// - Demo mode: runs without API key (limited capabilities)
// - Progressive permission discovery (offers over days, not upfront)
// ~400 lines + UI screens
```

#### Build: Health & Drift Monitoring
```go
// agent/internal/debug/health.go
// Continuous health tracking:
// - Gene pool health (fitness, diversity, niche count)
// - Immune system status (inflammation count, sentinel status)
// - LLM endpoint health (latency, success rate)
// - Storage health (disk usage, backup status)
// - Drift report (weekly: behavior changes, trends, recommendations)
// ~400 lines
```

#### Build: Performance Optimization
- Profile evolution engine (target: <1ms per tick for 10K genes)
- Profile event bus (target: <100μs publish latency)
- Profile memory (target: <10ms query latency for Tier 2)
- Optimize LLM token usage (context compilation efficiency)
- ~200 lines of profiling + tuning

#### Build: Edge Case Hardening
- Cloud outage: queue actions, resume on reconnect
- Gene pool corruption: auto-restore from backup
- Config corruption: fall back to defaults, notify user
- Disk full: force memory eviction, warn user
- LLM timeout: retry with backoff, fall back to simpler model
- Race conditions: audit all goroutine interactions
- ~500 lines of defensive code

#### Milestone M7: Agent Is Production-Quality
- [ ] Immune system self-heals without user awareness
- [ ] All debug commands work (explain, trace, snapshot, health, drift)
- [ ] Onboarding completes in <60 seconds
- [ ] Health monitoring runs continuously
- [ ] Performance benchmarks pass (evolution: <1ms/tick, event bus: <100μs)
- [ ] Edge cases handled without crash

---

### Phase 8: MVP Release (Week 17-18)
**Dependencies:** All previous phases
**Track:** Release

#### Build: Documentation
- README.md with architecture overview
- Configuration reference
- CLI command reference
- Development setup guide
- Architecture decision records (ADRs) for key decisions

#### Build: Release Pipeline
- GitHub Actions: build → test → sign → package → release
- Release artifacts: .exe, .dmg, .tar.gz, .deb, .rpm
- Auto-update mechanism (checks GitHub releases on boot)
- Semantic versioning

#### Build: Final Integration Testing
- 7-day sandbox simulation (simulated user, full agent)
- Verify: gene pool fitness improves over 7 simulated days
- Verify: immune system catches and repairs all injected faults
- Verify: zero security violations
- Verify: backup and restore works end-to-end

#### Build: Bug Fixes
- Triage all known issues
- Fix critical and high-priority bugs
- Document known limitations and workarounds

#### Milestone M8: MVP Release
- [ ] Downloads and setup takes <60 seconds
- [ ] Agent runs autonomously for 7+ days without issues
- [ ] Gene pool evolves and improves over time
- [ ] Immune system catches and heals issues
- [ ] Security filter blocks sensitive data
- [ ] Backups run on schedule to Google One
- [ ] UI works with glass sphere and voice
- [ ] Critical and high-priority bugs resolved
- [ ] Release artifacts published

---

## Parallel Track Strategy

```
Week:    1-2    3-4    5-6    7-8    9-10   11-12   13-14   15-16   17-18
         ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐
Track A  │ P0  │ │ P1  │ │ P2  │ │ P3  │ │ P3  │ │ P6  │ │ P7  │ │ P8  │
Track B  │     │ │     │ │ P4  │ │ P4  │ │     │ │     │ │     │ │     │
Track C  │     │ │     │ │     │ │     │ │ P5  │ │ P5  │ │     │ │     │
Track D  │ CI  │ │ CI  │ │ CI  │ │ CI  │ │ CI  │ │ CI  │ │ CI  │ │ RLS │
         └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘ └─────┘

P0 = Foundation
P1 = Agent Core
P2 = Identity & Autonomy
P3 = Evolution & Immune
P4 = Security & Resilience
P5 = UI & Experience
P6 = Advanced Cognition
P7 = Refinement & Polish
P8 = MVP Release
CI = CI pipeline maintenance
RLS = Release
```

## MVP Definition

The minimum viable Jarvis has:

1. **Boots and runs** as a system service (daemon, auto-start)
2. **Connects to any OpenAI-compatible LLM** (provider-agnostic)
3. **Executes basic tools** (read/write files, web fetch, system info, send email)
4. **Has a working gene pool** (initialized, evolves from user feedback)
5. **Forms a stable identity** (commitments, relationship model, personality)
6. **Self-evolves** (gene pool evolves without human intervention)
7. **Self-heals** (immune system detects and repairs degradation)
8. **Secures your data** (credit card numbers blocked, confidential content redacted)
9. **Backs up to Google One** (encrypted before upload)
10. **Has a UI** (presence sphere, voice output, detail panel)
11. **Communicates intelligently** (speaks only essentials, shows full detail in text)
12. **Survives crashes** (auto-restart, state recovery)
13. **Can be debugged** (causal graph, trace command, health report)

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation | Phase |
|------|-----------|--------|------------|-------|
| LLM API changes break the agent | Medium | High | Provider-agnostic interface, test corpus catches drift, auto-fallback | 1 |
| Gene pool evolves into unstable state | Low | High | Immune system + sentinel, auto-restore from backup | 3 |
| WebGPU not available on all hardware | Medium | Medium | Fallback to Canvas2D renderer, graceful degradation | 5 |
| Google One API changes | Low | Medium | Abstract storage interface, support local-only fallback | 4 |
| Cross-platform edge cases | Medium | Medium | CI builds and tests all 4 platforms | 0 |
| User's LLM budget runs high | Medium | Low | Adaptive budget scaling, reasoning debt scheduler, token tracking | 6 |
| TTS model quality is poor | Low | Low | Support multiple voice models, user-switchable | 5 |
| Microphone access permission issues | Medium | Low | Clear permission prompts, fall back to text-only | 5 |

## Key Interfaces (For Cross-Component Communication)

### Agent Daemon → UI (WebSocket)
```json
{
  "type": "state_update",
  "timestamp": "2026-06-02T09:42:00Z",
  "state": {
    "mode": "active",
    "thinking": false,
    "speaking": true,
    "last_event": "email_analyzed"
  },
  "visual": {
    "sphere_color": [0.2, 0.6, 1.0],
    "sphere_intensity": 0.8,
    "ripple": true
  },
  "speak": "The Q3 draft is ready.",
  "text": { ... },
  "trace_id": 12847
}
```

### Agent Daemon → OS (Notifications)
```go
type Notification struct {
    Title       string
    Body        string
    Priority    int
    Actionable  bool
}
```

### Agent Daemon → Backup (Google Drive)
```go
// Encrypted blob + manifest
type BackupManifest struct {
    ID           string
    CreatedAt    time.Time
    Type         string    // "gene_pool" | "full" | "config"
    Integrity    string    // SHA-256
    SizeBytes    int64
}
```

### Agent Internal (Event Bus Message)
```go
type Event struct {
    ID          [16]byte
    Source      string
    Type        string
    Priority    int
    Timestamp   time.Time
    Payload     interface{}
    ParentID    *[16]byte  // causality
}
```

## Reference Plan Documents

All detailed plan documents are in the `plan/` directory:
- `01-architecture.md` — Autonomy & proactivity
- `02-memory-system.md` — Fractal associative memory
- `03-tools-actions.md` — Cutting-edge tool system
- `04-llm-integration.md` — Provider-agnostic LLM
- `05-daemon-infrastructure.md` — Daemon lifecycle
- `06-cognition-architecture.md` — Fluid cognition
- `07-personality-behavior.md` — Emergent personality
- `08-communication-ui.md` — Jarvis presence system
- `09-identity-self-concept.md` — Commitment field
- `10-evolution-growth.md` — Recursive genetic ecology
- `11-security-privacy.md` — Targeted protection
- `12-onboarding-setup.md` — 60-second setup
- `13-backup-restore.md` — Google One backup
- `14-testing-strategy.md` — Holobiotic immune system
- `15-debugging-observability.md` — Panopticon
