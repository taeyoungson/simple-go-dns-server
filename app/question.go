package main

import (
	"encoding/binary"
	"fmt"
)

type Question struct {
	Name  []byte
	Type  uint16
	Class uint16
}

func ParseQuestions(n int, data []byte, offset uint16) []Question {
	questions := make([]Question, n)
	fmt.Printf("Parsing %d questions\n", n)
	fmt.Printf("Data: %s\n", data)
	fmt.Printf("Offset: %d\n", offset)

	for i := range n {
		base_offset := offset
		for {
			length := data[offset]
			if length == 0 {
				questions[i].Name = data[base_offset : offset+1] // names are in format <len><content>...<00>
				questions[i].Type = binary.BigEndian.Uint16(data[offset+1 : offset+3])
				questions[i].Class = binary.BigEndian.Uint16(data[offset+3 : offset+5])
				offset += 5
				break
			}
		}
		questions[i].Print()
	}

	return questions
}

func (q *Question) Print() {
	fmt.Printf("Name: %s\n", q.Name)
	fmt.Printf("Type: %d\n", q.Type)
	fmt.Printf("Class: %d\n", q.Class)
}

func (q *Question) Serialize() []byte {
	nameLength := len(q.Name)

	buf := make([]byte, nameLength+4)

	copy(buf[:nameLength], q.Name)
	binary.BigEndian.PutUint16(buf[nameLength:nameLength+2], q.Type)
	binary.BigEndian.PutUint16(buf[nameLength+2:nameLength+4], q.Class)

	return buf
}
