# LLM Integration: Provider-Agnostic, Self-Configuring

## Design Principle
Zero knowledge of any specific LLM provider. Only knows "endpoints."

## Configuration
```jsonc
{
  "endpoints": {
    "primary": {
      "type": "openai",
      "base_url": "https://api.openai.com/v1",
      "api_key": "${OPENAI_API_KEY}",
      "default_model": "gpt-4o",
      "max_tokens": 8192,
      "timeout_ms": 30000,
      "purpose": ["all"]
    }
  }
}
```

## Provider Interface
```go
type Provider interface {
    Complete(ctx context.Context, req Request) (*Response, error)
    Stream(ctx context.Context, req Request) (<-chan Chunk, error)
    Name() string
}
```
Adapters: OpenAI (compatible with DeepSeek, vLLM, Ollama, etc.), Anthropic.

## Auto-Configuration
1. Boot: check configured endpoints
2. Test each with benchmark query (measure latency, reliability, context window)
3. Assign purposes automatically based on results
4. Ongoing optimization: success rate, latency, cost per endpoint
5. If one endpoint degrades → shift traffic to alternatives

## Routing (Goal-Driven)
Agent doesn't think about "which model." It declares a purpose:
```go
type LLMRequest struct {
    Purpose   string   // "tool_selection" | "planning" | "code_gen"
    System    string
    Messages  []Message
    MaxTokens int
}
```
Router maps purpose → endpoint automatically.

## Native Thinking Support
- For models with native thinking (o1, R1, Claude extended): minimal prompt, set thinking budget, let model reason internally
- For standard models: guided prompt with step-by-step structure
- Router auto-detects model capability

## Grammar-Constrained Decoding
Never trust prompt engineering alone for structured output:

- **OpenAI/OpenAI-compatible**: Use `response_format: {type: "json_object"}` or `response_schema` at the API level. The model is forced at the logits level to produce valid structure.
- **Anthropic**: Use `tool_use` mode which enforces native structured output through the tool calling interface.
- **Result**: Zero parsing failures tool call output. Zero wasted cognitive cycles on retries. The reasoning DAG always receives valid input.

## Caching
Deterministic requests (same input → same expected output) use a response cache. TTL varies by request type.
