package main

import (
	"fmt"
)

type Question struct {
	Name  []byte
	Type  []byte
	Class []byte
}

func ParseQuestions(n int, data []byte, offset int) []Question {
	questions := make([]Question, n)
	fmt.Printf("Parsing %d questions\n", n)
	fmt.Printf("Data: %s\n", data)
	fmt.Printf("Offset: %d\n", offset)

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
	copy(buf[nameLength:nameLength+2], q.Type)
	copy(buf[nameLength+2:nameLength+4], q.Class)

	return buf
}
