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
	offset := 0

	// header
	headerBytes := m.header.Serialize()
	copy(buf[offset:offset+12], headerBytes)
	offset += 12

	// questions
	qdcount := m.header.GetQDCOUNT()
	for i := range int(qdcount) {
		questionBytes := m.questions[i].Serialize()
		copy(buf[offset:offset+len(questionBytes)], questionBytes)
		offset += len(questionBytes)
	}

	return buf[:offset]
}

func (m *DNSMessage) Print() {
	m.header.Print()

	for i := range int(m.header.GetQDCOUNT()) {
		m.questions[i].Print()
	}
}
