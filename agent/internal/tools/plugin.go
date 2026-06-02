package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

type PluginManager struct {
	plugins map[string]Tool
	mu      sync.RWMutex
}

func NewPluginManager() *PluginManager {
	return &PluginManager{
		plugins: make(map[string]Tool),
	}
}

func (pm *PluginManager) LoadFromJSON(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading plugin file: %w", err)
	}

	var plugins []JSONPlugin
	if err := json.Unmarshal(data, &plugins); err != nil {
		return fmt.Errorf("unmarshaling plugin file: %w", err)
	}

	for _, jp := range plugins {
		t := &pluginTool{
			name:            jp.Name,
			desc:            jp.Description,
			command:         jp.Command,
			permissionLevel: jp.Permission,
			timeout:         time.Duration(jp.TimeoutSec) * time.Second,
		}
		if err := pm.Register(t); err != nil {
			return fmt.Errorf("registering plugin %q: %w", jp.Name, err)
		}
	}

	return nil
}

func (pm *PluginManager) Register(t Tool) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	name := t.Name()
	if _, exists := pm.plugins[name]; exists {
		return fmt.Errorf("plugin %q already registered", name)
	}

	pm.plugins[name] = t
	return nil
}

func (pm *PluginManager) Get(name string) (Tool, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	t, ok := pm.plugins[name]
	return t, ok
}

func (pm *PluginManager) List() []Tool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	tools := make([]Tool, 0, len(pm.plugins))
	for _, t := range pm.plugins {
		tools = append(tools, t)
	}
	return tools
}

type JSONPlugin struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Command     string `json:"command"`
	Permission  int    `json:"permission"`
	TimeoutSec  int    `json:"timeout_sec"`
}

type pluginTool struct {
	name            string
	desc            string
	command         string
	permissionLevel int
	timeout         time.Duration
}

func (t *pluginTool) Name() string           { return t.name }
func (t *pluginTool) Description() string    { return t.desc }
func (t *pluginTool) PermissionLevel() int   { return t.permissionLevel }
func (t *pluginTool) Timeout() time.Duration { return t.timeout }

func (t *pluginTool) Execute(ctx context.Context, input map[string]interface{}) (*Result, error) {
	cmdStr := t.command
	if cmdStr == "" {
		return &Result{Success: false, Error: "no command defined"}, nil
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", cmdStr)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", cmdStr)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return &Result{
			Success: false,
			Data:    map[string]interface{}{"output": string(output)},
			Error:   err.Error(),
		}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"output":   string(output),
		"exitCode": 0,
	}}, nil
}
