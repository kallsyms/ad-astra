package demonware

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	record210Marker      = 0xab
	record210Type        = 0x85
	record210HeaderSize  = 26
	record210TrailerSize = 8
	record210PlainPrefix = 5
)

var (
	ErrRecord210Short        = errors.New("demonware 210 record too short")
	ErrRecord210BadFrame     = errors.New("demonware 210 record has invalid frame header")
	ErrRecord210BadCounter   = errors.New("demonware 210 record counter mismatch")
	ErrRecord210BadHMAC      = errors.New("demonware 210 record HMAC mismatch")
	ErrRecord210BadEncrypted = errors.New("demonware 210 record encrypted payload is invalid")
)

type Record210 struct {
	Counter     uint32
	MessageType byte
	Payload     []byte
	IV          [16]byte
}

func BuildServerRecord210(keys Keys, counter uint32, messageType byte, payload []byte) ([]byte, error) {
	var iv [16]byte
	if _, err := rand.Read(iv[:]); err != nil {
		return nil, err
	}
	return BuildServerRecord210WithIV(keys, counter, messageType, payload, iv)
}

func BuildServerRecord210WithIV(keys Keys, counter uint32, messageType byte, payload []byte, iv [16]byte) ([]byte, error) {
	return buildRecord210(keys.HMACKey, keys.EncryptKey, counter, messageType, payload, iv)
}

func ParseClientRecord210(keys Keys, expectedCounter uint32, packet []byte) (Record210, error) {
	return parseRecord210(keys.ClientHMACKey, keys.DecryptKey, expectedCounter, packet)
}

func buildRecord210(macKey [20]byte, aesKey [16]byte, counter uint32, messageType byte, payload []byte, iv [16]byte) ([]byte, error) {
	plainSize := len(payload) + record210PlainPrefix
	encryptedSize := (len(payload) + 20) &^ 15
	if encryptedSize < plainSize {
		return nil, fmt.Errorf("demonware 210 payload size overflow")
	}

	plain := make([]byte, encryptedSize)
	binary.LittleEndian.PutUint32(plain[0:4], uint32(len(payload)))
	plain[4] = messageType
	copy(plain[5:], payload)

	block, err := aes.NewCipher(aesKey[:])
	if err != nil {
		return nil, err
	}
	cipher.NewCBCEncrypter(block, iv[:]).CryptBlocks(plain, plain)

	packet := make([]byte, record210HeaderSize+len(plain)+record210TrailerSize)
	binary.LittleEndian.PutUint32(packet[0:4], uint32(len(packet)-4))
	packet[4] = record210Marker
	packet[5] = record210Type
	binary.LittleEndian.PutUint32(packet[6:10], counter)
	copy(packet[10:26], iv[:])
	copy(packet[26:], plain)

	mac := hmacSHA1(packet[:len(packet)-record210TrailerSize], macKey[:])
	copy(packet[len(packet)-record210TrailerSize:], mac[:record210TrailerSize])
	return packet, nil
}

func parseRecord210(macKey [20]byte, aesKey [16]byte, expectedCounter uint32, packet []byte) (Record210, error) {
	var record Record210
	if len(packet) < record210HeaderSize+aes.BlockSize+record210TrailerSize {
		return record, ErrRecord210Short
	}
	if binary.LittleEndian.Uint32(packet[0:4]) != uint32(len(packet)-4) ||
		packet[4] != record210Marker ||
		packet[5] != record210Type {
		return record, ErrRecord210BadFrame
	}
	record.Counter = binary.LittleEndian.Uint32(packet[6:10])
	if record.Counter != expectedCounter {
		return record, fmt.Errorf("%w: got %d want %d", ErrRecord210BadCounter, record.Counter, expectedCounter)
	}
	copy(record.IV[:], packet[10:26])

	encryptedEnd := len(packet) - record210TrailerSize
	encrypted := packet[record210HeaderSize:encryptedEnd]
	if len(encrypted) == 0 || len(encrypted)%aes.BlockSize != 0 {
		return record, ErrRecord210BadEncrypted
	}

	mac := hmacSHA1(packet[:encryptedEnd], macKey[:])
	if !hmac.Equal(mac[:record210TrailerSize], packet[encryptedEnd:]) {
		return record, ErrRecord210BadHMAC
	}

	plain := append([]byte(nil), encrypted...)
	block, err := aes.NewCipher(aesKey[:])
	if err != nil {
		return record, err
	}
	cipher.NewCBCDecrypter(block, record.IV[:]).CryptBlocks(plain, plain)
	if len(plain) < record210PlainPrefix {
		return record, ErrRecord210BadEncrypted
	}

	payloadSize := binary.LittleEndian.Uint32(plain[0:4])
	if payloadSize > uint32(len(plain)-record210PlainPrefix) {
		return record, ErrRecord210BadEncrypted
	}
	record.MessageType = plain[4]
	record.Payload = append([]byte(nil), plain[record210PlainPrefix:record210PlainPrefix+int(payloadSize)]...)
	return record, nil
}
