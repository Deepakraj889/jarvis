# Jarvis — Autonomous AI Agent

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go)](https://go.dev)
[![Rust](https://img.shields.io/badge/Rust-2021%20ed.-DEA584?logo=rust)](https://rust-lang.org)
[![Tauri v2](https://img.shields.io/badge/Tauri-v2-FFC131?logo=tauri)](https://v2.tauri.app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Jarvis is an autonomous AI agent with a modular, event-driven architecture. It comprises a **Go daemon** (core agent runtime), a **Tauri v2 desktop shell**, and a **React/TypeScript frontend** for rich user interaction.

## Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                     TAURI v2 SHELL (Rust)                     │
│  ┌────────────────────────────────────────────────────────┐  │
│  │              REACT / TYPESCRIPT UI                      │  │
│  │  WebGL Particles · ThreeSphere · Voice · Detail Panel  │  │
│  └───────────────────────┬────────────────────────────────┘  │
│                          │ IPC (Tauri Commands)               │
│  ┌───────────────────────┴────────────────────────────────┐  │
│  │              GO AGENT DAEMON                            │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────────────┐  │  │
│  │  │ EventBus │ │   LLM    │ │    Memory (5-tier)      │  │  │
│  │  └──────────┘ └──────────┘ └────────────────────────┘  │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────────────┐  │  │
│  │  │Evolution │ │  Immune  │ │   Security Sandbox     │  │  │
│  │  └──────────┘ └──────────┘ └────────────────────────┘  │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────────────┐  │  │
│  │  │Cognition │ │Personality│ │   Identity & Backup   │  │  │
│  │  └──────────┘ └──────────┘ └────────────────────────┘  │  │
│  └─────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

## Quick Start

```bash
# 1. Clone and enter the agent directory
cd agent

# 2. Build the daemon
go build ./cmd/jarvis

# 3. Run first-time setup
./jarvis setup

# 4. Start the agent
./jarvis start

# 5. (Optional) Launch the desktop UI
cd ../ui
npm install
npm run tauri dev
```

## Features — 8 Phase Roadmap

| Phase | Name | Description |
|-------|------|-------------|
| **0** | **Foundation** | Project skeleton, event bus, config system, OS keystore, CLI framework |
| **1** | **Agent Core** | LLM integration, memory store, tool registry, daemon lifecycle |
| **2** | **Identity & Autonomy** | Self-concept, commitment engine, goal-driven orchestration, reflection |
| **3** | **Evolution & Immune** | Gene pool evolution, self-healing, anomaly detection, prompt refinement |
| **4** | **Security & Resilience** | Sandbox execution, policy enforcement, audit logging, rate limiting |
| **5** | **UI & Experience** | Tauri shell, WebGL particles, voice I/O, presence sphere, onboarding |
| **6** | **Advanced Cognition** | Task decomposition, planning, recursive reasoning, theory of mind |
| **7** | **Refinement & Polish** | Performance tuning, edge case hardening, documentation, MVP release |

## CLI Reference

| Command | Description |
|---------|-------------|
| `jarvis start` | Launch the agent daemon |
| `jarvis stop` | Gracefully shut down the daemon |
| `jarvis status` | Report daemon health and uptime |
| `jarvis config` | View or modify runtime configuration |
| `jarvis setup` | First-run initialization wizard |
| `jarvis debug` | Enter interactive debug mode |

## Configuration

Configuration is stored in `~/.jarvis/config.toml` (TOML format, auto-generated on first boot). Key sections:

```toml
[user]
name = "Deepak"

[llm]
endpoint = "https://api.openai.com/v1"
model = "gpt-4"
# API key stored in OS keystore, never in config file

[security]
sandbox_enabled = true
audit_log = true

[debug]
observability = true
```

## Development Setup

### Prerequisites

| Tool | Version |
|------|---------|
| Go | 1.26+ |
| Rust/Cargo | Latest (edition 2021) |
| Node.js | 20+ |
| Tauri v2 CLI | `cargo install tauri-cli --version "^2"` |

### Setup

```bash
# Agent daemon
cd agent
go mod tidy
go build ./cmd/jarvis

# Desktop UI
cd ../ui
npm install
npm run tauri dev
```

### Project Structure

```
jarvis/
├── agent/                    # Go agent daemon
│   ├── cmd/jarvis/           # Entrypoint
│   ├── internal/             # Core subsystems
│   │   ├── eventbus/         # Pub/sub event bus
│   │   ├── llm/              # LLM integration
│   │   ├── memory/           # Memory store
│   │   ├── evolution/        # Self-improvement engine
│   │   ├── immune/           # Anomaly detection
│   │   ├── security/         # Sandbox & policy
│   │   ├── backup/           # State snapshots
│   │   ├── cognition/        # Planning & reasoning
│   │   ├── personality/      # Interaction model
│   │   ├── communication/    # IPC & networking
│   │   ├── config/           # Configuration management
│   │   ├── daemon/           # Process lifecycle
│   │   ├── debug/            # Debug tooling
│   │   ├── drive/            # Goal-driven orchestration
│   │   ├── identity/         # Agent identity & attestation
│   │   ├── onboarding/       # First-run experience
│   │   ├── tools/            # Tool execution sandbox
│   │   └── voice/            # Speech I/O
│   ├── pkg/                  # Public libraries
│   ├── go.mod / go.sum
├── ui/                       # Tauri v2 desktop UI
│   ├── src/                  # React/TypeScript app
│   ├── src-tauri/            # Rust Tauri backend
│   ├── package.json
│   └── vite.config.ts
├── plan/                     # Design docs & RFCs (15 sub-plans)
├── .github/workflows/        # CI / release pipelines
├── CONTRIBUTING.md
└── SECURITY.md
```

## License

MIT — see [LICENSE](LICENSE) for details.
