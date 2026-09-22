package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

// These package-level adapters keep the many schema and replay call sites on
// their established MSB bit API while sharing the implementation.
func replaceAllEqualLength(buf, oldValue, newValue []byte) bool {
	return bitstream.ReplaceAllEqualLength(buf, oldValue, newValue)
}
func replaceAllEqualLengthBits(buf, oldValue, newValue []byte) bool {
	return bitstream.ReplaceAllEqualLengthBits(buf, oldValue, newValue)
}
func bitRangeEqual(buf []byte, bitOffset int, pattern []byte, patternBits int) bool {
	return bitstream.BitRangeEqual(buf, bitOffset, pattern, patternBits)
}
func writeBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	bitstream.WriteBits(buf, bitOffset, pattern, patternBits)
}
func bitAt(buf []byte, bitOffset int) byte {
	return bitstream.BitAt(buf, bitOffset)
}
func setBit(buf []byte, bitOffset int, value byte) {
	bitstream.SetBit(buf, bitOffset, value)
}

func selectedAccountShiftLeftBE(value []byte, shift uint, outLen int, orValue uint64) []byte {
	return bitstream.ShiftLeftBE(value, shift, outLen, orValue)
}
