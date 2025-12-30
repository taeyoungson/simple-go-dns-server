package main

type DNSMessage struct {
	header    *Header
	questions []Question
}

func ParseDNSMessage(data []byte) *DNSMessage {
	// first 12 bytes are reserved for header
	header := &Header{}

	header.SetHeader(data)
	questions := ParseQuestions(int(header.GetQDCOUNT()), data, 12)

	return &DNSMessage{
		header:    header,
		questions: questions,
	}
}

func (m *DNSMessage) Serialize() []byte {
	buf := make([]byte, 512)

	// header
	copy(buf[:12], m.header.Serialize())

	// questions
	qdcount := m.header.GetQDCOUNT()
	for i := range int(qdcount) {
		buf = append(buf, m.questions[i].Serialize()...)
	}

	return buf
}

func (m *DNSMessage) Print() {
	m.header.Print()

	for i := range int(m.header.GetQDCOUNT()) {
		m.questions[i].Print()
	}
}
