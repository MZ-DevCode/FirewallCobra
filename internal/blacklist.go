package internal

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

var networks []*net.IPNet

func ReadBlacklist(filename string) (map[uint32]bool, error) {
	blacklist := make(map[uint32]bool)
	networks = nil

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return blacklist, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		_, network, err := net.ParseCIDR(line)

		if err == nil {
			if network.IP.To4() != nil {
				networks = append(networks, network)
			}
			continue
		}

		ip := net.ParseIP(line)

		if ip == nil {
			log.Printf("Invalid IP format: %s", line)
			continue
		}

		ipv4 := ip.To4()

		if ipv4 != nil {
			ipInt := binary.BigEndian.Uint32(ipv4)
			blacklist[ipInt] = true
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading blacklist: %v", err)
	}

	return blacklist, nil
}
