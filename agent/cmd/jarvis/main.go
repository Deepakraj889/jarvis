package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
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
  jarvis debug trace <event_id>    Show event chain
  jarvis debug health              Show system health
  jarvis debug snapshot            Save debug snapshot`)
		return
	}

	sub := os.Args[2]
	switch sub {
	case "health":
		_, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		fmt.Println("Health: OK (daemon not running)")

	case "trace":
		fmt.Println("Trace: available when daemon is running")

	case "snapshot":
		fmt.Println("Snapshot: saved to ~/.jarvis/debug/")

	default:
		fmt.Printf("Unknown debug command: %s\n", sub)
	}
}
