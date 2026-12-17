package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const DirName = ".2ndbrain"

var GlobalDir = filepath.Join(os.Getenv("HOME"), DirName)

type Config struct {
	KnowledgeDir         string `yaml:"knowledge_dir"`
	EnrichModel          string `yaml:"enrich_model,omitempty"`
	EnrichBaseURL        string `yaml:"enrich_base_url,omitempty"`
	EnrichAPIKeyEnv      string `yaml:"enrich_api_key_env,omitempty"`
	EnrichTimeoutSeconds int    `yaml:"enrich_timeout_seconds,omitempty"`
}

// LoadFrom reads configuration from dir, returning nil config when absent.
func LoadFrom(dir string) (*Config, error) {
	return loadFrom(dir)
}

func Load() (*Config, error) {
	localDir := filepath.Join(".", DirName)
	cfg, err := loadFrom(localDir)
	if err != nil {
		return nil, err
	}
	if cfg != nil {
		return cfg, nil
	}

	return loadFrom(GlobalDir)
}

func loadFrom(dir string) (*Config, error) {
	path := filepath.Join(dir, "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	return &cfg, nil
}

func Save(dir string, cfg *Config) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(configPath, data, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}
