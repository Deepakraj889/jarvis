# Onboarding & Setup: 60 Seconds to Running

## The Goal
Download to running Jarvis in under 60 seconds. Zero manual config. Everything auto-discovered or prompted naturally.

## Flow
- 00-05s: Download binary (~20MB, single static build)
- 05-15s: Run installer, prompts for API key + name
- 15-25s: Daemon registers as system service, auto-detects OS
- 25-35s: Capability probe — tests LLM endpoint (latency, reliability)
- 35-45s: Identity seed — generates initial commitment graph
- 45-60s: Presence sphere appears, Jarvis: "I'm ready. I'll learn as we go."

## Installation Modes
```go
type InstallMode string
const (
    Express  InstallMode = "express"   // 60s, minimal prompts
    Guided   InstallMode = "guided"    // walks through each option
    Headless InstallMode = "headless"  // CLI-only, no UI
)
```

## Zero Upfront Permissions
The 60-second setup requires ONLY an API key. No OS permission dialogs during install.

Permissions are requested **just-in-time** when the agent first needs them:
- Agent needs calendar access → sphere turns red, voice says: "I need calendar access to schedule this." → UI pops the exact OS-level prompt in context.
- Agent needs microphone → first time user speaks to it → OS prompt appears naturally.
- Agent needs file access beyond workspace → first time it needs to read a file → contextual prompt.

This turns OS security friction into **proof of the agent's contextual awareness**. The user sees the agent requesting permission because it has a concrete reason, not because a checklist demands it.

## What Gets Auto-Configured
OS type, system service registration, storage path, TTS voice download (background), microphone detection.

## First Boot Sequence
1. Connect LLM (test endpoint)
2. Benchmark (latency, context window, reliability)
3. Seed genes (50 initial behavior patterns)
4. Register service (systemd/launchd/Windows Service)
5. Launch UI (Tauri shell)

## Demo Mode (No API Key)
If no credentials found, agent runs in demo mode with local-only capabilities: show time, system monitor, file list, process list, UI demo. User sees value before providing anything.

## Uninstall
Stop daemon → remove service registration → ask to keep data (default: keep for reinstall) → remove binary → done (<5 seconds).
