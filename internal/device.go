package internal

import (
	"fmt"
	"log"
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
		log.Fatal(err)
	}

	name := ifce.Name()

	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("sudo", "ip", "addr", "add", "10.0.0.1/24", "dev", name)
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}

		cmd = exec.Command("sudo", "ip", "link", "set", "dev", name, "up")
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}

		cmd = exec.Command("sudo", "ip", "route", "add", "8.8.8.8", "dev", name)
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}

	case "windows":
		iface, err := net.InterfaceByName(name)
		if err != nil {
			log.Fatalf("interface %s not found: %v", name, err)
		}

		cmd := exec.Command("netsh", "interface", "ip", "set", "address", fmt.Sprintf("name=%s", name), "source=static", "addr=10.0.0.1", "mask=255.255.255.0")
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}

		exec.Command("route", "delete", "8.8.8.8").Run()
		cmd = exec.Command("route", "add", "8.8.8.8", "mask", "255.255.255.255", "10.0.0.2", "IF", strconv.Itoa(iface.Index), "METRIC", "1")
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("route error: %v (%s)", err, string(out))
		}

	default:
		log.Fatalf("unsupported OS: %s", runtime.GOOS)
	}

	return ifce, nil
}
