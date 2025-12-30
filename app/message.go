package main

import "fmt"

type DNSMessage struct {
	Header    *Header
	Questions []Question
	Answer    []ResourceRecord
}

func ParseDNSMessage(data []byte) *DNSMessage {
	// first 12 bytes are reserved for header
	header := &Header{}

	header.SetHeader(data)
	questions := ParseQuestions(int(header.GetQDCOUNT()), data, 12)

	fmt.Println("Header:")
	header.Print()
	fmt.Println("Questions:")
	for i := range int(header.GetQDCOUNT()) {
		questions[i].Print()
	}

	// Calculate offset after questions
	offset := 12
	for i := range int(header.GetQDCOUNT()) {
		offset += len(questions[i].Name) + 4 // Name + Type(2) + Class(2)
	}
	answers := ParseAnswers(int(header.GetANCOUNT()), data, offset)

	return &DNSMessage{
		Header:    header,
		Questions: questions,
		Answer:    answers,
	}
}

func (m *DNSMessage) Serialize() []byte {
	buf := make([]byte, 512)
	offset := 0

	// header
	headerBytes := m.Header.Serialize()
	copy(buf[offset:offset+12], headerBytes)
	offset += 12

	// questions
	qdcount := m.Header.GetQDCOUNT()
	for i := range int(qdcount) {
		questionBytes := m.Questions[i].Serialize()
		copy(buf[offset:offset+len(questionBytes)], questionBytes)
		offset += len(questionBytes)
	}

	// answers
	ancount := m.Header.GetANCOUNT()
	for i := range int(ancount) {
		resourceRecordBytes := m.Answer[i].Serialize()
		copy(buf[offset:offset+len(resourceRecordBytes)], resourceRecordBytes)
		offset += len(resourceRecordBytes)
	}

	return buf[:offset]
}

func (m *DNSMessage) Print() {
	m.Header.Print()

	for i := range int(m.Header.GetQDCOUNT()) {
		m.Questions[i].Print()
	}
}
