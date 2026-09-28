package bap

import "github.com/kallsyms/ad-astra/internal/bitstream"

func bitAt(buf []byte, offset int) byte         { return bitstream.BitAt(buf, offset) }
func setBit(buf []byte, offset int, value byte) { bitstream.SetBit(buf, offset, value) }
