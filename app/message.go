package main

import (
	"encoding/binary"
	"fmt"
)

type Header struct {
	ID    uint16
	FLAGS []byte
}

type DNSMessage struct {
	header *Header
}

func (h *Header) setHeader(data []byte) {
	// byte for header is expected to have 12 bytes total
	id := binary.BigEndian.Uint16(data[:2])
	h.ID = id
	h.FLAGS = data[2:12]
}

func (h *Header) GetOPCODE() uint8 {
	return h.FLAGS[0] >> 4
}

func (h *Header) GetQR() bool {
	return h.FLAGS[0]&0x80 != 0
}

func (h *Header) GetAA() bool {
	return h.FLAGS[0]&0x04 != 0
}

func (h *Header) GetTC() bool {
	return h.FLAGS[0]&0x02 != 0
}

func (h *Header) GetRD() bool {
	return h.FLAGS[0]&0x01 != 0
}

func (h *Header) GetRA() bool {
	return h.FLAGS[1]&0x80 != 0
}

func (h *Header) GetZ() uint8 {
	return h.FLAGS[1] & 0x70 >> 4
}

func (h *Header) GetRCODE() uint8 {
	return h.FLAGS[1] & 0x0F
}

func (h *Header) GetQDCOUNT() uint16 {
	return binary.BigEndian.Uint16(h.FLAGS[2:4])
}

func (h *Header) GetANCOUNT() uint16 {
	return binary.BigEndian.Uint16(h.FLAGS[4:6])
}

func (h *Header) GetNSCOUNT() uint16 {
	return binary.BigEndian.Uint16(h.FLAGS[6:8])
}

func (h *Header) GetARCOUNT() uint16 {
	return binary.BigEndian.Uint16(h.FLAGS[8:10])
}

func (h *Header) SetQR() {
	h.FLAGS[2] |= 0x80
}

func (h *Header) Print() {
	// returns header string in human-readable format
	fmt.Printf("ID: %d\n", h.ID)
	fmt.Printf("OPCODE: %d\n", h.GetOPCODE())
	fmt.Printf("QR: %t\n", h.GetQR())
	fmt.Printf("AA: %t\n", h.GetAA())
	fmt.Printf("TC: %t\n", h.GetTC())
	fmt.Printf("RD: %t\n", h.GetRD())
	fmt.Printf("RA: %t\n", h.GetRA())
	fmt.Printf("Z: %d\n", h.GetZ())
	fmt.Printf("RCODE: %d\n", h.GetRCODE())
	fmt.Printf("QDCOUNT: %d\n", h.GetQDCOUNT())
	fmt.Printf("ANCOUNT: %d\n", h.GetANCOUNT())
	fmt.Printf("NSCOUNT: %d\n", h.GetNSCOUNT())
	fmt.Printf("ARCOUNT: %d\n", h.GetARCOUNT())

}

func (h *Header) Serialize() []byte {
	buf := make([]byte, 12)

	binary.BigEndian.PutUint16(buf[0:2], h.ID)
	copy(buf[2:12], h.FLAGS)

	return buf
}

func ParseDNSMessage(data []byte) *DNSMessage {
	// first 12 bytes are reserved for header
	header := &Header{}

	header.setHeader(data)

	return &DNSMessage{
		header: header,
	}
}

func (m *DNSMessage) Serialize() []byte {
	buf := make([]byte, 512)

	copy(buf[:12], m.header.Serialize())

	return buf
}

func (m *DNSMessage) Print() []byte {
	m.header.Print()
}
