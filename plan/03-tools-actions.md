# Tools & Actions: Cutting-Edge Tool System

## 6 Innovations

### 1. Retrieval-Augmented Tool Selection
Not flat lists dumped into context. Embedding search over 200+ tool descriptions → top 5 relevant tools injected.

### 2. Parallel Execution Graph
LLM outputs a dependency DAG, not a sequence. Independent branches execute in parallel goroutines.

### 3. Outcome Prediction
Before executing a cached tool call, LLM predicts the output. If match → use predicted. Saves latency.

### 4. Self-Correcting Tool Memory
Every tool call stored with outcome. Future calls learn from past failures.

### 5. Confident Fuzzing
When uncertain about exact parameters, spawn multiple variants in parallel. Takes all results, returns best match.

### 6. Meta-Tools
`tool_test`, `tool_create`, `tool_disable`, `tool_optimize`, `tool_stats` — tools that manage tools.

## Permission Model (3 Levels)
- **Level 0 (Auto)**: Reads, info gathering, low-risk writes — no prompt
- **Level 1 (Notify)**: Agent says what it's about to do, user can cancel in N seconds
- **Level 2 (Authorize)**: Blocks until user confirms. Delete accounts, OS changes, format drives.

## Plugin System
Tools loaded at startup from `tools/` directory. Each is a standalone process or WASM module:
- Communicates via stdin/stdout JSON-RPC
- Can be written in any language
- Agent discovers available tools via handshake protocol

## Initial Tools
Level 0: read_file, write_file, list_dir, glob_search, grep_search, web_fetch, web_search, email_list, email_read, calendar_read, system_info, question, notify, memory_query

Level 1: email_send, email_reply, email_archive, file_delete, file_move, file_copy, calendar_create, calendar_modify, app_launch

Level 2: account_delete, account_modify, os_setting_modify, command_execute, service_install
