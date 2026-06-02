# Memory: Fractal Associative Memory

## 2GB Budget Allocation
- T1: Working Memory (RAM, 50MB) — last 30 min raw context
- T2: Episodic Buffer (DuckDB + HNSW, 500MB) — every event, last 6 months, vector-similarity native
- T3: Compressed Archive (DuckDB, 1GB on disk) — everything older, progressively compressed
- T4: Semantic Graph (RAM, 200MB) — extracted knowledge, Bayesian beliefs, NEVER DELETED
- T5: Procedure Cache (RAM, 50MB) — successful plans indexed by situation
- Indexes + Overhead: 200MB

**Storage engine: DuckDB with vector extension** (not SQLite). Text content encrypted at application layer (AES-256-GCM) but embedding vectors and metadata stored as plaintext — enables sub-millisecond vector similarity search without decrypting entire database.

## Memory Record Format
```go
type Memory struct {
    ID              [16]byte
    ParentIDs       [][16]byte
    ChildIDs        [][16]byte
    Associations    []Association
    Timestamp       time.Time
    EventType       string
    Content         []byte          // compressed
    Embedding       []float32       // 384-dim
    ContextVector   Context         // user state at time
    Importance      float64
    Confidence      float64
    CompressionLevel int            // 0=raw → 5=max
}
```

## Never-Forget Mechanism
Individual events get merged away, but extracted knowledge persists forever in T4:
- Raw details → compressed over time
- Extracted patterns → persist forever in T4, confidence only rises
- Contradictory evidence → confidence goes down, new belief forms

## Retrieval (→ LLM, ~500 tokens max)
1. **HNSW Prefetch** — Hierarchical Navigable Small World index built in Go memory for T4 semantic graph. Background goroutine every 5s computes cosine similarity between current context buffer and T4 vectors. High-scoring T3/T4 memories prefetched into T1 cache before LLM call. ~2ms latency per query for 100K nodes (~200MB RAM within 2GB budget).
2. Associative activation: from seed (context), spread through links
3. Priority scoring: relevance × recency × confidence × emotional_match
4. Dedup & merge: multiple memories saying same thing → 1 with highest confidence
5. Truncate: top results until token budget exhausted
