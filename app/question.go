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

func ParseDomainName(data []byte, startingOffset int) ([]byte, int) {
	buf := make([]byte, 0)
	currentOffset := startingOffset
	for {
		length := int(data[currentOffset])
		if length == 0 {
			buf = append(buf, data[startingOffset:currentOffset+1]...)
			currentOffset++
			break
		} else if length&0xC0 == 0xC0 {
			// compressed - pointer is 2 bytes
			pointerAddr := int(binary.BigEndian.Uint16(data[currentOffset:currentOffset+2]) & 0x3FFF)

			// If this is the start of the name, just use the resolved name
			// Otherwise, append what we have so far
			if currentOffset == startingOffset {
				resolvedName, _ := ParseDomainName(data, pointerAddr)
				buf = append(buf, resolvedName...)
			} else {
				buf = append(buf, data[startingOffset:currentOffset]...)
				resolvedName, _ := ParseDomainName(data, pointerAddr)
				buf = append(buf, resolvedName...)
			}
			currentOffset += 2
			break
		}
		currentOffset += length + 1
	}

	return buf, currentOffset
}

func ParseQuestions(n int, data []byte, startingOffset int) ([]Question, int) {
	questions := make([]Question, n)
	currentOffset := startingOffset

	for i := range n {
		nameStart := currentOffset
		questions[i].Name, currentOffset = ParseDomainName(data, nameStart)

		questions[i].Type = binary.BigEndian.Uint16(data[currentOffset : currentOffset+2])
		currentOffset += 2

		questions[i].Class = binary.BigEndian.Uint16(data[currentOffset : currentOffset+2])
		currentOffset += 2
	}

	return questions, currentOffset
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
