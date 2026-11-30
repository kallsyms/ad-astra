package bap

import (
	"reflect"
	"testing"
)

func TestRestorationNativeNetworkWorldPlayerClear(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xeaaf16e2, 12, 0}
	before := nativePlayerObjectRecord(t, 2851, 51, key)
	after := nativePlayerObjectRecord(t, 3273, 63, key)
	start, end, err := playerObjectTokenSpan(before)
	if err != nil || end-start != 36 || readMSBUintBits(before.Data, start, 4) != 1 || readMSBUintBits(before.Data, start+4, 32) != 0xde0933db {
		t.Fatal("native network target token changed", err)
	}
	start, end, err = playerObjectTokenSpan(after)
	if err != nil || end-start != 4 || readMSBUintBits(after.Data, start, 4) != 0 {
		t.Fatal("native world completion does not clear tokens", err)
	}
	// Native world retains its own root4=-1 and owner, rather than copying
	// the primary stream's root4=0. Two preceding entries shift owner to240.
	if after.Bits != 372 || readMSBUintBits(after.Data, 240, 64) != 0x200000000ef35ec8 || readMSBUintBits(after.Data, after.Bits-33, 32) != 0x7fffffff {
		t.Fatal("world player metadata changed")
	}
	out, err := replacePlayerObjectTokens(after, nil)
	if err != nil || !reflect.DeepEqual(out, after) {
		t.Fatal("cleared state replacement changed unrelated fields", err)
	}
}
