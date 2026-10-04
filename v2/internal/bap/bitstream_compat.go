package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

func bitAt(buf []byte, offset int) byte         { return bitstream.BitAt(buf, offset) }
func setBit(buf []byte, offset int, value byte) { bitstream.SetBit(buf, offset, value) }

func writeMSBUintBits(buf []byte, offset, width int, value uint64) {
	bitstream.WriteUintAt(buf, offset, width, value)
}
func readMSBUintBits(buf []byte, offset, width int) uint64 {
	return bitstream.ReadUintAt(buf, offset, width)
}
