package bitstream

func WriteBits(buf []byte, bitOffset int, pattern []byte, patternBits int) {
	for i := 0; i < patternBits; i++ {
		SetBit(buf, bitOffset+i, BitAt(pattern, i))
	}
}

func BitAt(buf []byte, bitOffset int) byte {
	if bitOffset < 0 || bitOffset/8 >= len(buf) {
		panic("bitstream: bit offset out of range")
	}
	return (buf[bitOffset/8] >> (7 - uint(bitOffset%8))) & 1
}

func SetBit(buf []byte, bitOffset int, value byte) {
	if bitOffset < 0 || bitOffset/8 >= len(buf) {
		panic("bitstream: bit offset out of range")
	}
	mask := byte(1 << (7 - uint(bitOffset%8)))
	if value == 0 {
		buf[bitOffset/8] &^= mask
		return
	}
	buf[bitOffset/8] |= mask
}
