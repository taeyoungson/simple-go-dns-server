package main

import "net"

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

	conn.Write(m.Serialize())

	response := make([]byte, 512)
	conn.Read(response)

	return ParseDNSMessage(response), nil
}
