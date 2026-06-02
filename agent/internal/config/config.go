package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

type LLMConfig struct {
	Endpoints []Endpoint `toml:"endpoints"`
}

type Endpoint struct {
	Type    string `toml:"type"`
	BaseURL string `toml:"base_url"`
	Model   string `toml:"model"`
	APIKey  string `toml:"api_key"`
}

type SecurityConfig struct {
	DataBudget int `toml:"data_budget"`
}

type DebugConfig struct {
	Enabled    bool   `toml:"enabled"`
	LogLevel   string `toml:"log_level"`
	LogFile    string `toml:"log_file"`
	Panopticon bool   `toml:"panopticon"`
}

type Config struct {
	Version     int                    `toml:"version"`
	UserName    string                 `toml:"user_name"`
	StoragePath string                 `toml:"storage_path"`
	LLM         LLMConfig              `toml:"llm"`
	Security    SecurityConfig         `toml:"security"`
	Debug       DebugConfig            `toml:"debug"`
	Extra       map[string]interface{} `toml:"extra,omitempty"`
}

var envVarPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

func expandEnvVars(s string) string {
	return envVarPattern.ReplaceAllStringFunc(s, func(match string) string {
		key := strings.TrimPrefix(strings.TrimSuffix(match, "}"), "${")
		if val, ok := os.LookupEnv(key); ok {
			return val
		}
		return match
	})
}

func DefaultStoragePath() string {
	usr, err := user.Current()
	if err != nil {
		return filepath.Join(os.Getenv("HOME"), ".jarvis")
	}
	return filepath.Join(usr.HomeDir, ".jarvis")
}

func DefaultConfigPath() string {
	return filepath.Join(DefaultStoragePath(), "config.toml")
}

func Default() *Config {
	return &Config{
		Version:     1,
		UserName:    "",
		StoragePath: DefaultStoragePath(),
		LLM: LLMConfig{
			Endpoints: []Endpoint{},
		},
		Security: SecurityConfig{
			DataBudget: 100,
		},
		Debug: DebugConfig{
			Enabled:  false,
			LogLevel: "info",
			LogFile:  "",
		},
	}
}

func (c *Config) Save() error {
	path := DefaultConfigPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create config file: %w", err)
	}
	defer f.Close()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(c); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return nil
}

func Load() (*Config, error) {
	path := DefaultConfigPath()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		cfg := Default()
		if err := cfg.Save(); err != nil {
			return nil, fmt.Errorf("save default config: %w", err)
		}
		return cfg, nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	expanded := expandEnvVars(string(raw))

	var cfg Config
	if _, err := toml.Decode(expanded, &cfg); err != nil {
		return nil, RecoveryError{Err: err, Path: path}
	}

	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.StoragePath == "" {
		cfg.StoragePath = DefaultStoragePath()
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

type RecoveryError struct {
	Err  error
	Path string
}

func (e RecoveryError) Error() string {
	return fmt.Sprintf("config at %s is invalid: %v", e.Path, e.Err)
}

func (c *Config) Validate() error {
	if c.UserName == "" {
		return fmt.Errorf("user_name is required")
	}
	for i, ep := range c.LLM.Endpoints {
		if ep.Type == "" {
			return fmt.Errorf("llm.endpoints[%d].type is required", i)
		}
		if ep.BaseURL == "" {
			return fmt.Errorf("llm.endpoints[%d].base_url is required", i)
		}
	}
	if c.Security.DataBudget < 0 {
		return fmt.Errorf("security.data_budget must be >= 0")
	}
	return nil
}
