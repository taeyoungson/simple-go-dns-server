package main

import (
	"fmt"
	"net"
)

var remoteAddr string

func SetRemoteDNSAddr(addr string) {
	remoteAddr = addr
}

func ForwardDNSRequest(m *DNSMessage) (*DNSMessage, error) {
	fmt.Println("Forwarding message to remote DNS server ...")
	m.Print()
	conn, err := net.Dial("udp", remoteAddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	conn.Write(m.Serialize())

	response := make([]byte, 4096)
	conn.Read(response)

	return ParseDNSMessage(response), nil
}
