package main

import (
	"log"
	"net"
	"os"
)

// GetServerInfo returns the server hostname and IP address
func GetServerInfo() (string, string) {
	hostname, err := os.Hostname()
	if err != nil {
		log.Printf("Error fetching hostname: %v", err)
		hostname = "Unknown Host"
	}

	ips, err := net.InterfaceAddrs()
	if err != nil {
		log.Printf("Error fetching IP address: %v", err)
		return hostname, "Unknown IP"
	}

	for _, addr := range ips {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return hostname, ipnet.IP.String()
		}
	}
	return hostname, "Unknown IP"
}
