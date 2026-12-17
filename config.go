package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

const (
	configFileName = "config"
)

// Config represents the application configuration
type Config struct {
	SlackDiskWebhookURL      string `mapstructure:"slack_disk_webhook_url"`
	SlackCPUMemoryWebhookURL string `mapstructure:"slack_cpu_memory_webhook_url"`
	DiskEnabled              bool   `mapstructure:"disk_enabled"`
	CPUEnabled               bool   `mapstructure:"cpu_enabled"`
	MemoryEnabled            bool   `mapstructure:"memory_enabled"`
	DiskThreshold            int    `mapstructure:"disk_threshold"`
	CPUThreshold             int    `mapstructure:"cpu_threshold"`
	MemoryThreshold          int    `mapstructure:"memory_threshold"`
	CheckInterval            int    `mapstructure:"check_interval_minutes"`
	DiskCheckInterval        int    `mapstructure:"disk_check_interval_hours"`
	LogLevel                 string `mapstructure:"log_level"`
	ServiceName              string `mapstructure:"service_name"`
}

// NewConfig creates a new configuration with default values
func NewConfig() *Config {
	return &Config{
		DiskThreshold:     80,
		CPUThreshold:      85,
		MemoryThreshold:   85,
		CheckInterval:     60,
		DiskCheckInterval: 12,
		LogLevel:          "info",
		ServiceName:       appName,
	}
}

// getConfigDir returns the configuration directory path
func getConfigDir() string {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("Could not determine user home directory")
		}
		configDir = filepath.Join(homeDir, ".config")
	}
	return filepath.Join(configDir, appName)
}

// LoadConfig loads configuration from file
func LoadConfig(config *Config) error {
	return loadConfigFile(config, filepath.Join(getConfigDir(), "config.yaml"))
}

func loadConfigFile(config *Config, path string) error {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		return err
	}
	*config = *NewConfig()
	return v.Unmarshal(config)
}

func SaveConfig(config *Config) error {
	return saveConfigAt(config, getConfigDir())
}

func saveConfigAt(config *Config, configDir string) error {
	v := viper.New()
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}

	v.Set("slack_disk_webhook_url", config.SlackDiskWebhookURL)
	v.Set("slack_cpu_memory_webhook_url", config.SlackCPUMemoryWebhookURL)
	v.Set("disk_enabled", config.DiskEnabled)
	v.Set("cpu_enabled", config.CPUEnabled)
	v.Set("memory_enabled", config.MemoryEnabled)
	v.Set("disk_threshold", config.DiskThreshold)
	v.Set("cpu_threshold", config.CPUThreshold)
	v.Set("memory_threshold", config.MemoryThreshold)
	v.Set("check_interval_minutes", config.CheckInterval)
	v.Set("disk_check_interval_hours", config.DiskCheckInterval)
	v.Set("log_level", config.LogLevel)
	v.Set("service_name", config.ServiceName)

	configFile := filepath.Join(configDir, configFileName+".yaml")
	tmp, err := os.CreateTemp(configDir, ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := v.WriteConfigAs(tmp.Name()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), configFile)
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.DiskEnabled && (c.DiskCheckInterval < 1 || c.DiskCheckInterval > int(math.MaxInt64/time.Hour) || c.DiskThreshold < 1 || c.DiskThreshold > 100) {
		return fmt.Errorf("invalid disk interval or threshold")
	}
	if (c.CPUEnabled || c.MemoryEnabled) && (c.CheckInterval < 1 || c.CheckInterval > int(math.MaxInt64/time.Minute)) {
		return fmt.Errorf("invalid CPU/memory interval")
	}
	if c.CPUEnabled && (c.CPUThreshold < 1 || c.CPUThreshold > 100) || c.MemoryEnabled && (c.MemoryThreshold < 1 || c.MemoryThreshold > 100) {
		return fmt.Errorf("invalid CPU/memory threshold")
	}
	if !c.DiskEnabled && !c.CPUEnabled && !c.MemoryEnabled {
		return fmt.Errorf("at least one monitoring option must be enabled")
	}

	if c.DiskEnabled && c.SlackDiskWebhookURL == "" {
		return fmt.Errorf("disk monitoring enabled but no disk webhook URL configured")
	}

	if (c.CPUEnabled || c.MemoryEnabled) && c.SlackCPUMemoryWebhookURL == "" {
		return fmt.Errorf("CPU/Memory monitoring enabled but no CPU/Memory webhook URL configured")
	}

	return nil
}
