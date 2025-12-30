package main

type Handler interface {
	Handle(m *DNSMessage) (*DNSMessage, error) // handle dns message
}

type DNSHandler struct {
}

func NewDNSHandler() *DNSHandler {
	return &DNSHandler{}
}

func (h *DNSHandler) Handle(m *DNSMessage) (*DNSMessage, error) {
	m.header.SetQR()

	return m, nil
}
