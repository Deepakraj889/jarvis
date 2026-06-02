package tools

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

func NewRegistry() *Registry {
	r := &Registry{
		tools: make(map[string]Tool),
	}

	for _, t := range getBuiltinTools() {
		r.tools[t.Name()] = t
	}

	RegisterMetaTools(r)
	SetRegistryInstance(r)

	return r
}

func (r *Registry) Register(t Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := t.Name()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool %q already registered", name)
	}

	r.tools[name] = t
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
}

func (r *Registry) Execute(ctx context.Context, name string, input map[string]interface{}) (*Result, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("tool %q not found", name)
	}

	ctx, cancel := context.WithTimeout(ctx, tool.Timeout())
	defer cancel()

	done := make(chan struct{})
	var result *Result
	var execErr error

	go func() {
		result, execErr = tool.Execute(ctx, input)
		close(done)
	}()

	select {
	case <-done:
		return result, execErr
	case <-ctx.Done():
		return nil, fmt.Errorf("tool %q timed out after %v", name, tool.Timeout())
	}
}

type simpleTool struct {
	name            string
	desc            string
	fn              func(context.Context, map[string]interface{}) (*Result, error)
	permissionLevel int
	timeout         time.Duration
}

func (t *simpleTool) Name() string        { return t.name }
func (t *simpleTool) Description() string { return t.desc }
func (t *simpleTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	return t.fn(ctx, input)
}
func (t *simpleTool) PermissionLevel() int   { return t.permissionLevel }
func (t *simpleTool) Timeout() time.Duration { return t.timeout }
