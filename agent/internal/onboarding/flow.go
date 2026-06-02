package onboarding

import (
	"os"
	"os/user"
	"strings"

	"github.com/Deepakraj889/jarvis/agent/internal/config"
	"github.com/Deepakraj889/jarvis/agent/internal/security"
)

type Flow struct {
	cfg       *config.Config
	keystore  security.Keystore
	completed bool
}

func NewFlow() *Flow {
	return &Flow{
		keystore: security.NewKeystore(),
	}
}

type SetupResult struct {
	HasAPIKey   bool     `json:"has_api_key"`
	HasConfig   bool     `json:"has_config"`
	UserName    string   `json:"user_name"`
	Endpoints   int      `json:"endpoints"`
	Mode        string   `json:"mode"`
	Suggestions []string `json:"suggestions"`
}

func (f *Flow) AutoDiscover() SetupResult {
	result := SetupResult{}

	cfg, err := config.Load()
	if err != nil {
		result.Mode = "new"
		f.cfg = config.Default()
		return result
	}

	f.cfg = cfg
	result.HasConfig = true
	result.UserName = cfg.UserName
	result.Endpoints = len(cfg.LLM.Endpoints)

	if cfg.UserName != "" && len(cfg.LLM.Endpoints) > 0 {
		result.Mode = "ready"

		for _, ep := range cfg.LLM.Endpoints {
			key, err := f.keystore.Get("llm_api_key_" + extractEndpointID(ep.BaseURL))
			if err == nil && key != "" {
				result.HasAPIKey = true
				break
			}
		}

		if !result.HasAPIKey {
			result.Suggestions = append(result.Suggestions, "API key not found in keystore, run `jarvis setup`")
		}
	} else {
		result.Mode = "incomplete"
		result.Suggestions = append(result.Suggestions, "Complete setup with `jarvis setup`")
	}

	if cfg.StoragePath == "" {
		result.Suggestions = append(result.Suggestions, "Storage path not configured")
	}

	return result
}

func (f *Flow) ExpressSetup(userName, apiKey, endpointURL, model string) error {
	cfg := config.Default()
	cfg.UserName = userName

	usr, _ := user.Current()
	if usr != nil && userName == "" {
		cfg.UserName = usr.Username
	}

	if cfg.UserName == "" {
		cfg.UserName = "User"
	}

	if apiKey != "" {
		endpointID := "default"
		f.keystore.Store("llm_api_key_"+endpointID, apiKey)
	}

	if endpointURL == "" {
		endpointURL = "https://api.openai.com/v1"
	}

	if model == "" {
		model = "gpt-4o"
	}

	cfg.LLM.Endpoints = []config.Endpoint{
		{
			Type:    "openai",
			BaseURL: endpointURL,
			Model:   model,
			APIKey:  "${JARVIS_LLM_KEY_default}",
		},
	}

	return cfg.Save()
}

func (f *Flow) DemoMode() *config.Config {
	cfg := config.Default()
	cfg.UserName = "Demo User"

	usr, _ := user.Current()
	if usr != nil {
		cfg.UserName = usr.Username
	}

	cfg.LLM.Endpoints = []config.Endpoint{
		{
			Type:    "openai",
			BaseURL: "https://api.openai.com/v1",
			Model:   "demo",
		},
	}

	cfg.Save()
	return cfg
}

func (f *Flow) IsExpressCompatible() bool {
	_, hasAPIKey := os.LookupEnv("OPENAI_API_KEY")
	_, hasEndpoint := os.LookupEnv("JARVIS_ENDPOINT")
	return hasAPIKey || hasEndpoint
}

func (f *Flow) Config() *config.Config {
	return f.cfg
}

func (f *Flow) MarkComplete() {
	f.completed = true
}

func extractEndpointID(url string) string {
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		return strings.ReplaceAll(parts[0], ".", "_")
	}
	return "default"
}

func Welcome() string {
	return `╔══════════════════════════════════════╗
║           JARVIS v0.1.0               ║
║   Autonomous AI Agent                 ║
╚══════════════════════════════════════╝

Welcome! I'm Jarvis, your autonomous AI agent.

To get started quickly, run:
  jarvis setup

Or if you already have a configuration:
  jarvis start`
}
