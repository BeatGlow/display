package pixel

import "encoding/binary"

// fillRepeatedByte fills dst with value using the fastest implementation for
// the current architecture.
func fillRepeatedByte(dst []byte, value byte) {
	pattern := uint64(value) * 0x0101010101010101
	fillPattern(dst, pattern)
}

// fillPackedWord fills dst with value encoded in order.
func fillPackedWord(dst []byte, order binary.ByteOrder, value uint16) {
	var first, second byte
	switch order {
	case binary.BigEndian:
		first, second = byte(value>>8), byte(value)
	case binary.LittleEndian:
		first, second = byte(value), byte(value>>8)
	case binary.NativeEndian:
		var bytes [2]byte
		binary.NativeEndian.PutUint16(bytes[:], value)
		first, second = bytes[0], bytes[1]
	default:
		var bytes [2]byte
		order.PutUint16(bytes[:], value)
		first, second = bytes[0], bytes[1]
	}
	fillRepeatedWord(dst, first, second)
}

// fillRepeatedWord fills dst with the two-byte sequence b0, b1.
func fillRepeatedWord(dst []byte, b0, b1 byte) {
	pattern := uint64(b0) | uint64(b1)<<8
	pattern |= pattern << 16
	pattern |= pattern << 32
	fillPattern(dst, pattern)
}

func fillPattern(dst []byte, pattern uint64) {
	n := fillSIMD(dst, pattern)
	fillPatternScalar(dst[n:], pattern)
}

func fillPatternScalar(dst []byte, pattern uint64) {
	for i := range dst {
		dst[i] = byte(pattern >> (uint(i&7) * 8))
	}
}
