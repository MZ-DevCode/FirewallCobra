package internal

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type RawRule struct {
	Name     string `yaml:"name"`
	Action   string `yaml:"action"`
	Protocol string `yaml:"protocol"`
	SrcIP    string `yaml:"src_ip"`
	DstIP    string `yaml:"dst_ip"`
	SrcPort  int    `yaml:"src_port"`
	DstPort  int    `yaml:"dst_port"`
}

type RawConfig struct {
	DefaultAction string    `yaml:"default_action"`
	Rules         []RawRule `yaml:"rules"`
}

func ParseYaml(path string) (RawConfig, error) {
	var config RawConfig

	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("read yaml file: %w", err)
	}

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return config, fmt.Errorf("Error unmarshal yaml file: %w", err)
	}
	return config, nil
}

func CheckDefaultAction(action string) (string, error) {
	action = strings.ToUpper(strings.TrimSpace(action))
	switch action {
	case "ALLOW":
		return action, nil
	case "DROP":
		return action, nil
	default:
		return "", fmt.Errorf("invalid action: %q", action)
	}
}
