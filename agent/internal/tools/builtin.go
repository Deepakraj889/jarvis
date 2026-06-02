package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

type Result struct {
	Success bool
	Data    map[string]interface{}
	Error   string
}

type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input map[string]interface{}) (*Result, error)
	PermissionLevel() int
	Timeout() time.Duration
}

func readFile(ctx context.Context, input map[string]interface{}) (*Result, error) {
	path, _ := input["path"].(string)
	if path == "" {
		return &Result{Success: false, Error: "path is required"}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"path":    path,
		"content": string(data),
		"size":    len(data),
	}}, nil
}

func writeFile(ctx context.Context, input map[string]interface{}) (*Result, error) {
	path, _ := input["path"].(string)
	content, _ := input["content"].(string)
	if path == "" {
		return &Result{Success: false, Error: "path is required"}, nil
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"path": path,
		"size": len(content),
	}}, nil
}

func listDir(ctx context.Context, input map[string]interface{}) (*Result, error) {
	path, _ := input["path"].(string)
	if path == "" {
		path = "."
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	var files []string
	for _, e := range entries {
		info, _ := e.Info()
		size := int64(0)
		if info != nil {
			size = info.Size()
		}
		entry := e.Name()
		if e.IsDir() {
			entry += "/"
		}
		files = append(files, fmt.Sprintf("%s (%d bytes)", entry, size))
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"path":    path,
		"entries": files,
		"count":   len(files),
	}}, nil
}

func systemInfo(ctx context.Context, input map[string]interface{}) (*Result, error) {
	hostname, _ := os.Hostname()

	return &Result{Success: true, Data: map[string]interface{}{
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
		"hostname":   hostname,
		"num_cpu":    runtime.NumCPU(),
		"go_version": runtime.Version(),
		"time":       time.Now().Format(time.RFC3339),
		"user":       os.Getenv("USER"),
		"home":       os.Getenv("HOME"),
	}}, nil
}

func commandExec(ctx context.Context, input map[string]interface{}) (*Result, error) {
	cmdStr, _ := input["command"].(string)
	if cmdStr == "" {
		return &Result{Success: false, Error: "command is required"}, nil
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

func webFetch(ctx context.Context, input map[string]interface{}) (*Result, error) {
	url, _ := input["url"].(string)
	if url == "" {
		return &Result{Success: false, Error: "url is required"}, nil
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	return &Result{Success: true, Data: map[string]interface{}{
		"url":          url,
		"status_code":  resp.StatusCode,
		"body":         string(body),
		"content_type": resp.Header.Get("Content-Type"),
	}}, nil
}

func notify(ctx context.Context, input map[string]interface{}) (*Result, error) {
	title, _ := input["title"].(string)
	message, _ := input["message"].(string)

	if runtime.GOOS == "windows" {
		exec.CommandContext(ctx, "msg", "*", title+": "+message).Run()
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"title":   title,
		"message": message,
	}}, nil
}

func memoryQuery(ctx context.Context, input map[string]interface{}) (*Result, error) {
	query, _ := input["query"].(string)
	limit := 10
	if l, ok := input["limit"].(float64); ok {
		limit = int(l)
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"query":   query,
		"limit":   limit,
		"results": []map[string]interface{}{},
	}}, nil
}

func fileDelete(ctx context.Context, input map[string]interface{}) (*Result, error) {
	path, _ := input["path"].(string)
	if path == "" {
		return &Result{Success: false, Error: "path is required"}, nil
	}

	if err := os.Remove(path); err != nil {
		return &Result{Success: false, Error: err.Error()}, nil
	}

	return &Result{Success: true, Data: map[string]interface{}{
		"path": path,
	}}, nil
}

var (
	pluginManagerInstance *PluginManager
	graphInstance         *ExecutionGraph
)

func init() {
	pluginManagerInstance = NewPluginManager()
	graphInstance = NewExecutionGraph()
}

func GetPluginManager() *PluginManager {
	return pluginManagerInstance
}

func GetExecutionGraph() *ExecutionGraph {
	return graphInstance
}

func getBuiltinTools() []Tool {
	return []Tool{
		&simpleTool{
			name:            "read_file",
			desc:            "Read file contents from a path",
			fn:              readFile,
			permissionLevel: 0,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "write_file",
			desc:            "Write content to a file (agent workspace only)",
			fn:              writeFile,
			permissionLevel: 0,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "list_dir",
			desc:            "List directory contents",
			fn:              listDir,
			permissionLevel: 0,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "web_fetch",
			desc:            "Fetch a URL and return its contents",
			fn:              webFetch,
			permissionLevel: 0,
			timeout:         30 * time.Second,
		},
		&simpleTool{
			name:            "system_info",
			desc:            "Get OS, hardware, and system information",
			fn:              systemInfo,
			permissionLevel: 0,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "notify",
			desc:            "Send an OS notification",
			fn:              notify,
			permissionLevel: 0,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "memory_query",
			desc:            "Query agent memory for past events",
			fn:              memoryQuery,
			permissionLevel: 0,
			timeout:         10 * time.Second,
		},
		&simpleTool{
			name:            "file_delete",
			desc:            "Delete a file (notifies user)",
			fn:              fileDelete,
			permissionLevel: 1,
			timeout:         5 * time.Second,
		},
		&simpleTool{
			name:            "command_execute",
			desc:            "Execute a shell command (blocks until user approves)",
			fn:              commandExec,
			permissionLevel: 2,
			timeout:         60 * time.Second,
		},
		NewEmailSendTool(EmailSendConfig{
			SMTPHost: os.Getenv("JARVIS_SMTP_HOST"),
			SMTPPort: func() int {
				if p, err := strconv.Atoi(os.Getenv("JARVIS_SMTP_PORT")); err == nil {
					return p
				}
				return 587
			}(),
			Username: os.Getenv("JARVIS_SMTP_USER"),
			Password: os.Getenv("JARVIS_SMTP_PASS"),
		}),
		NewEmailReplyTool(),
		NewEmailArchiveTool(),
		NewCalendarQueryTool(),
		NewAccountDeleteTool(),
		NewAccountModifyTool(),
		NewOSSettingModifyTool(),
		NewServiceInstallTool(),
	}
}
