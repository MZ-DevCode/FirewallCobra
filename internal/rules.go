package internal

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"strings"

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
	CIDR     string `yaml:"cidr"`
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

	cfg.DefaultAction = strings.TrimSpace(strings.ToUpper(cfg.DefaultAction))
	for i := range cfg.Rules {
		r := &cfg.Rules[i]
		r.Action = strings.TrimSpace(strings.ToUpper(r.Action))
		r.Protocol = strings.TrimSpace(strings.ToUpper(r.Protocol))
	}

	return cfg, nil
}

func CheckRule(packet Packet, rules RulesConfig) (string, error) {
	for _, rule := range rules.Rules {
		if rule.Protocol != packet.Protocol {
			continue
		}
		if rule.DstPort != 0 {
			continue
		}
		if rule.DstPort != packet.DstPort {
			continue
		}
		if rule.Action != "DROP" && rule.Action != "ALLOW" {
			return "", fmt.Errorf("invalid rule action: %s", rule.Action)
		}
		ip_rule := make(net.IP, 4)
		_, network, err := net.ParseCIDR(rule.CIDR)
		if err != nil {
			return "", fmt.Errorf("invalid CIDR %q: %w", rule.CIDR, err)
		}
		binary.BigEndian.PutUint32(ip_rule, packet.DstIP)
		if network.Contains(ip_rule) == false {
			continue
		}
		return rule.Action, nil
	}
	if rules.DefaultAction != "" {
		return rules.DefaultAction, nil
	} else {
		return "DROP", nil
	}
}
