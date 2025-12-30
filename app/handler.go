package main

import "fmt"

type Handler interface {
	Handle(m *DNSMessage) (*DNSMessage, error) // handle dns message
}

type DNSHandler struct {
}

func NewDNSHandler() *DNSHandler {
	return &DNSHandler{}
}

func (h *DNSHandler) Handle(m *DNSMessage) (*DNSMessage, error) {
	qdcount := m.Header.GetQDCOUNT()
	answers := make([]ResourceRecord, qdcount)

	for i := range int(qdcount) {
		// forward each question to the remote DNS server
		singleQuestionHeader := &Header{
			ID:    m.Header.ID,
			Flags: m.Header.Flags,
		}
		singleQuestionHeader.SetQDCount(1)
		singleQuestionHeader.SetANCount(0)

		messageToForward := &DNSMessage{
			Header:    singleQuestionHeader,
			Questions: []Question{m.Questions[i]},
		}

		response, err := ForwardDNSRequest(messageToForward)
		if err != nil {
			return nil, err
		}

		fmt.Println("Response from remote DNS server ...")
		response.Print()

		if err != nil {
			return nil, err
		}
		if response.Header.GetANCOUNT() > 0 {
			answers[i] = response.Answer[0]
		}
	}
	m.Answer = answers
	m.Header.SetANCount(uint16(len(answers)))
	m.Header.SetQR()
	m.Header.SetRCode()

	return m, nil
}
