package demonware

import (
	"crypto/hmac"
	"crypto/sha1"
)

var FixedSessionKey = [24]byte{
	0x13, 0x37, 0x13, 0x37, 0x13, 0x37, 0x13, 0x37,
	0x13, 0x37, 0x13, 0x37, 0x13, 0x37, 0x13, 0x37,
	0x13, 0x37, 0x13, 0x37, 0x13, 0x37, 0x13, 0x37,
}

type Keys struct {
	ClientVerify  [8]byte
	ResponseID    [8]byte
	ClientHMACKey [20]byte
	HMACKey       [20]byte
	DecryptKey    [16]byte
	EncryptKey    [16]byte
}

func DeriveKeys(sessionKey [24]byte, transcript []byte) Keys {
	transcriptHash := sha1.Sum(transcript)
	prk := hmacSHA1(transcriptHash[:], sessionKey[:])
	return deriveKeysFromPRK(prk)
}

func DeriveKeysAltExtract(sessionKey [24]byte, transcript []byte) Keys {
	transcriptHash := sha1.Sum(transcript)
	prk := hmacSHA1(sessionKey[:], transcriptHash[:])
	return deriveKeysFromPRK(prk)
}

func deriveKeysFromPRK(prk []byte) Keys {
	clientChallenge := hkdfExpandSHA1(prk, []byte("CLIENTCHAL"), 16)
	data := hkdfExpandSHA1(prk, []byte("BDDATA"), 72)

	var keys Keys
	copy(keys.ClientVerify[:], clientChallenge[:8])
	copy(keys.ResponseID[:], clientChallenge[8:16])
	copy(keys.ClientHMACKey[:], data[0:20])
	copy(keys.HMACKey[:], data[20:40])
	copy(keys.DecryptKey[:], data[40:56])
	copy(keys.EncryptKey[:], data[56:72])
	return keys
}

func hkdfExpandSHA1(prk, info []byte, size int) []byte {
	out := make([]byte, 0, size)
	var previous []byte
	for counter := byte(1); len(out) < size; counter++ {
		data := make([]byte, 0, len(previous)+len(info)+1)
		data = append(data, previous...)
		data = append(data, info...)
		data = append(data, counter)
		previous = hmacSHA1(data, prk)
		out = append(out, previous...)
	}
	return out[:size]
}

func hmacSHA1(data, key []byte) []byte {
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}
