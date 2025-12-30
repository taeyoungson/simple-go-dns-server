package main

import "encoding/binary"

type Header struct {
	ID    uint16
	FLAGS []byte
}

type DNSMessage struct {
	header Header
}

func (h *Header) setHeader(data []byte) {
	// byte for header is expected to have 12 bytes total
	id := binary.BigEndian.Uint16(data[:2])
	opcode := data[2] & 0x78
	qr := data[2] & 0x80
	aa := data[2] & 0x04
	tc := data[2] & 0x02
	rd := data[2] & 0x01
	ra := data[2] & 0x80
	z := data[2] & 0x70
	rcode := data[2] & 0x0F

	qdcount := data[2]
	ancount := data[2]
	nscount := data[2]
	arcount := data[2]

	h.ID = id
	h.FLAGS = []byte{opcode, qr, aa, tc, rd, ra, z, rcode, qdcount, ancount, nscount, arcount}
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

	flags := uint16(h.FLAGS[0])<<8 | uint16(h.FLAGS[1])
	binary.BigEndian.PutUint16(buf[2:4], flags)

	binary.BigEndian.PutUint16(buf[4:6], uint16(h.FLAGS[8]))
	binary.BigEndian.PutUint16(buf[6:8], uint16(h.FLAGS[9]))
	binary.BigEndian.PutUint16(buf[8:10], uint16(h.FLAGS[10]))
	binary.BigEndian.PutUint16(buf[10:12], uint16(h.FLAGS[11]))

	return buf
}

func ParseDNSMessage(data []byte) *DNSMessage {
	// first 12 bytes are reserved for header
	header := &Header{}

	header.setHeader(header)

	return &DNSMessage{
		header: header
	}
}

func (m *DNSMessage) Serialize() []byte {
	buf := make([]byte, 512)

	buf = append(m.header.Serialize())

	return buf
}
