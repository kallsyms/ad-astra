package bap

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	frameHeaderLen       = 6
	plaintextHeadLen     = 6
	defaultMaxBody       = 8 << 20
	maxInitialFrameAlloc = 64 << 10
)

type Frame struct {
	Kind byte
	Body []byte
}

func ReadFrame(r io.Reader, maxBody int) (Frame, error) {
	if maxBody <= 0 {
		maxBody = defaultMaxBody
	}
	var header [frameHeaderLen]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Frame{}, err
	}
	if header[0] != 0x01 {
		return Frame{}, fmt.Errorf("bap frame marker = 0x%02x, want 0x01", header[0])
	}
	rawLen := binary.BigEndian.Uint32(header[2:6])
	if uint64(rawLen) > uint64(maxBody) {
		return Frame{}, fmt.Errorf("bap frame body length %d exceeds limit %d", rawLen, maxBody)
	}
	bodyLen := int(rawLen)
	if bodyLen <= maxInitialFrameAlloc {
		body := make([]byte, bodyLen)
		if _, err := io.ReadFull(r, body); err != nil {
			// The header has already begun this frame. EOF before its first body
			// byte is truncation, not an orderly close between complete frames.
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return Frame{}, err
		}
		return Frame{Kind: header[1], Body: body}, nil
	}
	// Read large frames incrementally in bounded chunks so a 6-byte header
	// claiming an 8 MiB body cannot pin 8 MiB of RAM before data arrives.
	var buf bytes.Buffer
	buf.Grow(maxInitialFrameAlloc)
	n, err := io.Copy(&buf, io.LimitReader(r, int64(bodyLen)))
	if err != nil {
		return Frame{}, err
	}
	if n < int64(bodyLen) {
		return Frame{}, io.ErrUnexpectedEOF
	}
	return Frame{Kind: header[1], Body: buf.Bytes()}, nil
}

func BuildFrame(kind byte, body []byte) []byte {
	out := make([]byte, frameHeaderLen+len(body))
	out[0] = 0x01
	out[1] = kind
	binary.BigEndian.PutUint32(out[2:6], uint32(len(body)))
	copy(out[6:], body)
	return out
}

func ParsePlaintext(body []byte) (Plaintext, error) {
	if len(body) < plaintextHeadLen {
		return Plaintext{}, fmt.Errorf("bap plaintext length = %d, want at least %d", len(body), plaintextHeadLen)
	}
	return Plaintext{
		ID:      binary.BigEndian.Uint16(body[0:2]),
		Context: binary.BigEndian.Uint32(body[2:6]),
		Payload: append([]byte(nil), body[6:]...),
	}, nil
}

func BuildPlaintext(msgID uint16, context uint32, payload []byte) []byte {
	out := make([]byte, plaintextHeadLen+len(payload))
	binary.BigEndian.PutUint16(out[0:2], msgID)
	binary.BigEndian.PutUint32(out[2:6], context)
	copy(out[6:], payload)
	return out
}

func BuildClearBAPMessage(msgID uint16, context uint32, payload []byte) []byte {
	return BuildFrame(FrameKindClear, BuildPlaintext(msgID, context, payload))
}

func encryptedBAPMessage(crypto *sessionCrypto, msgID uint16, context uint32, payload []byte) ([]byte, error) {
	return encryptedMessage(crypto, BuildPlaintext(msgID, context, payload))
}

func encryptedMessage(crypto *sessionCrypto, plaintext []byte) ([]byte, error) {
	tag, ciphertext, err := crypto.sealServerFrame(plaintext)
	if err != nil {
		return nil, err
	}
	body := make([]byte, 0, len(tag)+len(ciphertext))
	body = append(body, tag...)
	body = append(body, ciphertext...)
	return BuildFrame(FrameKindEncrypted, body), nil
}
