package main

import (
	"encoding/binary"
	"firewallcobra/internal"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	ifce, err := internal.SetupDevice()
	if err != nil {
		log.Fatalf("Error setup TUN: %v", err)
	}

	var file *os.File

	file, err = os.OpenFile("firewall.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Error opening firewall.log: %v\n", err)
	}

	defer file.Close()

	blacklist, err := internal.ReadBlacklist("blacklist.txt")
	if err != nil {
		log.Print("Error opening blacklist")
	}
	log.Print("Loaded blacklist succesfully")

	rulesConf, err := internal.LoadRules()
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	log.Printf("TUN interface %s is running", ifce.Name())

	packet := make([]byte, 1500)

	tracker := internal.NewConntrack(2 * time.Minute)

	var packetNum int = 0

	var flagsStr string

	for {
		flagsStr = ""
		packetNum++
		n, err := ifce.Read(packet)
		if err != nil {
			log.Printf("Error reading from TUN: %v", err)
			continue
		}

		if n < 20 {
			continue
		}

		version := packet[0] >> 4
		if version != 4 {
			continue
		}

		ihl := int(packet[0]&0x0F) * 4 // Internet Header Lengt - lenght ipv4 header
		if ihl > n || ihl < 20 {
			continue
		}
		ttl := packet[8]
		protocolCode := packet[9]

		srcIP := packet[12:16]
		dstIP := packet[16:20]

		transportLayer := packet[ihl:n]

		var protocol string = "OTHER"
		var srcPort uint16 = 0
		var dstPort uint16 = 0

		switch protocolCode {
		case 1:
			protocol = "ICMP"
		case 6: // TCP layer
			if len(transportLayer) < 20 {
				continue
			}
			protocol = "TCP"
			srcPort = binary.BigEndian.Uint16(transportLayer[0:2])
			dstPort = binary.BigEndian.Uint16(transportLayer[2:4])

			tcpFlags := transportLayer[13]

			var activeFlags []string

			if (tcpFlags & 0x02) != 0 {
				activeFlags = append(activeFlags, "SYN")
			}
			if (tcpFlags & 0x10) != 0 {
				activeFlags = append(activeFlags, "ACK")
			}
			if (tcpFlags & 0x01) != 0 {
				activeFlags = append(activeFlags, "FIN")
			}
			if (tcpFlags & 0x04) != 0 {
				activeFlags = append(activeFlags, "RST")
			}
			if (tcpFlags & 0x08) != 0 {
				activeFlags = append(activeFlags, "PSH")
			}
			if (tcpFlags & 0x20) != 0 {
				activeFlags = append(activeFlags, "URG")
			}
			if len(activeFlags) > 1 {
				flagsStr = strings.Join(activeFlags, "+")
			} else if len(activeFlags) == 0 {
				flagsStr = "NONE"
			} else {
				flagsStr = activeFlags[0]
			}

		case 17: //UDP layer
			if len(transportLayer) < 8 {
				continue
			}

			protocol = "UDP"
			srcPort = binary.BigEndian.Uint16(transportLayer[0:2])
			dstPort = binary.BigEndian.Uint16(transportLayer[2:4])

		}

		srcIPInt := binary.BigEndian.Uint32(srcIP)
		dstIPInt := binary.BigEndian.Uint32(dstIP)

		if blacklist[dstIPInt] {
			dstIPNet := net.IPv4(dstIP[0], dstIP[1], dstIP[2], dstIP[3])
			fmt.Printf("[IP] blocked destination: %s\n", dstIPNet)
			continue
		}

		pkt := internal.Packet{
			SrcIP:    srcIPInt,
			DstIP:    dstIPInt,
			SrcPort:  srcPort,
			DstPort:  dstPort,
			Protocol: protocol,
		}

		decision, err := internal.CheckRule(pkt, rulesConf)
		if err != nil {
			log.Printf("Rule error: %v", err)
			continue
		}
		tracker.Cleanup()

		if decision == "DROP" {
			fmt.Printf("[RULE] dropped %s %s:%d -> %s:%d\n",
				protocol,
				net.IPv4(srcIP[0], srcIP[1], srcIP[2], srcIP[3]),
				srcPort,
				net.IPv4(dstIP[0], dstIP[1], dstIP[2], dstIP[3]),
				dstPort,
			)
			continue
		}
		info, isNew := tracker.Observe(
			srcIPInt,
			dstIPInt,
			srcPort,
			dstPort,
			protocolCode,
		)

		line := fmt.Sprintf(
			"#%d | [%s] src: %s:%d -> dst: %s:%d | flags: %s | ttl: %d | ihl: %d | len: %d | packets=%d | time: %s | isNew=%t\n\n",
			packetNum,
			protocol,
			net.IPv4(srcIP[0], srcIP[1], srcIP[2], srcIP[3]),
			srcPort,
			net.IPv4(dstIP[0], dstIP[1], dstIP[2], dstIP[3]),
			dstPort,
			flagsStr,
			ttl,
			ihl,
			n,
			info.Count,
			info.Timestamp.Format("15:04:05.000"),
			isNew,
		)

		fmt.Print(line)

		if _, err = file.WriteString(line); err != nil {
			log.Printf("Error writing to log file: %v", err)
		}
	}
}
