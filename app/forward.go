package main

import (
	"net"
)

var remoteAddr string

func SetRemoteDNSAddr(addr string) {
	remoteAddr = addr
}

func ForwardDNSRequest(m *DNSMessage) (*DNSMessage, error) {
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
