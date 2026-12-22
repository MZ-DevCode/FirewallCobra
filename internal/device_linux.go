//go:build linux

package internal

import (
	"fmt"
	"os/exec"

	"github.com/songgao/water"
)

func SetupDevice() (*water.Interface, error) {
	cfg := water.Config{
		DeviceType: water.TUN,
	}

	ifce, err := water.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("creating TUN: %w", err)
	}

	name := ifce.Name()

	cmd := exec.Command("sudo", "ip", "addr", "add", "10.0.0.1/24", "dev", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("setting IP: %w (%s)", err, string(out))
	}

	cmd = exec.Command("sudo", "ip", "link", "set", "dev", name, "up")
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("bringing interface up: %w", err)
	}

	cmd = exec.Command("sudo", "ip", "route", "add", "8.8.8.8", "dev", name)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("adding route: %w", err)
	}

	return ifce, nil
}
