package main

import (
	"encoding/binary"
	"fmt"
)

type Question struct {
	Name  []byte
	Type  []byte
	Class []byte
}

func ParseQuestions(n int, data []byte, offset int) []Question {
	questions := make([]Question, n)
	base_offset := offset
	for i := range n {
		j := 0
		for {
			length := uint(data[base_offset+j])
			if length == 0 {
				questions[i].Name = data[base_offset : base_offset+j+1]
				questions[i].Type = data[base_offset+j+1 : base_offset+j+3]
				questions[i].Class = data[base_offset+j+3 : base_offset+j+5]
				base_offset += j + 5
				break
			} else {
				j++
			}
		}
	}

	return questions
}

func (q *Question) Print() {
	fmt.Printf("Name: %s\n", string(q.Name))
	fmt.Printf("Type: %d\n", binary.BigEndian.Uint16(q.Type))
	fmt.Printf("Class: %d\n", binary.BigEndian.Uint16(q.Class))
}

func (q *Question) Serialize() []byte {
	nameLength := len(q.Name)

	buf := make([]byte, nameLength+4)

	copy(buf[:nameLength], q.Name)
	copy(buf[nameLength:nameLength+2], q.Type)
	copy(buf[nameLength+2:nameLength+4], q.Class)

	return buf
}
