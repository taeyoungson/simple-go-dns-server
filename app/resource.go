package main

type ResourceRecord struct {
	Name   []byte
	Type   uint16
	Class  uint16
	TTL    uint32
	Length uint16
	Data   []byte
}

func NewResourceRecord(name []byte, type_ uint16, class uint16, TTL uint32, length uint16, data []byte) ResourceRecord {
	return ResourceRecord{
		Name:   name,
		Type:   type_,
		Class:  class,
		TTL:    TTL,
		Length: length,
		Data:   data,
	}
}
