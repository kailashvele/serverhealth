package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	want := NewConfig()
	want.CPUEnabled = true
	want.SlackCPUMemoryWebhookURL = "https://example.invalid/alerts"
	want.CPUThreshold = 91
	want.CheckInterval = 7
	if err := SaveConfig(want); err != nil {
		t.Fatal(err)
	}

	var got Config
	if err := LoadConfig(&got); err != nil {
		t.Fatal(err)
	}
	if got != *want {
		t.Fatalf("loaded %+v, want %+v", got, *want)
	}
}

func TestServiceConfig(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(file, []byte("cpu_enabled: true\nslack_cpu_memory_webhook_url: https://example.invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var c Config
	if err := loadConfigFile(&c, file); err != nil {
		t.Fatal(err)
	}
	if c.CPUThreshold != 85 || c.CheckInterval != 60 || c.ServiceName != appName || c.Validate() != nil {
		t.Fatal("defaults missing", c)
	}
	c.CheckInterval = 0
	if c.Validate() == nil {
		t.Fatal("zero interval accepted")
	}
	c.CheckInterval = 1
	c.CPUThreshold = 101
	if c.Validate() == nil {
		t.Fatal("invalid threshold accepted")
	}
}
