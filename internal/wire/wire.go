package wire

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

const (
	TypeVarint  = 0
	TypeFixed64 = 1
	TypeBytes   = 2
	TypeFixed32 = 5
)

type Encoder struct {
	buf []byte
}

func NewEncoder() *Encoder {
	return &Encoder{}
}

func (e *Encoder) Varint(field int, value uint64) {
	e.tag(field, TypeVarint)
	e.rawVarint(value)
}

func (e *Encoder) Bytes(field int, value []byte) {
	e.tag(field, TypeBytes)
	e.rawVarint(uint64(len(value)))
	e.buf = append(e.buf, value...)
}

func (e *Encoder) Fixed32(field int, value uint32) {
	e.tag(field, TypeFixed32)
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], value)
	e.buf = append(e.buf, buf[:]...)
}

func (e *Encoder) Fixed64(field int, value uint64) {
	e.tag(field, TypeFixed64)
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], value)
	e.buf = append(e.buf, buf[:]...)
}

func (e *Encoder) BytesValue() []byte {
	out := make([]byte, len(e.buf))
	copy(out, e.buf)
	return out
}

func (e *Encoder) tag(field int, typ int) {
	if field <= 0 {
		panic("wire: field numbers start at 1")
	}
	e.rawVarint(uint64(field<<3 | typ))
}

func (e *Encoder) rawVarint(value uint64) {
	for value >= 0x80 {
		e.buf = append(e.buf, byte(value)|0x80)
		value >>= 7
	}
	e.buf = append(e.buf, byte(value))
}

type Field struct {
	Number int
	Type   int
	Value  uint64
	Bytes  []byte
}

func Parse(data []byte) ([]Field, error) {
	fields := make([]Field, 0, 8)
	for len(data) > 0 {
		field, _, n, err := readField(data)
		if err != nil {
			return fields, err
		}
		fields = append(fields, field)
		data = data[n:]
	}
	return fields, nil
}

// readField returns the value's start and the complete field length so callers
// can preserve the original varint bytes when rewriting captured records.
func readField(data []byte) (Field, int, int, error) {
	tag, n, err := readVarint(data)
	if err != nil {
		return Field{}, 0, 0, err
	}
	field := Field{Number: int(tag >> 3), Type: int(tag & 7)}
	start := n
	switch field.Type {
	case TypeVarint:
		value, width, err := readVarint(data[n:])
		if err != nil {
			return field, 0, 0, err
		}
		field.Value = value
		n += width
	case TypeBytes:
		length, width, err := readVarint(data[n:])
		if err != nil {
			return field, 0, 0, err
		}
		n += width
		if length > uint64(len(data)-n) {
			return field, 0, 0, io.ErrUnexpectedEOF
		}
		field.Bytes = append([]byte(nil), data[n:n+int(length)]...)
		n += int(length)
	case TypeFixed32, TypeFixed64:
		width := 4
		if field.Type == TypeFixed64 {
			width = 8
		}
		if len(data)-n < width {
			return field, 0, 0, io.ErrUnexpectedEOF
		}
		field.Bytes = append([]byte(nil), data[n:n+width]...)
		n += width
	default:
		return field, 0, 0, fmt.Errorf("unsupported wire type %d", field.Type)
	}
	return field, start, n, nil
}

func Summary(fields []Field) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		switch field.Type {
		case TypeVarint:
			parts = append(parts, fmt.Sprintf("%d:varint=%d", field.Number, field.Value))
		case TypeBytes:
			preview := field.Bytes
			if len(preview) > 16 {
				preview = preview[:16]
			}
			parts = append(parts, fmt.Sprintf("%d:bytes[%d]=%s", field.Number, len(field.Bytes), hex.EncodeToString(preview)))
		default:
			parts = append(parts, fmt.Sprintf("%d:type%d[%d]", field.Number, field.Type, len(field.Bytes)))
		}
	}
	return strings.Join(parts, ", ")
}

func readVarint(data []byte) (uint64, int, error) {
	var value uint64
	for i, b := range data {
		if i == 10 || (i == 9 && b > 1) {
			return 0, 0, fmt.Errorf("varint overflow")
		}
		value |= uint64(b&0x7f) << (7 * i)
		if b < 0x80 {
			return value, i + 1, nil
		}
	}
	return 0, 0, io.ErrUnexpectedEOF
}
