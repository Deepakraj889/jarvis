# Jarvis — Autonomous AI Agent

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go)](https://go.dev)
[![Build Status](https://github.com/Deepakraj889/jarvis/actions/workflows/ci.yml/badge.svg)](https://github.com/Deepakraj889/jarvis/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Jarvis is an autonomous AI agent with a modular, event-driven architecture. It comprises a **Go daemon** (core agent runtime), a **Tauri v2 desktop shell**, and a **React/TypeScript frontend** for rich user interaction.

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                    Tauri v2 UI                       │
│  ┌───────────────────────────────────────────────┐  │
│  │           React / TypeScript Frontend          │  │
│  └──────────────┬────────────────────────────────┘  │
│                 │ WebSocket / IPC                    │
│  ┌──────────────▼────────────────────────────────┐  │
│  │              Go Agent Daemon                   │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────┐ │  │
│  │  │ EventBus │ │   LLM    │ │    Memory      │ │  │
│  │  └──────────┘ └──────────┘ └────────────────┘ │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────┐ │  │
│  │  │Evolution │ │  Immune  │ │   Security     │ │  │
│  │  └──────────┘ └──────────┘ └────────────────┘ │  │
│  │  ┌──────────┐ ┌──────────┐ ┌────────────────┐ │  │
│  │  │Cognition │ │Personality││    Backup      │ │  │
│  │  └──────────┘ └──────────┘ └────────────────┘ │  │
│  └────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
```

## Quick Start

```bash
cd agent
go build ./cmd/jarvis
./jarvis setup
./jarvis start
```

## Features

- **Event Bus** — Decoupled pub/sub communication between all subsystems
- **LLM Integration** — Pluggable language model backends for reasoning and generation
- **Memory** — Persistent context and short/long-term memory stores
- **Evolution** — Self-improvement loop that refines prompts, tools, and behaviors
- **Immune System** — Anomaly detection and self-healing for production resilience
- **Security** — Sandboxing, policy enforcement, and audit logging
- **Backup** — Automated state snapshots and restore
- **Cognition** — Planning, reasoning, and task decomposition
- **Personality** — Configurable interaction style and emotional model
- **UI** — Tauri v2 desktop application with React/TypeScript frontend

## Requirements

| Tool        | Version  |
|-------------|----------|
| Go          | 1.26+    |
| Rust/Cargo  | Latest   |
| Node.js     | 20+      |

## CLI Commands

| Command    | Description                          |
|------------|--------------------------------------|
| `start`    | Launch the agent daemon              |
| `stop`     | Gracefully shut down the daemon      |
| `status`   | Report daemon health and uptime      |
| `config`   | View or modify runtime configuration |
| `setup`    | First-run initialization wizard      |
| `debug`    | Enter interactive debug mode         |

## Project Structure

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
├── plan/                     # Design docs & RFCs
├── .github/workflows/        # CI / release pipelines
├── CONTRIBUTING.md
└── SECURITY.md
```

## License

MIT — see [LICENSE](LICENSE) for details.
