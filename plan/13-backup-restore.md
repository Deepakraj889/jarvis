# Backup & Restore: Google One Native

## What Gets Backed Up
| Asset | Irreplaceable | Frequency | Size |
|-------|--------------|-----------|------|
| Gene pool | ✅ Yes | Every 6h | ~50MB |
| Memory T2-T4 | ⚠️ Partial | Every 24h | ~1.5GB |
| Config | ❌ No | On change | ~10KB |
| Plugins | ❌ No | On change | Variable |

## Storage: Google One (Primary) + Local (Cache)
Backups are encrypted BEFORE upload (AES-256-GCM, zero-knowledge to Google). Google sees only ciphertext.

OAuth2 authentication, token stored in OS keystore. Auto-refreshes.

## Backup Strategy: Append-Only State Tree (Git-Like)
Instead of periodic full backups, use an append-only state tree:

- **Continuous delta diffs**: Every gene pool mutation is written as an encrypted WAL delta. Pushed to Google One constantly — never triggers rate limits because each push is small.
- **Full snapshot**: Once per week. Rebuilt from the delta chain on the agent side, compressed, encrypted, uploaded.
- **Restore**: Replay the delta chain from last full snapshot to reconstruct current state. No data loss — every mutation is captured.
- **Bandwidth**: ~1KB per delta push. Thousands of pushes per day = ~1MB/day of deltas. Full snapshot ~50MB once per week.

## Restore Modes
- Latest: restore most recent
- Pick: user selects from available backups
- Selective: restore specific components

## Auto-Health
- Hourly: verify gene pool integrity
- If corrupt: auto-restore from latest backup
- Hourly: verify backup exists and is valid
- If no valid backup: create one immediately

## Hybrid Storage
| Copy | Location | Purpose |
|------|----------|---------|
| Primary | Google One | Survives disk failure |
| Cache | Local | Fast restore |
| Fallback | Local (if offline) | Queued, syncs on reconnect |
