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

	serialized := m.Serialize()
	_, err = conn.Write(serialized)
	if err != nil {
		return nil, err
	}

	response := make([]byte, 4096)
	n, err := conn.Read(response)
	if err != nil {
		return nil, err
	}

	return ParseDNSMessage(response[:n]), nil
}
