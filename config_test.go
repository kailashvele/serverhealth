package main

import (
	"testing"

	"github.com/spf13/viper"
)

func TestConfigRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	viper.Reset()
	t.Cleanup(viper.Reset)

	want := NewConfig()
	want.CPUEnabled = true
	want.SlackCPUMemoryWebhookURL = "https://example.invalid/alerts"
	want.CPUThreshold = 91
	want.CheckInterval = 7
	if err := SaveConfig(want); err != nil {
		t.Fatal(err)
	}

	// Discard in-memory overrides so the test reads the saved YAML.
	viper.Reset()
	var got Config
	if err := LoadConfig(&got); err != nil {
		t.Fatal(err)
	}
	if got != *want {
		t.Fatalf("loaded %+v, want %+v", got, *want)
	}
}
