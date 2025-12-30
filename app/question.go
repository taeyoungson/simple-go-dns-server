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

func ParseQuestions(n int, data []byte, startingOffset int) []Question {
	questions := make([]Question, n)
	currentOffset := startingOffset

	for i := range n {
		nameStart := currentOffset
		for {
			length := int(data[currentOffset])
			if length == 0 {
				questions[i].Name = data[nameStart : currentOffset+1]
				currentOffset++
				break
			}
			currentOffset += length + 1
		}

		questions[i].Type = binary.BigEndian.Uint16(data[currentOffset : currentOffset+2])
		currentOffset += 2

		questions[i].Class = binary.BigEndian.Uint16(data[currentOffset : currentOffset+2])
		currentOffset += 2
	}

	return questions
}

func (q *Question) Print() {
	fmt.Printf("Name: %s\n", string(q.Name))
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
