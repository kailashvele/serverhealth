package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLinuxSamplingWithoutCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	cpu, err := GetCPUUsage(t.Context())
	if err != nil || cpu < 0 || cpu > 100 {
		t.Fatal(cpu, err)
	}
	mem, err := GetMemoryUsage()
	if err != nil || mem < 0 || mem > 100 {
		t.Fatal(mem, err)
	}
	disk, err := GetDiskUsage()
	if err != nil || disk < 0 || disk > 100 {
		t.Fatal(disk, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GetCPUUsage(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestSystemdUnit(t *testing.T) {
	unit, err := renderUnit("/opt/bin/serverhealth")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"DynamicUser=yes", "LoadCredential=config.yaml:/etc/serverhealth/config.yaml", "ExecStart=/opt/bin/serverhealth daemon --systemd", "StandardOutput=journal", "StandardError=journal"} {
		if !strings.Contains(unit, line) {
			t.Error("missing", line)
		}
	}
	if _, err := renderUnit("/bin/foo\nBad=1"); err == nil {
		t.Error("unsafe path accepted")
	}
}

// Exercise the service entry point without a running systemd manager.
func TestSystemdDaemon(t *testing.T) {
	if os.Getenv("SERVERHEALTH_TEST_DAEMON") == "1" {
		cmd := NewDaemonCmd()
		cmd.SetArgs([]string{"--systemd"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}
	dir := t.TempDir()
	cfg := NewConfig()
	cfg.CPUEnabled = true
	cfg.CPUThreshold = 100
	cfg.SlackCPUMemoryWebhookURL = "http://127.0.0.1:1/test"
	if err := saveConfigAt(cfg, dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "config.yaml"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSystemdDaemon$")
	cmd.Env = append(os.Environ(), "SERVERHEALTH_TEST_DAEMON=1", "CREDENTIALS_DIRECTORY="+dir, "HOME="+dir, "XDG_CONFIG_HOME="+dir)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	n, err := stdout.Read(buf)
	if err != nil || !strings.Contains(string(buf[:n]), "Monitoring server:") {
		cancel()
		cmd.Wait()
		t.Fatalf("startup %v %s %s", err, buf[:n], stderr.String())
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".local")); !os.IsNotExist(err) {
		t.Fatal("unexpected daemon files")
	}
}
