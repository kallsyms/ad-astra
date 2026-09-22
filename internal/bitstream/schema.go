package bitstream

import "fmt"

// SchemaBitWriter writes BAP schema row payload bits in the observed MSB-first
// order used by 0x7b child bodies.
type SchemaBitWriter struct {
	data []byte
	nbit int
}

func (w *SchemaBitWriter) WriteBit(value bool) {
	if w.nbit%8 == 0 {
		w.data = append(w.data, 0)
	}
	if value {
		w.data[len(w.data)-1] |= 1 << (7 - uint(w.nbit%8))
	}
	w.nbit++
}

func (w *SchemaBitWriter) WriteUint(value uint64, width int) {
	if width < 0 || width > 64 {
		panic("bap: invalid bit width")
	}
	for i := width - 1; i >= 0; i-- {
		w.WriteBit(value&(uint64(1)<<uint(i)) != 0)
	}
}

func (w *SchemaBitWriter) BitLen() int {
	return w.nbit
}

func (w *SchemaBitWriter) Bytes() []byte {
	return append([]byte(nil), w.data...)
}

// SchemaBitReader is the matching MSB-first reader used by tests and future
// schema-directed decoders.
// Data is owned by the reader. Position is the bit cursor; schema walkers may
// reposition it to a previously validated field boundary.
type SchemaBitReader struct {
	Data     []byte
	Position int
}

func NewSchemaBitReader(data []byte) *SchemaBitReader {
	return &SchemaBitReader{Data: append([]byte(nil), data...)}
}

func (r *SchemaBitReader) ReadBit() (bool, error) {
	if r.Position < 0 || r.Position >= len(r.Data)*8 {
		return false, fmt.Errorf("schema bitstream exhausted at bit %d", r.Position)
	}
	value := r.Data[r.Position/8]&(1<<(7-uint(r.Position%8))) != 0
	r.Position++
	return value, nil
}

func (r *SchemaBitReader) ReadUint(width int) (uint64, error) {
	if width < 0 || width > 64 {
		return 0, fmt.Errorf("invalid bit width %d", width)
	}
	var value uint64
	for i := 0; i < width; i++ {
		bit, err := r.ReadBit()
		if err != nil {
			return 0, err
		}
		value <<= 1
		if bit {
			value |= 1
		}
	}
	return value, nil
}

func (r *SchemaBitReader) BitOffset() int {
	return r.Position
}
