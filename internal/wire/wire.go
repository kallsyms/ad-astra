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
		tag, n, err := readVarint(data)
		if err != nil {
			return fields, err
		}
		data = data[n:]
		field := Field{Number: int(tag >> 3), Type: int(tag & 7)}
		switch field.Type {
		case TypeVarint:
			value, n, err := readVarint(data)
			if err != nil {
				return fields, err
			}
			field.Value = value
			data = data[n:]
		case TypeFixed64:
			if len(data) < 8 {
				return fields, io.ErrUnexpectedEOF
			}
			field.Bytes = append([]byte(nil), data[:8]...)
			data = data[8:]
		case TypeBytes:
			length, n, err := readVarint(data)
			if err != nil {
				return fields, err
			}
			data = data[n:]
			if uint64(len(data)) < length {
				return fields, io.ErrUnexpectedEOF
			}
			field.Bytes = append([]byte(nil), data[:length]...)
			data = data[length:]
		case TypeFixed32:
			if len(data) < 4 {
				return fields, io.ErrUnexpectedEOF
			}
			field.Bytes = append([]byte(nil), data[:4]...)
			data = data[4:]
		default:
			return fields, fmt.Errorf("unsupported wire type %d", field.Type)
		}
		fields = append(fields, field)
	}
	return fields, nil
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
		if i == 10 {
			return 0, 0, fmt.Errorf("varint overflow")
		}
		value |= uint64(b&0x7f) << (7 * i)
		if b < 0x80 {
			return value, i + 1, nil
		}
	}
	return 0, 0, io.ErrUnexpectedEOF
}
