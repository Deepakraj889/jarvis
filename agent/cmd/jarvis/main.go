package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Deepakraj889/jarvis/agent/internal/config"
	"github.com/Deepakraj889/jarvis/agent/internal/daemon"
	"github.com/Deepakraj889/jarvis/agent/internal/security"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "start":
		cmdStart()
	case "stop":
		cmdStop()
	case "status":
		cmdStatus()
	case "config":
		cmdConfig()
	case "setup":
		cmdSetup()
	case "debug":
		cmdDebug()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Jarvis — Autonomous AI Agent

Usage:
  jarvis start         Start the daemon
  jarvis stop          Stop the daemon
  jarvis status        Show daemon health and state
  jarvis config        Print or validate configuration
  jarvis setup         First-run setup wizard
  jarvis debug         Debug commands (trace, health, drift)
  jarvis help          Show this help message`)
}

func cmdStart() {
	cfg, err := config.Load()
	if err != nil {
		if _, ok := err.(config.RecoveryError); ok {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Println("Run 'jarvis setup' to reconfigure.")
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	d := daemon.New(cfg)
	if err := d.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
		os.Exit(1)
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)
	<-sc

	if err := d.Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping daemon: %v\n", err)
		os.Exit(1)
	}
}

func cmdStop() {
	pidData, err := os.ReadFile(config.DefaultStoragePath() + "/jarvis.pid")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Daemon not running (no PID file)\n")
		os.Exit(1)
	}

	var pid int
	fmt.Sscanf(string(pidData), "%d", &pid)

	proc, err := os.FindProcess(pid)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not find process %d: %v\n", pid, err)
		os.Remove(config.DefaultStoragePath() + "/jarvis.pid")
		os.Exit(1)
	}

	if err := proc.Signal(os.Interrupt); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping daemon: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Daemon stopped")
}

func cmdStatus() {
	pidData, err := os.ReadFile(config.DefaultStoragePath() + "/jarvis.pid")
	if err != nil {
		fmt.Println("Daemon: stopped")
		return
	}

	var pid int
	fmt.Sscanf(string(pidData), "%d", &pid)

	proc, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Daemon: stopped (stale PID file)")
		os.Remove(config.DefaultStoragePath() + "/jarvis.pid")
		return
	}

	if err := proc.Signal(syscall.Signal(0)); err != nil {
		fmt.Println("Daemon: stopped (process not found)")
		os.Remove(config.DefaultStoragePath() + "/jarvis.pid")
		return
	}

	fmt.Printf("Daemon: running (PID %d)\n", pid)
}

func cmdConfig() {
	if len(os.Args) >= 3 && os.Args[2] == "validate" {
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Config invalid: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Config: valid")
		fmt.Printf("  User: %s\n", cfg.UserName)
		fmt.Printf("  Endpoints: %d configured\n", len(cfg.LLM.Endpoints))
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("version = %d\n", cfg.Version)
	fmt.Printf("user_name = %q\n", cfg.UserName)
	fmt.Printf("storage_path = %q\n", cfg.StoragePath)
	fmt.Println()
	fmt.Println("[llm]")
	for i, ep := range cfg.LLM.Endpoints {
		fmt.Printf("  [[llm.endpoints]]  # %d\n", i)
		fmt.Printf("  type = %q\n", ep.Type)
		fmt.Printf("  base_url = %q\n", ep.BaseURL)
		fmt.Printf("  model = %q\n", ep.Model)
		keyDisplay := "***"
		if ep.APIKey == "" {
			keyDisplay = ""
		}
		fmt.Printf("  api_key = %q\n", keyDisplay)
	}
	fmt.Println()
	fmt.Println("[security]")
	fmt.Printf("  data_budget = %d\n", cfg.Security.DataBudget)
	fmt.Println()
	fmt.Println("[debug]")
	fmt.Printf("  enabled = %v\n", cfg.Debug.Enabled)
	fmt.Printf("  log_level = %q\n", cfg.Debug.LogLevel)
}

func cmdSetup() {
	fmt.Println("Jarvis Setup Wizard")
	fmt.Println(strings.Repeat("-", 40))

	cfg := config.Default()

	fmt.Print("What should I call you? ")
	var name string
	fmt.Scanln(&name)
	if name != "" {
		cfg.UserName = name
	} else {
		cfg.UserName = "User"
	}

	fmt.Print("OpenAI-compatible endpoint URL (e.g., https://api.openai.com/v1): ")
	var baseURL string
	fmt.Scanln(&baseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	fmt.Print("Model name (e.g., gpt-4o): ")
	var model string
	fmt.Scanln(&model)
	if model == "" {
		model = "gpt-4o"
	}

	fmt.Print("API key (stored in OS keystore, never in config): ")
	var apiKey string
	fmt.Scanln(&apiKey)

	ks := security.NewKeystore()
	endpointID := "default"
	if apiKey != "" {
		if err := ks.Store("llm_api_key_"+endpointID, apiKey); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not store API key in keystore: %v\n", err)
		}
	}

	cfg.LLM.Endpoints = append(cfg.LLM.Endpoints, config.Endpoint{
		Type:    "openai",
		BaseURL: baseURL,
		Model:   model,
		APIKey:  "${JARVIS_LLM_KEY_" + endpointID + "}",
	})

	if err := cfg.Save(); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\nSetup complete! Run 'jarvis start' to launch.")
}

func cmdDebug() {
	if len(os.Args) < 3 {
		fmt.Println(`Debug commands:
  jarvis debug health              Show system health
  jarvis debug trace               Show recent events
  jarvis debug snapshot            Save debug snapshot
  jarvis debug drift               Show drift data`)
		return
	}

	sub := os.Args[2]
	switch sub {
	case "health":
		resp, err := http.Get("http://localhost:9735/health")
		if err != nil {
			fmt.Println("Health: daemon not running (could not connect to :9735)")
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var data map[string]interface{}
		json.Unmarshal(body, &data)
		fmt.Println("Health Report:")
		fmt.Printf("  State:         %v\n", data["state"])
		fmt.Printf("  Cells Healthy: %v/%v\n", data["cells_healthy"], data["cells_total"])
		fmt.Printf("  Goroutines:    %v\n", data["goroutines"])
		fmt.Printf("  Memory:        %v MB\n", data["memory_mb"])
		fmt.Printf("  Degraded:      %v\n", data["degraded"])

	case "trace":
		path := filepath.Join(config.DefaultStoragePath(), "panopticon", "events.jsonl")
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("Trace: no events found (%v)\n", err)
			return
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		start := 0
		if len(lines) > 20 {
			start = len(lines) - 20
		}
		fmt.Printf("Trace: showing last %d of %d events\n", len(lines)-start, len(lines))
		for i, line := range lines[start:] {
			var entry map[string]interface{}
			json.Unmarshal([]byte(line), &entry)
			fmt.Printf("  [%d] %v\n", start+i+1, entry)
		}

	case "snapshot":
		snapDir := filepath.Join(config.DefaultStoragePath(), "debug")
		os.MkdirAll(snapDir, 0700)
		ts := time.Now().Unix()
		snapPath := filepath.Join(snapDir, fmt.Sprintf("snapshot-%d.json", ts))

		snap := map[string]interface{}{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"version":   1,
		}

		resp, err := http.Get("http://localhost:9735/health")
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			var healthData map[string]interface{}
			json.Unmarshal(body, &healthData)
			snap["daemon"] = healthData
			resp.Body.Close()
		}

		eventsPath := filepath.Join(config.DefaultStoragePath(), "panopticon", "events.jsonl")
		if eventsData, err := os.ReadFile(eventsPath); err == nil {
			events := strings.Split(strings.TrimSpace(string(eventsData)), "\n")
			if len(events) > 0 && events[0] != "" {
				snap["panopticon_events"] = events
			}
		}

		driftPath := filepath.Join(config.DefaultStoragePath(), "panopticon", "drift.jsonl")
		if driftData, err := os.ReadFile(driftPath); err == nil {
			drift := strings.Split(strings.TrimSpace(string(driftData)), "\n")
			if len(drift) > 0 && drift[0] != "" {
				snap["panopticon_drift"] = drift
			}
		}

		data, _ := json.MarshalIndent(snap, "", "  ")
		os.WriteFile(snapPath, data, 0600)
		fmt.Printf("Snapshot: saved to %s\n", snapPath)

	case "drift":
		path := filepath.Join(config.DefaultStoragePath(), "panopticon", "drift.jsonl")
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("Drift: no drift data found (%v)\n", err)
			return
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		start := 0
		if len(lines) > 20 {
			start = len(lines) - 20
		}
		fmt.Printf("Drift: showing last %d of %d entries\n", len(lines)-start, len(lines))
		for i, line := range lines[start:] {
			var entry map[string]interface{}
			json.Unmarshal([]byte(line), &entry)
			fmt.Printf("  [%d] %v\n", start+i+1, entry)
		}

	default:
		fmt.Printf("Unknown debug command: %s\n", sub)
	}
}
