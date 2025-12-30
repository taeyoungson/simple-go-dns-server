package main

import "encoding/binary"

type Question struct {
	Name  []byte
	Type  uint16
	Class uint16
}

func ParseQuestions(n int, data []byte, offset uint16) []Question {
	questions := make([]Question, n)

	for i := range n {
		base_offset := offset
		for {
			length := data[offset]
			if length == 0 {
				questions[i].Name = data[base_offset : offset+1] // names are in format <len><content>...<00>
				questions[i].Type = binary.BigEndian.Uint16(data[offset+1 : offset+3])
				questions[i].Class = binary.BigEndian.Uint16(data[offset+3 : offset+5])
				offset += 5
			}
		}
	}

	return questions
}

func (q *Question) Serialize() []byte {
	nameLength := len(q.Name)

	buf := make([]byte, nameLength+4)

	copy(buf[:nameLength], q.Name)
	binary.BigEndian.PutUint16(buf[nameLength:nameLength+2], q.Type)
	binary.BigEndian.PutUint16(buf[nameLength+2:nameLength+4], q.Class)

	return buf
}
