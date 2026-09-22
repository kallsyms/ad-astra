package bitstream

import (
	"bytes"
	"math/big"
)

// ShiftLeftBE shifts an unsigned big-endian byte string, optionally sets low
// bits, and retains the low outLen bytes. Nonpositive output widths return nil.
func ShiftLeftBE(value []byte, shift uint, outLen int, orValue uint64) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Lsh(n, shift)
	if orValue != 0 {
		n.Or(n, new(big.Int).SetUint64(orValue))
	}
	return fixedWidthBigInt(n, outLen)
}

func ShiftRightBE(value []byte, shift uint, outLen int) []byte {
	if outLen <= 0 {
		return nil
	}
	n := new(big.Int).SetBytes(value)
	n.Rsh(n, shift)
	return fixedWidthBigInt(n, outLen)
}

func fixedWidthBigInt(n *big.Int, outLen int) []byte {
	out := make([]byte, outLen)
	encoded := n.Bytes()
	if len(encoded) > outLen {
		encoded = encoded[len(encoded)-outLen:]
	}
	copy(out[outLen-len(encoded):], encoded)
	return out
}

// ReplaceAllEqualLength replaces nonoverlapping byte matches in place.
func ReplaceAllEqualLength(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	replaced := false
	for search := 0; search+len(oldValue) <= len(buf); {
		index := bytes.Index(buf[search:], oldValue)
		if index < 0 {
			break
		}
		index += search
		copy(buf[index:index+len(newValue)], newValue)
		search = index + len(newValue)
		replaced = true
	}
	return replaced
}

// ReplaceAllEqualLengthBits scans MSB-first and skips past each replaced match.
func ReplaceAllEqualLengthBits(buf, oldValue, newValue []byte) bool {
	if len(oldValue) == 0 || len(oldValue) != len(newValue) || bytes.Equal(oldValue, newValue) {
		return false
	}
	patternBits := len(oldValue) * 8
	totalBits := len(buf) * 8
	replaced := false
	for bitOffset := 0; bitOffset+patternBits <= totalBits; {
		if BitRangeEqual(buf, bitOffset, oldValue, patternBits) {
			WriteBits(buf, bitOffset, newValue, patternBits)
			bitOffset += patternBits
			replaced = true
			continue
		}
		bitOffset++
	}
	return replaced
}

// BitRangeEqual and WriteBits require ranges within their buffers, as do their
// former BAP-local implementations.
func BitRangeEqual(buf []byte, bitOffset int, pattern []byte, patternBits int) bool {
	for i := 0; i < patternBits; i++ {
		if BitAt(buf, bitOffset+i) != BitAt(pattern, i) {
			return false
		}
	}
	return true
}

func WriteBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	for i := 0; i < patternBits; i++ {
		SetBit(buf, bitOffset+i, BitAt(pattern, i))
	}
}

func BitAt(buf []byte, bitOffset int) byte {
	return (buf[bitOffset/8] >> (7 - uint(bitOffset%8))) & 1
}

func SetBit(buf []byte, bitOffset int, value byte) {
	mask := byte(1 << (7 - uint(bitOffset%8)))
	if value == 0 {
		buf[bitOffset/8] &^= mask
		return
	}
	buf[bitOffset/8] |= mask
}

func WriteMSBUintBits(out []byte, startBit, width int, value uint64) {
	for i := 0; i < width; i++ {
		bit := byte((value >> (width - 1 - i)) & 1)
		SetBit(out, startBit+i, bit)
	}
}

func ReadMSBUintBits(data []byte, startBit, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		out = (out << 1) | uint64(BitAt(data, startBit+i))
	}
	return out
}
