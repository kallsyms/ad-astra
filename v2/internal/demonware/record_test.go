package demonware

import (
	"bytes"
	"errors"
	"testing"
)

func TestRecord210RoundTripServerKeys(t *testing.T) {
	keys := DeriveKeys(FixedSessionKey, []byte("transcript"))
	var iv [16]byte
	for i := range iv {
		iv[i] = byte(i)
	}
	payload := []byte{0x08, 0x03, 0x01, 0x02, 0x03, 0x00}

	packet, err := BuildServerRecord210WithIV(keys, 7, 0x86, payload, iv)
	if err != nil {
		t.Fatalf("build record: %v", err)
	}

	record, err := parseRecord210(keys.HMACKey, keys.EncryptKey, 7, packet)
	if err != nil {
		t.Fatalf("parse record: %v", err)
	}
	if record.Counter != 7 || record.MessageType != 0x86 {
		t.Fatalf("record header = counter %d type %#x", record.Counter, record.MessageType)
	}
	if !bytes.Equal(record.Payload, payload) {
		t.Fatalf("payload = %x, want %x", record.Payload, payload)
	}
	if record.IV != iv {
		t.Fatalf("iv = %x, want %x", record.IV, iv)
	}
}

func TestRecord210ParseRejectsBadHMAC(t *testing.T) {
	keys := DeriveKeys(FixedSessionKey, []byte("transcript"))
	packet, err := BuildServerRecord210WithIV(keys, 1, 0x86, []byte{1, 2, 3}, [16]byte{})
	if err != nil {
		t.Fatalf("build record: %v", err)
	}
	packet[len(packet)-1] ^= 0xff

	if _, err := parseRecord210(keys.HMACKey, keys.EncryptKey, 1, packet); !errors.Is(err, ErrRecord210BadHMAC) {
		t.Fatalf("parse err = %v, want ErrRecord210BadHMAC", err)
	}
}

func TestRecord210ParseRejectsBadCounter(t *testing.T) {
	keys := DeriveKeys(FixedSessionKey, []byte("transcript"))
	packet, err := BuildServerRecord210WithIV(keys, 2, 0x86, nil, [16]byte{})
	if err != nil {
		t.Fatalf("build record: %v", err)
	}

	if _, err := parseRecord210(keys.HMACKey, keys.EncryptKey, 1, packet); !errors.Is(err, ErrRecord210BadCounter) {
		t.Fatalf("parse err = %v, want ErrRecord210BadCounter", err)
	}
}
