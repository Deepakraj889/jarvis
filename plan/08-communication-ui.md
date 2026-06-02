# Communication & UI: Jarvis Presence System

## Core Paradigm Shift
Jarvis is not an app you open. Jarvis is a **presence in your space**. The glass sphere IS Jarvis — its visual body, communication interface, attention indicator.

## Architecture
```
Tauri Shell (Rust) ← IPC → Web Frontend (TypeScript + React)
                                    ├── Three.js / R3F (Sphere rendering)
                                    ├── WebGPU Compute (Particles)
                                    ├── GSAP (Animations)
                                    └── Piper TTS (Local voice)
Agent Daemon (Go) ← WebSocket → UI
```

## GPU Probe & Fallback
Rust backend probes GPU context on boot:
- If WebGPU available → full sphere + 10,000 particles
- If WebGPU fails → fallback to optimized WebGL2 renderer with 500 particles
- If neither → fallback to Canvas2D with simplified sphere (no glass, no particles)
- Always maintains 60FPS — rendering degrades gracefully, never crashes

## The Presence Sphere
Always-on-top transparent window rendering a 3D glass sphere:
- Primary: WebGPU (refraction, Fresnel, chromatic aberration, subsurface scattering)
- Fallback: WebGL2 (simplified reflections, no aberration)
- Fallback2: Canvas2D (gradient circle with glow)
- State-based color: blue (idle), cyan (thinking), gold (speaking), red (urgent)
- Breathing animation: 4s inhale/4s exhale when thinking
- Ripple effect when speaking
- Iris opening effect when important
- Shrinks to 60x60px when idle, expands on interaction

## Particle System
- WebGPU: 10,000 GPU-computed particles, zero CPU overhead
- WebGL2: 500 particles (CPU-managed, still smooth)
- Canvas2D: Static glow effect only (no particles)

## Three-Layer Communication
- **Layer 1 (Spoken)**: Only if priority >= 5, ~5-10 words. "The Q3 draft is ready."
- **Layer 2 (Visual Card)**: Near sphere, ~50 words, fades after 10s.
- **Layer 3 (Full Text)**: Detail panel, complete information.

## Voice Protocol
Speaks only 20% of what text shows. Never narrates intermediate steps.
- Priority < 5: text only
- Priority 5-7: spoken + visual card
- Priority > 7: spoken + visual + full

## Communication Queue
Messages are queued with smart delivery based on user state:
- In meeting → queue for next break
- Deep work → daily summary
- Casual → immediate
- Away → queue, deliver on return

## Attention-Responsive (No Camera)
Uses: idle time, keystroke rate, active window category, calendar events, screen lock state. No webcam needed.

## Ambient Glow
Screen edge glow via GPU overlay. Color matches sphere state. Visible from across the room.
