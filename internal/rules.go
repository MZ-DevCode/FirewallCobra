package internal

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Packet struct {
	SrcIP    uint32
	DstIP    uint32
	SrcPort  uint16
	DstPort  uint16
	Protocol string
}

type RulesConfig struct {
	DefaultAction string `yaml:"default_action"`
	Rules         []Rule
}

type Rule struct {
	Action   string `yaml:"action"`
	Protocol string `yaml:"protocol"`
	DstPort  uint16 `yaml:"dst_port"`
}

var cfg RulesConfig

func LoadRules() (RulesConfig, error) {
	data, err := os.ReadFile("rules.yaml")
	if err != nil {
		return RulesConfig{}, err
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return RulesConfig{}, err
	}
	return cfg, nil
}

func CheckRule(packet Packet, rules RulesConfig) (string, error) {
	for _, rule := range rules.Rules {
		if rule.Protocol != packet.Protocol {
			continue
		}
		if rule.DstPort != packet.DstPort {
			continue
		}
		if rule.Action != "DROP" && rule.Action != "ALLOW" {
			return "", fmt.Errorf("invalid rule action: %s", rule.Action)
		}

		return rule.Action, nil
	}
	if rules.DefaultAction != "" {
		return rules.DefaultAction, nil
	} else {
		return "DROP", nil
	}
}
