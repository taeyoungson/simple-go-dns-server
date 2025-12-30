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
	m.Header.SetQR()
	m.Header.SetRCode()

	qdcount := m.Header.GetQDCOUNT()
	answers := make([]ResourceRecord, qdcount)

	m.Header.SetANCount(qdcount)

	for i := range int(qdcount) {
		// forward each question to the remote DNS server
		messageToForward := &DNSMessage{
			Header: &Header{
				ID:    m.Header.ID,
				Flags: m.Header.Flags,
			},
			Questions: []Question{m.Questions[i]},
		}
		fmt.Println("Forwarding message to remote DNS server ...")
		messageToForward.Print()
		response, err := ForwardDNSRequest(messageToForward)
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

	return m, nil
}
