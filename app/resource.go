package main

import (
	"encoding/binary"
	"fmt"
)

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

func (r *ResourceRecord) Serialize() []byte {
	nameLength := len(r.Name)
	dataLength := len(r.Data)

	buf := make([]byte, nameLength+dataLength+10)

	copy(buf[:nameLength], r.Name)
	binary.BigEndian.PutUint16(buf[nameLength:nameLength+2], r.Type)
	binary.BigEndian.PutUint16(buf[nameLength+2:nameLength+4], r.Class)
	binary.BigEndian.PutUint32(buf[nameLength+4:nameLength+8], r.TTL)
	binary.BigEndian.PutUint16(buf[nameLength+8:nameLength+10], uint16(dataLength))
	copy(buf[nameLength+10:], r.Data)

	return buf
}

func (r *ResourceRecord) Print() {
	fmt.Printf("Name: %s\n", string(r.Name))
	fmt.Printf("Type: %d\n", r.Type)
	fmt.Printf("Class: %d\n", r.Class)
	fmt.Printf("TTL: %d\n", r.TTL)
	fmt.Printf("Length: %d\n", r.Length)
	fmt.Printf("Data: %s\n", string(r.Data))
}

func ParseAnswers(n int, data []byte, startingOffset int) []ResourceRecord {
	answers := make([]ResourceRecord, n)
	currentOffset := startingOffset

	for i := range n {
		answers[i].Name, currentOffset = ParseDomainName(data, currentOffset)
		answers[i].Type = binary.BigEndian.Uint16(data[currentOffset : currentOffset+2])
		answers[i].Class = binary.BigEndian.Uint16(data[currentOffset+2 : currentOffset+4])
		answers[i].TTL = binary.BigEndian.Uint32(data[currentOffset+4 : currentOffset+8])
		answers[i].Length = binary.BigEndian.Uint16(data[currentOffset+8 : currentOffset+10])
		answers[i].Data = data[currentOffset+10 : currentOffset+10+int(answers[i].Length)]
		currentOffset += 10 + int(answers[i].Length)
	}

	return answers
}
