package internal

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/songgao/water"
)

func SetupDevice() (*water.Interface, error) {
	cfg := water.Config{
		DeviceType: water.TUN,
	}

	if runtime.GOOS == "windows" {
		cfg.PlatformSpecificParams = water.PlatformSpecificParams{
			ComponentID: "tap0901",
			Network:     "10.0.0.1/24",
		}
	}

	ifce, err := water.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("creating TUN: %w", err)
	}

	name := ifce.Name()

	switch runtime.GOOS {
	case "linux":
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

	case "windows":
		iface, err := net.InterfaceByName(name)
		if err != nil {
			return nil, fmt.Errorf("interface %s not found: %w", name, err)
		}

		cmd := exec.Command("netsh", "interface", "ip", "set", "address", fmt.Sprintf("name=%s", name), "source=static", "addr=10.0.0.1", "mask=255.255.255.0")
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("setting IP: %w", err)
		}

		exec.Command("route", "delete", "8.8.8.8").Run()
		cmd = exec.Command("route", "add", "8.8.8.8", "mask", "255.255.255.255", "10.0.0.2", "IF", strconv.Itoa(iface.Index), "METRIC", "1")
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("route error: %w (%s)", err, string(out))
		}

	default:
		return nil, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	return ifce, nil
}
