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
	m.Header.SetQR()
	m.Header.SetRCode()

	qdcount := m.Header.GetQDCOUNT()
	answers := make([]ResourceRecord, qdcount)

	m.Header.SetANCount(qdcount)
	for i := range int(qdcount) {
		resourceRecord := NewResourceRecord(
			m.Questions[0].Name,
			1,
			1,
			60,
			4,
			[]byte{8, 8, 8, 8},
		)
		answers[i] = resourceRecord
		resourceRecord.Print()
	}
	m.Answer = answers

	return m, nil
}
