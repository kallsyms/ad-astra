package bapwire

import "testing"

func TestDefaultTokenKeysDoNotShareStorage(t *testing.T) {
	key, macKey := DefaultTokenKeys()
	key[0] ^= 0xff
	macKey[0] ^= 0xff
	nextKey, nextMAC := DefaultTokenKeys()
	if key[0] == nextKey[0] || macKey[0] == nextMAC[0] {
		t.Fatal("caller mutation changed subsequently advertised envelope keys")
	}
}
