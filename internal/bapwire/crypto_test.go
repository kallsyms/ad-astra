package bapwire

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSessionMaterialRejectsShortPlaintext(t *testing.T) {
	for _, length := range []int{0, 1, 0x0c, 0x1b} {
		key, rxNonce, txNonce := SessionMaterial(make([]byte, length))
		if key != nil || rxNonce != nil || txNonce != nil {
			t.Fatalf("len=%d: got (%x, %x, %x), want all nil", length, key, rxNonce, txNonce)
		}
	}

	plaintext := make([]byte, 0x1c)
	for i := range plaintext {
		plaintext[i] = byte(i + 1)
	}
	key, rxNonce, txNonce := SessionMaterial(plaintext)
	if !bytes.Equal(key, plaintext[0x0c:0x1c]) {
		t.Fatalf("key = %x, want %x", key, plaintext[0x0c:0x1c])
	}
	if !bytes.Equal(txNonce, plaintext[:bapNonceSize]) {
		t.Fatalf("txNonce = %x, want %x", txNonce, plaintext[:bapNonceSize])
	}
	wantRX := append([]byte(nil), plaintext[:bapNonceSize]...)
	wantRX[len(wantRX)-1] ^= 1
	if !bytes.Equal(rxNonce, wantRX) {
		t.Fatalf("rxNonce = %x, want %x", rxNonce, wantRX)
	}
}

func TestDecodeCapturedSessionLoginBoundsAndMAC(t *testing.T) {
	key := bytes.Repeat([]byte{0x11}, 16)
	macKey := bytes.Repeat([]byte{0x22}, 16)
	iv := bytes.Repeat([]byte{0x33}, 16)
	wantPlaintext := make([]byte, 0x20)
	for i := range wantPlaintext {
		wantPlaintext[i] = byte(i)
	}

	record, err := SealCBCRecord(wantPlaintext, iv, key, macKey)
	if err != nil {
		t.Fatalf("SealCBCRecord: %v", err)
	}
	payload := append([]byte{0x00, 0xc8}, record...)

	got, ok, err := DecodeCapturedSessionLogin(payload, key, macKey)
	if err != nil || !ok || !bytes.Equal(got, wantPlaintext) {
		t.Fatalf("valid decode = (%x, %v, %v), want (%x, true, nil)", got, ok, err, wantPlaintext)
	}

	tamperedMAC := append([]byte(nil), payload...)
	tamperedMAC[len(tamperedMAC)-1] ^= 0x01
	if got, ok, err := DecodeCapturedSessionLogin(tamperedMAC, key, macKey); err != nil || ok || got != nil {
		t.Fatalf("tampered MAC accepted: (%x, %v, %v)", got, ok, err)
	}

	for _, badLen := range []uint32{0, 0x2f, uint32(len(record) - 3), 0x80000000, 0xffffffff} {
		bad := append([]byte(nil), payload...)
		binary.BigEndian.PutUint32(bad[2:6], badLen)
		if got, ok, err := DecodeCapturedSessionLogin(bad, key, macKey); err != nil || ok || got != nil {
			t.Fatalf("recordLen=%#x accepted: (%x, %v, %v)", badLen, got, ok, err)
		}
	}
}
