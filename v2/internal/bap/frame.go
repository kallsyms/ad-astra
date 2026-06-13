package bap

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	frameHeaderLen   = 6
	plaintextHeadLen = 6
	defaultMaxBody   = 8 << 20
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
	bodyLen := int(binary.BigEndian.Uint32(header[2:6]))
	if bodyLen < 0 || bodyLen > maxBody {
		return Frame{}, fmt.Errorf("bap frame body length %d exceeds limit %d", bodyLen, maxBody)
	}
	body := make([]byte, bodyLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return Frame{}, err
	}
	return Frame{Kind: header[1], Body: body}, nil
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

func loginResponsePayload() []byte {
	record := sessionRecord()
	payload := make([]byte, 2+len(record))
	binary.BigEndian.PutUint16(payload[0:2], StatusOK)
	copy(payload[2:], record)
	return payload
}

func loginResponseForContext(context uint32) []byte {
	return BuildClearBAPMessage(MsgSessionLoginResp, context, loginResponsePayload())
}

func sessionRecord() []byte {
	return sessionRecordWithPlaintextAndKeys(sessionPlaintext(), retailBAPTokenKey, retailBAPTokenMACKey)
}

func sessionRecordWithPlaintextAndKeys(plaintext, key, macKey []byte) []byte {
	const (
		recordLen     = 0x50
		ciphertextLen = recordLen - 0x30
	)
	if len(plaintext) != ciphertextLen {
		panic("bap: session plaintext must be exactly one login record ciphertext block")
	}
	record := make([]byte, 4+recordLen)
	binary.BigEndian.PutUint32(record[0:4], recordLen)

	iv := record[4:20]
	copy(iv, []byte("d1-local-bap-iv"))

	block, err := aes.NewCipher(key[:aes.BlockSize])
	if err != nil {
		panic(err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(record[20:20+ciphertextLen], plaintext)

	mac := hmac.New(sha256.New, macKey[:aes.BlockSize])
	mac.Write(record[:20+ciphertextLen])
	copy(record[20+ciphertextLen:], mac.Sum(nil))
	return record
}

func encryptedBAPMessage(crypto *sessionCrypto, msgID uint16, context uint32, payload []byte) ([]byte, error) {
	return encryptedMessage(crypto, BuildPlaintext(msgID, context, payload))
}

func encryptedStatusResponse(crypto *sessionCrypto, msgID uint16, context uint32, status uint16) ([]byte, error) {
	payload := make([]byte, 2)
	binary.BigEndian.PutUint16(payload, status)
	return encryptedBAPMessage(crypto, msgID, context, payload)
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
