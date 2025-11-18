package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"k8s.io/client-go/util/homedir"
)

// Config represents the application configuration
type Config struct {
	DefaultNamespace string            `yaml:"defaultNamespace"`
	RefreshRate      int               `yaml:"refreshRate"`
	LogLines         int               `yaml:"logLines"`
	Aliases          map[string]string `yaml:"aliases"`
	Profiles         map[string]Profile `yaml:"profiles"`
}

// Profile represents a configuration profile
type Profile struct {
	Namespace   string `yaml:"namespace"`
	Context     string `yaml:"context"`
	RefreshRate int    `yaml:"refreshRate"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		DefaultNamespace: "default",
		RefreshRate:      5,
		LogLines:         100,
		Aliases:          make(map[string]string),
		Profiles:         make(map[string]Profile),
	}
}

// LoadConfig loads configuration from .k8smrc file
func LoadConfig() (*Config, error) {
	configPath := getConfigPath()

	// If config doesn't exist, return default
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

// SaveConfig saves configuration to .k8smrc file
func SaveConfig(cfg *Config) error {
	configPath := getConfigPath()

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// getConfigPath returns the path to the config file
func getConfigPath() string {
	if home := homedir.HomeDir(); home != "" {
		return filepath.Join(home, ".k8smrc")
	}
	return ".k8smrc"
}

// InitConfig creates a default config file if it doesn't exist
func InitConfig() error {
	configPath := getConfigPath()

	if _, err := os.Stat(configPath); err == nil {
		return fmt.Errorf("config file already exists at %s", configPath)
	}

	cfg := DefaultConfig()

	// Add some example profiles
	cfg.Profiles["dev"] = Profile{
		Namespace:   "development",
		Context:     "dev-cluster",
		RefreshRate: 3,
	}
	cfg.Profiles["prod"] = Profile{
		Namespace:   "production",
		Context:     "prod-cluster",
		RefreshRate: 10,
	}

	return SaveConfig(cfg)
}
