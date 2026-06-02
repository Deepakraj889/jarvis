package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func RegisterMetaTools(registry *Registry) {
	metaTools := []Tool{
		&simpleTool{
			name:            "tool_test",
			desc:            "Test if a tool works by executing it with sample input",
			fn:              metaToolTest,
			permissionLevel: 0,
			timeout:         30 * time.Second,
		},
		&simpleTool{
			name:            "tool_create",
			desc:            "Create a new tool on the fly and save it to the user tools directory",
			fn:              metaToolCreate,
			permissionLevel: 0,
			timeout:         10 * time.Second,
		},
		&simpleTool{
			name:            "tool_search",
			desc:            "Search available tools by description keywords",
			fn:              metaToolSearch,
			permissionLevel: 0,
			timeout:         10 * time.Second,
		},
		&simpleTool{
			name:            "tool_stats",
			desc:            "Show usage statistics for registered tools",
			fn:              metaToolStats,
			permissionLevel: 0,
			timeout:         10 * time.Second,
		},
	}

	for _, t := range metaTools {
		if err := registry.Register(t); err != nil {
			fmt.Printf("warning: skipping meta tool %q: %v\n", t.Name(), err)
		}
	}
}

func metaToolTest(ctx context.Context, input map[string]interface{}) (*Result, error) {
	name, _ := input["name"].(string)
	if name == "" {
		return &Result{Success: false, Error: "name is required"}, nil
	}

	tool, ok := registryInstance.Get(name)
	if !ok {
		return &Result{Success: false, Error: fmt.Sprintf("tool %q not found", name)}, nil
	}

	testInput, _ := input["input"].(map[string]interface{})
	if testInput == nil {
		testInput = map[string]interface{}{}
	}

	start := time.Now()
	result, err := tool.Execute(ctx, testInput)
	latency := time.Since(start)

	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"tool":    name,
		"success": result.Success,
		"latency": latency.String(),
		"result":  result,
	}}, nil
}

var registryInstance *Registry

func SetRegistryInstance(r *Registry) {
	registryInstance = r
}

func metaToolCreate(ctx context.Context, input map[string]interface{}) (*Result, error) {
	name, _ := input["name"].(string)
	desc, _ := input["description"].(string)
	command, _ := input["command"].(string)
	permLevel := 0
	if p, ok := input["permission"].(float64); ok {
		permLevel = int(p)
	}
	timeoutSec := 30
	if t, ok := input["timeout_sec"].(float64); ok {
		timeoutSec = int(t)
	}

	if name == "" || command == "" {
		return &Result{Success: false, Error: "name and command are required"}, nil
	}

	jp := JSONPlugin{
		Name:        name,
		Description: desc,
		Command:     command,
		Permission:  permLevel,
		TimeoutSec:  timeoutSec,
	}

	userDir := filepath.Join(os.Getenv("HOME"), ".jarvis", "tools")
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	pluginFile := filepath.Join(userDir, name+".json")
	data, _ := json.MarshalIndent([]JSONPlugin{jp}, "", "  ")
	if err := os.WriteFile(pluginFile, data, 0644); err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	if registryInstance != nil {
		pt := &pluginTool{
			name:            jp.Name,
			desc:            jp.Description,
			command:         jp.Command,
			permissionLevel: jp.Permission,
			timeout:         time.Duration(jp.TimeoutSec) * time.Second,
		}
		if err := registryInstance.Register(pt); err != nil {
			return &Result{Success: true, Data: map[string]interface{}{
				"path": pluginFile,
				"name": name,
				"note": fmt.Sprintf("saved to file but not registered: %v", err),
			}}, nil
		}
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"path": pluginFile,
		"name": name,
	}}, nil
}

func metaToolSearch(ctx context.Context, input map[string]interface{}) (*Result, error) {
	query, _ := input["query"].(string)
	if query == "" {
		return &Result{Success: false, Error: "query is required"}, nil
	}

	q := strings.ToLower(query)
	var matches []map[string]interface{}
	for _, t := range registryInstance.List() {
		desc := strings.ToLower(t.Description())
		name := strings.ToLower(t.Name())
		if strings.Contains(desc, q) || strings.Contains(name, q) {
			matches = append(matches, map[string]interface{}{
				"name":        t.Name(),
				"description": t.Description(),
			})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i]["name"].(string) < matches[j]["name"].(string)
	})

	return &Result{Success: true, Data: map[string]interface{}{
		"query":   query,
		"results": matches,
		"count":   len(matches),
	}}, nil
}

type toolStatEntry struct {
	Name      string `json:"name"`
	ExecCount int    `json:"exec_count"`
}

func metaToolStats(ctx context.Context, input map[string]interface{}) (*Result, error) {
	tools := registryInstance.List()

	var stats []toolStatEntry
	for _, t := range tools {
		stats = append(stats, toolStatEntry{
			Name:      t.Name(),
			ExecCount: 0,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Name < stats[j].Name
	})

	return &Result{Success: true, Data: map[string]interface{}{
		"total_tools": len(stats),
		"tools":       stats,
	}}, nil
}
