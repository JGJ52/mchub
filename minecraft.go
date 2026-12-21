package main

import (
	"errors"
)

func readVarInt(buffer []byte, offset *int) (result int32, remaining []byte, err error) {
	start := *offset

	for i := start; i < len(buffer) && i-start < 5; i++ {
		readByte := buffer[i]

		if i-start == 4 && readByte&0b11110000 != 0 {
			err = errors.New("varint too big")
			return
		}

		value := int32(readByte & 0b01111111)
		result |= value << (7 * (i - start))

		*offset++

		if (readByte & 0b10000000) == 0 {
			remaining = buffer[*offset:]
			return
		}
	}

	if *offset >= len(buffer) {
		err = errors.New("incomplete varint")
	} else {
		err = errors.New("varint too big")
	}

	return
}
