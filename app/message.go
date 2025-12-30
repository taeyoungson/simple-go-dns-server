package main

import "encoding/binary"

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
