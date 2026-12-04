package internal

type Packet struct {
	SrcIP    uint32
	DstIP    uint32
	SrcPort  uint16
	DstPort  uint16
	Protocol string
}

type Rule struct {
	Action   string `yaml:"action"`
	Protocol string `yaml:"protocol"`
	DstPort  uint16 `yaml:"dst_port"`
}

func CheckRule(packet Packet, rules []Rule) string {
	for _, rule := range rules {
		if rule.Protocol != packet.Protocol {
			continue
		}
		if rule.DstPort != packet.DstPort {
			continue
		}

		return "ALLOW"
	}

}
