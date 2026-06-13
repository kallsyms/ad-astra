package demonware

import (
	"encoding/binary"
	"math"
)

const (
	ByteBufferTypeUByte     = 0x03
	ByteBufferTypeInt32     = 0x07
	ByteBufferTypeUInt32    = 0x08
	ByteBufferTypeUInt64Alt = 0x09
	ByteBufferTypeUInt64    = 0x0a
	ByteBufferTypeFloat     = 0x0d
	ByteBufferTypeString    = 0x10
	ByteBufferTypeBlob      = 0x13
)

type ByteBuffer struct {
	buf []byte
}

func NewByteBuffer() *ByteBuffer {
	return &ByteBuffer{}
}

func (b *ByteBuffer) UByte(value byte) {
	b.buf = append(b.buf, ByteBufferTypeUByte, value)
}

func (b *ByteBuffer) Int32(value int32) {
	var tmp [4]byte
	b.buf = append(b.buf, ByteBufferTypeInt32)
	binary.LittleEndian.PutUint32(tmp[:], uint32(value))
	b.buf = append(b.buf, tmp[:]...)
}

func (b *ByteBuffer) UInt32(value uint32) {
	var tmp [4]byte
	b.buf = append(b.buf, ByteBufferTypeUInt32)
	binary.LittleEndian.PutUint32(tmp[:], value)
	b.buf = append(b.buf, tmp[:]...)
}

func (b *ByteBuffer) UInt64(value uint64) {
	var tmp [8]byte
	b.buf = append(b.buf, ByteBufferTypeUInt64)
	binary.LittleEndian.PutUint64(tmp[:], value)
	b.buf = append(b.buf, tmp[:]...)
}

func (b *ByteBuffer) UInt64Alt(value uint64) {
	var tmp [8]byte
	b.buf = append(b.buf, ByteBufferTypeUInt64Alt)
	binary.LittleEndian.PutUint64(tmp[:], value)
	b.buf = append(b.buf, tmp[:]...)
}

func (b *ByteBuffer) Float32(value float32) {
	var tmp [4]byte
	b.buf = append(b.buf, ByteBufferTypeFloat)
	binary.LittleEndian.PutUint32(tmp[:], math.Float32bits(value))
	b.buf = append(b.buf, tmp[:]...)
}

func (b *ByteBuffer) String(value string) {
	b.buf = append(b.buf, ByteBufferTypeString)
	b.buf = append(b.buf, []byte(value)...)
	b.buf = append(b.buf, 0)
}

func (b *ByteBuffer) Blob(value []byte) {
	b.buf = append(b.buf, ByteBufferTypeBlob)
	b.UInt32(uint32(len(value)))
	b.buf = append(b.buf, value...)
}

func (b *ByteBuffer) Raw(value []byte) {
	b.buf = append(b.buf, value...)
}

func (b *ByteBuffer) Bytes() []byte {
	out := make([]byte, len(b.buf))
	copy(out, b.buf)
	return out
}

func BuildLobbyPushPayload(eventType uint32, eventPayload []byte) []byte {
	buf := NewByteBuffer()
	buf.UInt32(eventType)
	buf.Raw(eventPayload)
	return buf.Bytes()
}
