//go:build linux
// +build linux

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// isServiceRunning checks if the systemd service is running
func isServiceRunning(serviceName string) bool {
	cmd := exec.Command("systemctl", "is-active", serviceName)
	err := cmd.Run()
	return err == nil
}

// stopService stops the systemd service
func stopService(serviceName string) error {
	cmd := exec.Command("systemctl", "stop", serviceName)
	return cmd.Run()
}

//go:embed serverhealth.service
var unitTemplate string

var validUnitName = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$")

func renderUnit(path string) (string, error) {
	if !regexp.MustCompile("^/[a-zA-Z0-9_./+-]+$").MatchString(path) {
		return "", fmt.Errorf("unsupported service executable path %q", path)
	}
	return strings.Replace(unitTemplate, "/usr/local/bin/serverhealth", path, 1), nil
}

func installService(config *Config) error {
	if err := config.Validate(); err != nil {
		return err
	}
	if !validUnitName.MatchString(config.ServiceName) {
		return fmt.Errorf("invalid service name")
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	unit, err := renderUnit(path)
	if err != nil {
		return err
	}
	const dir = "/etc/serverhealth"
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// Earlier installers gave this directory to the service account.
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected directory at %s", dir)
	}
	if err := os.Chown(dir, 0, 0); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return err
	}
	if err := saveConfigAt(config, dir); err != nil {
		return err
	}
	name := config.ServiceName + ".service"
	if err := os.WriteFile("/etc/systemd/system/"+name, []byte(unit), 0644); err != nil {
		return err
	}
	if err := exec.Command("systemctl", "daemon-reload").Run(); err != nil {
		return err
	}
	return exec.Command("systemctl", "enable", name).Run()
}

// uninstallService removes the systemd service
func uninstallService(serviceName string) error {
	serviceFile := fmt.Sprintf("/etc/systemd/system/%s.service", serviceName)

	if !validUnitName.MatchString(serviceName) {
		return fmt.Errorf("invalid service name")
	}
	// Stop and disable service
	exec.Command("systemctl", "stop", serviceName).Run()
	exec.Command("systemctl", "disable", serviceName).Run()

	// Remove service file
	if err := os.Remove(serviceFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove service file: %v", err)
	}

	// Reload systemd
	cmd := exec.Command("systemctl", "daemon-reload")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reload systemd: %v", err)
	}

	fmt.Printf("✅ Service uninstalled successfully!\n")
	return nil
}
