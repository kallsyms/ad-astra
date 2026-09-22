package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

// These package-level adapters keep the many schema and replay call sites on
// their established MSB bit API while sharing the implementation.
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

func writeMSBUintBits(out []byte, startBit, width int, value uint64) {
	bitstream.WriteMSBUintBits(out, startBit, width, value)
}
func readMSBUintBits(data []byte, startBit, width int) uint64 {
	return bitstream.ReadMSBUintBits(data, startBit, width)
}
func writeMSBUint64Bits(out []byte, startBit int, value uint64) {
	bitstream.WriteMSBUintBits(out, startBit, 64, value)
}
