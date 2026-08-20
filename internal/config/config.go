package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Instructure InstructureConfig `yaml:"instructure"`
}

type InstructureConfig struct {
	URL         string `yaml:"url"`
	AccessToken string `yaml:"access_token"`
}

// DefaultPath is the canonical location a config file gets written to:
// os.UserConfigDir()/lazycanvas/config.yml (e.g. ~/.config/lazycanvas on
// Linux, ~/Library/Application Support on macOS, %AppData% on Windows) —
// the same per-OS convention already used for the cache file, and where a
// distributed binary should keep its config since it won't always run from
// a fixed working directory.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazycanvas", "config.yml"), nil
}

// ResolvePath finds where to load config from: ./config.yml in the current
// directory first (handy for development, and preserves anyone already
// relying on that), falling back to DefaultPath if there's no local one.
func ResolvePath() (string, error) {
	if _, err := os.Stat("config.yml"); err == nil {
		return "config.yml", nil
	}
	return DefaultPath()
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Instructure.URL == "" {
		return nil, fmt.Errorf("config: instructure.url is required")
	}
	if cfg.Instructure.AccessToken == "" {
		return nil, fmt.Errorf("config: instructure.access_token is required")
	}

	return &cfg, nil
}

// Save writes cfg as YAML, creating the parent directory if needed. 0600
// (owner read/write only), since this file holds an access token — the
// same reasoning as any other credential file.
func Save(cfg *Config, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	return os.WriteFile(path, data, 0o600)
}
